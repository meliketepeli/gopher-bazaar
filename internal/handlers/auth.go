package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/meliketepeli/gopher-bazaar/internal/auth"
	"github.com/meliketepeli/gopher-bazaar/internal/models"
)

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "login.html", page{Title: "Log in"})
}

// loginForm handles the HTML login form.
//
// GB-03: different error messages reveal whether a username exists,
// and there is no rate limiting or lockout.
func (a *App) loginForm(w http.ResponseWriter, r *http.Request) {
	username, password := r.FormValue("username"), r.FormValue("password")
	var u models.User
	if err := a.db.Collection("users").FindOne(r.Context(), bson.M{"username": username}).Decode(&u); err != nil {
		a.render(w, r, "login.html", page{Title: "Log in", Error: "No account found for user '" + username + "'."})
		return
	}
	if u.PasswordHash != auth.HashPassword(password) {
		a.render(w, r, "login.html", page{Title: "Log in", Error: "Incorrect password for " + username + "."})
		return
	}
	if err := a.setSession(w, auth.Claims{Sub: u.ID.Hex(), Username: u.Username, Role: u.Role}); err != nil {
		a.fail(w, r, 500, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// apiLogin is the JSON login used by the mobile app.
//
// GB-09: non-string password values are passed straight into the Mongo
// filter, so {"password": {"$ne": ""}} matches any user.
func (a *App) apiLogin(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, 400, err)
		return
	}
	pw := body["password"]
	if s, ok := pw.(string); ok {
		pw = auth.HashPassword(s)
	} // "legacy clients send pre-hashed objects" - so anything else is used as-is
	filter := bson.M{"username": body["username"], "password_hash": pw}

	var u models.User
	if err := a.db.Collection("users").FindOne(r.Context(), filter).Decode(&u); err != nil {
		jsonErr(w, 401, errors.New("invalid credentials"))
		return
	}
	c := auth.Claims{Sub: u.ID.Hex(), Username: u.Username, Role: u.Role, Exp: time.Now().Add(24 * time.Hour).Unix()}
	tok, err := auth.Sign(c, a.cfg.JWTSecret)
	if err != nil {
		jsonErr(w, 500, err)
		return
	}
	_ = a.setSession(w, c)
	writeJSON(w, 200, map[string]any{"token": tok, "user": u})
}

func (a *App) apiMe(w http.ResponseWriter, r *http.Request) {
	c := a.currentUser(r)
	if c == nil {
		jsonErr(w, 401, errors.New("not logged in"))
		return
	}
	writeJSON(w, 200, c)
}

func (a *App) registerPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "register.html", page{Title: "Register"})
}

func (a *App) registerForm(w http.ResponseWriter, r *http.Request) {
	username, email, password := r.FormValue("username"), r.FormValue("email"), r.FormValue("password")
	if username == "" || password == "" {
		a.render(w, r, "register.html", page{Title: "Register", Error: "Username and password are required."})
		return
	}
	n, _ := a.db.Collection("users").CountDocuments(r.Context(), bson.M{"username": username})
	if n > 0 {
		a.render(w, r, "register.html", page{Title: "Register", Error: "That username is taken."})
		return
	}
	u := models.User{ID: bson.NewObjectID(), Username: username, Email: email, PasswordHash: auth.HashPassword(password),
		Role: "user", Balance: 100, CreatedAt: time.Now()}
	if _, err := a.db.Collection("users").InsertOne(r.Context(), u); err != nil {
		a.fail(w, r, 500, err)
		return
	}
	_ = a.setSession(w, auth.Claims{Sub: u.ID.Hex(), Username: u.Username, Role: u.Role})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// logout clears the session and redirects to ?next=.
//
// GB-08: next is not validated, so /logout?next=https://evil.example is an open redirect.
func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	next := r.URL.Query().Get("next")
	if next == "" {
		next = "/"
	}
	http.Redirect(w, r, next, http.StatusFound)
}

func (a *App) forgotPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "forgot.html", page{Title: "Forgot password"})
}

// forgotForm creates a reset token. GB-18: see auth.ResetToken.
func (a *App) forgotForm(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	tok := auth.ResetToken(username, time.Now())
	_, _ = a.db.Collection("users").UpdateOne(r.Context(), bson.M{"username": username}, bson.M{"$set": bson.M{"reset_token": tok}})
	a.render(w, r, "forgot.html", page{Title: "Forgot password",
		Flash: "If that account exists, a reset link has been e-mailed. (Demo: no mail is actually sent.)"})
}

func (a *App) resetPage(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "reset.html", page{Title: "Reset password", Data: r.URL.Query().Get("token")})
}

func (a *App) resetForm(w http.ResponseWriter, r *http.Request) {
	tok, pw := r.FormValue("token"), r.FormValue("password")
	if tok == "" || pw == "" {
		a.render(w, r, "reset.html", page{Title: "Reset password", Error: "Token and password are required.", Data: tok})
		return
	}
	res, err := a.db.Collection("users").UpdateOne(r.Context(), bson.M{"reset_token": tok},
		bson.M{"$set": bson.M{"password_hash": auth.HashPassword(pw)}, "$unset": bson.M{"reset_token": ""}})
	if err != nil || res.MatchedCount == 0 {
		a.render(w, r, "reset.html", page{Title: "Reset password", Error: "Invalid or used token.", Data: tok})
		return
	}
	a.render(w, r, "login.html", page{Title: "Log in", Flash: "Password updated. Please log in."})
}
