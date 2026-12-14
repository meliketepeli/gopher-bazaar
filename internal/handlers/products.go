package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/meliketepeli/gopher-bazaar/internal/models"
)

func (a *App) listProducts(r *http.Request, filter bson.M) ([]models.Product, error) {
	cur, err := a.db.Collection("products").Find(r.Context(), filter, options.Find().SetSort(bson.D{{Key: "price", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var ps []models.Product
	err = cur.All(r.Context(), &ps)
	return ps, err
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	ps, err := a.listProducts(r, bson.M{"hidden": false})
	if err != nil {
		a.fail(w, r, 500, err)
		return
	}
	a.render(w, r, "home.html", page{Title: "Gopher Bazaar", Data: map[string]any{"Products": ps}})
}

// search lists products matching ?q=.
//
// GB-01: the query is wrapped in template.HTML, so it is reflected without escaping.
func (a *App) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	ps, err := a.listProducts(r, bson.M{"hidden": false, "name": bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}})
	if err != nil {
		a.fail(w, r, 500, err)
		return
	}
	heading := template.HTML(fmt.Sprintf("%d result(s) for <em>%s</em>", len(ps), q))
	a.render(w, r, "home.html", page{Title: "Search", Data: map[string]any{"Products": ps, "Heading": heading, "Q": q}})
}

func (a *App) productBySlug(r *http.Request) (*models.Product, error) {
	var p models.Product
	err := a.db.Collection("products").FindOne(r.Context(), bson.M{"slug": r.PathValue("slug")}).Decode(&p)
	return &p, err
}

func (a *App) reviewsFor(r *http.Request, pid bson.ObjectID) ([]models.Review, error) {
	cur, err := a.db.Collection("reviews").Find(r.Context(), bson.M{"product_id": pid}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	var rs []models.Review
	err = cur.All(r.Context(), &rs)
	return rs, err
}

func (a *App) productPage(w http.ResponseWriter, r *http.Request) {
	p, err := a.productBySlug(r)
	if err != nil {
		a.fail(w, r, 404, err)
		return
	}
	rs, err := a.reviewsFor(r, p.ID)
	if err != nil {
		a.fail(w, r, 500, err)
		return
	}
	a.render(w, r, "product.html", page{Title: p.Name, Flash: r.URL.Query().Get("msg"),
		Data: map[string]any{"Product": p, "Reviews": rs}})
}

// addReview stores a review. GB-02: the body is stored as-is and later rendered with "raw".
func (a *App) addReview(w http.ResponseWriter, r *http.Request) {
	u := a.requireLogin(w, r)
	if u == nil {
		return
	}
	p, err := a.productBySlug(r)
	if err != nil {
		a.fail(w, r, 404, err)
		return
	}
	uid, _ := bson.ObjectIDFromHex(u.Sub)
	rating, _ := strconv.Atoi(r.FormValue("rating"))
	rv := models.Review{ProductID: p.ID, UserID: uid, Username: u.Username, Rating: rating, Body: r.FormValue("body"), CreatedAt: time.Now()}
	if _, err := a.db.Collection("reviews").InsertOne(r.Context(), rv); err != nil {
		a.fail(w, r, 500, err)
		return
	}
	http.Redirect(w, r, "/products/"+p.Slug, http.StatusSeeOther)
}

// apiProducts returns visible products, optionally narrowed by a JSON ?filter=.
//
// GB-10: user filter keys are merged over the base filter, so {"hidden": true} wins.
func (a *App) apiProducts(w http.ResponseWriter, r *http.Request) {
	filter := bson.M{"hidden": false}
	if raw := r.URL.Query().Get("filter"); raw != "" {
		var user map[string]any
		if err := json.Unmarshal([]byte(raw), &user); err != nil {
			jsonErr(w, 400, err)
			return
		}
		for k, v := range user {
			filter[k] = v
		}
	}
	ps, err := a.listProducts(r, filter)
	if err != nil {
		jsonErr(w, 500, err)
		return
	}
	writeJSON(w, 200, ps)
}

// apiReviews leaks reviewer user IDs (useful for GB-05).
func (a *App) apiReviews(w http.ResponseWriter, r *http.Request) {
	p, err := a.productBySlug(r)
	if err != nil {
		jsonErr(w, 404, err)
		return
	}
	rs, err := a.reviewsFor(r, p.ID)
	if err != nil {
		jsonErr(w, 500, err)
		return
	}
	writeJSON(w, 200, rs)
}

// apiImagePreview fetches a remote image so sellers can preview it.
//
// GB-14: any URL (including localhost and internal hosts) is fetched server-side
// and the full response is returned to the caller.
func (a *App) apiImagePreview(w http.ResponseWriter, r *http.Request) {
	if a.currentUser(r) == nil {
		jsonErr(w, 401, errors.New("login required"))
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == "" {
		jsonErr(w, 400, errors.New(`send {"url": "..."}`))
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(body.URL)
	if err != nil {
		jsonErr(w, 502, err)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 1<<20))
}
