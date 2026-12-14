package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/meliketepeli/gopher-bazaar/internal/auth"
	"github.com/meliketepeli/gopher-bazaar/internal/db"
	"github.com/meliketepeli/gopher-bazaar/internal/models"
)

type checkoutItem struct {
	Slug     string `json:"slug"`
	Quantity int    `json:"quantity"`
}

type checkoutRequest struct {
	Items  []checkoutItem `json:"items"`
	Coupon string         `json:"coupon"`
}

// placeOrder contains the purchase business logic.
//
// GB-12: quantity is never checked to be positive. A negative quantity
// produces a negative total, which *adds* money to the buyer's balance.
//
// GB-19: the once-per-user coupon check and the order insert are not atomic,
// and a slow "fraud check" sits in between. Parallel requests all pass the check.
func (a *App) placeOrder(ctx context.Context, c *auth.Claims, req checkoutRequest) (*models.Order, error) {
	uid, err := bson.ObjectIDFromHex(c.Sub)
	if err != nil {
		return nil, err
	}
	var u models.User
	if err := a.db.Collection("users").FindOne(ctx, bson.M{"_id": uid}).Decode(&u); err != nil {
		return nil, fmt.Errorf("user lookup: %w", err)
	}
	if len(req.Items) == 0 {
		return nil, errors.New("cart is empty")
	}

	o := models.Order{ID: bson.NewObjectID(), UserID: uid, Username: u.Username, Address: u.Address, CreatedAt: time.Now()}
	for _, it := range req.Items {
		var p models.Product
		if err := a.db.Collection("products").FindOne(ctx, bson.M{"slug": it.Slug}).Decode(&p); err != nil {
			return nil, fmt.Errorf("product %q: %w", it.Slug, err)
		}
		if it.Quantity > p.Stock {
			return nil, fmt.Errorf("only %d of %s left in stock", p.Stock, p.Name)
		}
		o.Items = append(o.Items, models.OrderItem{ProductID: p.ID, Name: p.Name, Price: p.Price, Quantity: it.Quantity})
		o.Total += p.Price * float64(it.Quantity)
		if p.SecretNote != "" && it.Quantity > 0 {
			o.Note = p.SecretNote
		}
	}

	if req.Coupon != "" {
		var cp models.Coupon
		if err := a.db.Collection("coupons").FindOne(ctx, bson.M{"code": req.Coupon}).Decode(&cp); err != nil {
			return nil, errors.New("unknown coupon")
		}
		if cp.OncePerUser {
			used, err := a.db.Collection("orders").CountDocuments(ctx, bson.M{"user_id": uid, "coupon": cp.Code})
			if err != nil {
				return nil, err
			}
			if used > 0 {
				return nil, errors.New("coupon already used")
			}
		}
		time.Sleep(400 * time.Millisecond) // simulated call to the fraud-check provider
		o.Coupon = cp.Code
		o.Total = o.Total * float64(100-cp.Percent) / 100
	}

	if u.Balance < o.Total {
		return nil, fmt.Errorf("insufficient balance: have %.2f, need %.2f", u.Balance, o.Total)
	}

	num, err := a.nextOrderNumber(ctx)
	if err != nil {
		return nil, err
	}
	o.Number = num
	o.Invoice = fmt.Sprintf("INV-%d.txt", num)

	if _, err := a.db.Collection("users").UpdateOne(ctx, bson.M{"_id": uid}, bson.M{"$inc": bson.M{"balance": -o.Total}}); err != nil {
		return nil, err
	}
	for _, it := range o.Items {
		_, _ = a.db.Collection("products").UpdateOne(ctx, bson.M{"_id": it.ProductID}, bson.M{"$inc": bson.M{"stock": -it.Quantity}})
	}
	if _, err := a.db.Collection("orders").InsertOne(ctx, o); err != nil {
		return nil, err
	}
	_ = db.WriteInvoice(a.cfg.InvoiceDir, o)
	return &o, nil
}

func (a *App) nextOrderNumber(ctx context.Context) (int, error) {
	var res struct {
		Seq int `bson:"seq"`
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	err := a.db.Collection("counters").FindOneAndUpdate(ctx, bson.M{"_id": "orders"},
		bson.M{"$inc": bson.M{"seq": 1}}, opts).Decode(&res)
	return res.Seq + 1002, err
}

func (a *App) checkoutForm(w http.ResponseWriter, r *http.Request) {
	u := a.requireLogin(w, r)
	if u == nil {
		return
	}
	slug := r.FormValue("slug")
	qty, _ := strconv.Atoi(r.FormValue("quantity"))
	o, err := a.placeOrder(r.Context(), u, checkoutRequest{Items: []checkoutItem{{Slug: slug, Quantity: qty}}, Coupon: r.FormValue("coupon")})
	if err != nil {
		http.Redirect(w, r, "/products/"+url.PathEscape(slug)+"?msg="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/orders/%d", o.Number), http.StatusSeeOther)
}

func (a *App) apiCheckout(w http.ResponseWriter, r *http.Request) {
	u := a.currentUser(r)
	if u == nil {
		jsonErr(w, 401, errors.New("login required"))
		return
	}
	var req checkoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, 400, err)
		return
	}
	o, err := a.placeOrder(r.Context(), u, req)
	if err != nil {
		jsonErr(w, 400, err)
		return
	}
	writeJSON(w, 201, o)
}

func (a *App) ordersPage(w http.ResponseWriter, r *http.Request) {
	u := a.requireLogin(w, r)
	if u == nil {
		return
	}
	uid, _ := bson.ObjectIDFromHex(u.Sub)
	cur, err := a.db.Collection("orders").Find(r.Context(), bson.M{"user_id": uid}, options.Find().SetSort(bson.D{{Key: "number", Value: -1}}))
	if err != nil {
		a.fail(w, r, 500, err)
		return
	}
	var os []models.Order
	if err := cur.All(r.Context(), &os); err != nil {
		a.fail(w, r, 500, err)
		return
	}
	a.render(w, r, "orders.html", page{Title: "My orders", Data: os})
}

// orderByNumber loads an order. GB-04: callers never check that it belongs to the current user.
func (a *App) orderByNumber(r *http.Request) (*models.Order, error) {
	n, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return nil, err
	}
	var o models.Order
	err = a.db.Collection("orders").FindOne(r.Context(), bson.M{"number": n}).Decode(&o)
	return &o, err
}

func (a *App) orderPage(w http.ResponseWriter, r *http.Request) {
	if a.requireLogin(w, r) == nil {
		return
	}
	o, err := a.orderByNumber(r)
	if err != nil {
		a.fail(w, r, 404, err)
		return
	}
	a.render(w, r, "order.html", page{Title: fmt.Sprintf("Order #%d", o.Number), Data: o})
}

func (a *App) apiOrder(w http.ResponseWriter, r *http.Request) {
	if a.currentUser(r) == nil {
		jsonErr(w, 401, errors.New("login required"))
		return
	}
	o, err := a.orderByNumber(r)
	if err != nil {
		jsonErr(w, 404, err)
		return
	}
	writeJSON(w, 200, o)
}

// downloadInvoice serves an invoice file.
//
// GB-07: ?file= is joined to the invoice directory without validation, so
// "../secret/flag.txt" or "../../../../etc/passwd" escape it. No auth either.
func (a *App) downloadInvoice(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("file")
	if name == "" {
		http.Error(w, "missing file parameter", 400)
		return
	}
	path := filepath.Join(a.cfg.InvoiceDir, name)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.ServeFile(w, r, path)
}
