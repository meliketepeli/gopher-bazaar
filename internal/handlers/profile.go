package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/meliketepeli/gopher-bazaar/internal/auth"
	"github.com/meliketepeli/gopher-bazaar/internal/models"
)

func (a *App) loadUser(r *http.Request, hexID string) (*models.User, error) {
	id, err := bson.ObjectIDFromHex(hexID)
	if err != nil {
		return nil, err
	}
	var u models.User
	err = a.db.Collection("users").FindOne(r.Context(), bson.M{"_id": id}).Decode(&u)
	return &u, err
}

func (a *App) profilePage(w http.ResponseWriter, r *http.Request) {
	c := a.requireLogin(w, r)
	if c == nil {
		return
	}
	u, err := a.loadUser(r, c.Sub)
	if err != nil {
		a.fail(w, r, 404, err)
		return
	}
	a.render(w, r, "profile.html", page{Title: "My profile", Flash: r.URL.Query().Get("msg"), Data: u})
}

// updateProfile writes every submitted field to the user document.
//
// GB-11: mass assignment. Nothing stops a client from sending role=admin
// or balance=999999 alongside email and address.
func (a *App) updateProfile(r *http.Request, c *auth.Claims, fields map[string]any) (*models.User, error) {
	delete(fields, "_id")
	if len(fields) == 0 {
		return nil, errors.New("nothing to update")
	}
	id, err := bson.ObjectIDFromHex(c.Sub)
	if err != nil {
		return nil, err
	}
	if _, err := a.db.Collection("users").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": fields}); err != nil {
		return nil, err
	}
	return a.loadUser(r, c.Sub)
}

func (a *App) profileForm(w http.ResponseWriter, r *http.Request) {
	c := a.requireLogin(w, r)
	if c == nil {
		return
	}
	if err := r.ParseForm(); err != nil {
		a.fail(w, r, 400, err)
		return
	}
	fields := map[string]any{}
	for k, v := range r.PostForm {
		if f, err := strconv.ParseFloat(v[0], 64); err == nil {
			fields[k] = f
		} else {
			fields[k] = v[0]
		}
	}
	if pw, ok := fields["password"].(string); ok {
		delete(fields, "password")
		if pw != "" {
			fields["password_hash"] = auth.HashPassword(pw)
		}
	}
	u, err := a.updateProfile(r, c, fields)
	if err != nil {
		a.fail(w, r, 500, err)
		return
	}
	_ = a.setSession(w, auth.Claims{Sub: u.ID.Hex(), Username: u.Username, Role: u.Role})
	http.Redirect(w, r, "/profile?msg=Profile+saved", http.StatusSeeOther)
}

func (a *App) apiProfile(w http.ResponseWriter, r *http.Request) {
	c := a.currentUser(r)
	if c == nil {
		jsonErr(w, 401, errors.New("login required"))
		return
	}
	var fields map[string]any
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		jsonErr(w, 400, err)
		return
	}
	u, err := a.updateProfile(r, c, fields)
	if err != nil {
		jsonErr(w, 500, err)
		return
	}
	_ = a.setSession(w, auth.Claims{Sub: u.ID.Hex(), Username: u.Username, Role: u.Role})
	writeJSON(w, 200, u)
}

// apiUser returns a user by id.
//
// GB-05: any logged-in user can read any other user's full record,
// including password hash and private notes.
func (a *App) apiUser(w http.ResponseWriter, r *http.Request) {
	if a.currentUser(r) == nil {
		jsonErr(w, 401, errors.New("login required"))
		return
	}
	u, err := a.loadUser(r, r.PathValue("id"))
	if err != nil {
		jsonErr(w, 404, err)
		return
	}
	writeJSON(w, 200, u)
}
