// Package handlers wires HTTP routes to the deliberately vulnerable business logic.
package handlers

import (
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/meliketepeli/gopher-bazaar/internal/auth"
	"github.com/meliketepeli/gopher-bazaar/internal/config"
)

const sessionCookie = "session"

// App holds shared dependencies for all handlers.
type App struct {
	cfg   config.Config
	db    *mongo.Database
	pages map[string]*template.Template
}

// New parses templates and returns an App.
func New(cfg config.Config, db *mongo.Database, templates fs.FS) (*App, error) {
	a := &App{cfg: cfg, db: db, pages: map[string]*template.Template{}}
	names, err := fs.Glob(templates, "*.html")
	if err != nil {
		return nil, err
	}
	funcs := template.FuncMap{
		// GB-02: used to render review bodies "with formatting" - i.e. without escaping.
		"raw":   func(s string) template.HTML { return template.HTML(s) },
		"money": func(f float64) string { return formatMoney(f) },
		"stars": func(n int) string {
			s := ""
			for i := 0; i < n && i < 5; i++ {
				s += "★"
			}
			return s
		},
	}
	for _, n := range names {
		if n == "layout.html" {
			continue
		}
		t, err := template.New(n).Funcs(funcs).ParseFS(templates, "layout.html", n)
		if err != nil {
			return nil, err
		}
		a.pages[n] = t
	}
	return a, nil
}

// Routes registers every endpoint.
func (a *App) Routes(static fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	// Pages
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /search", a.search)
	mux.HandleFunc("GET /products/{slug}", a.productPage)
	mux.HandleFunc("POST /products/{slug}/reviews", a.addReview)
	mux.HandleFunc("POST /checkout", a.checkoutForm)
	mux.HandleFunc("GET /login", a.loginPage)
	mux.HandleFunc("POST /login", a.loginForm)
	mux.HandleFunc("GET /register", a.registerPage)
	mux.HandleFunc("POST /register", a.registerForm)
	mux.HandleFunc("GET /logout", a.logout)
	mux.HandleFunc("GET /forgot", a.forgotPage)
	mux.HandleFunc("POST /forgot", a.forgotForm)
	mux.HandleFunc("GET /reset", a.resetPage)
	mux.HandleFunc("POST /reset", a.resetForm)
	mux.HandleFunc("GET /orders", a.ordersPage)
	mux.HandleFunc("GET /orders/{number}", a.orderPage)
	mux.HandleFunc("GET /invoices/download", a.downloadInvoice)
	mux.HandleFunc("GET /profile", a.profilePage)
	mux.HandleFunc("POST /profile", a.profileForm)
	mux.HandleFunc("GET /admin", a.adminPage)
	mux.HandleFunc("POST /admin/diagnostics", a.adminDiagnostics)
	mux.HandleFunc("GET /challenges", a.challengesPage)

	// JSON API
	mux.HandleFunc("POST /api/login", a.apiLogin)
	mux.HandleFunc("GET /api/me", a.apiMe)
	mux.HandleFunc("GET /api/products", a.apiProducts)
	mux.HandleFunc("GET /api/products/{slug}/reviews", a.apiReviews)
	mux.HandleFunc("GET /api/users/{id}", a.apiUser)
	mux.HandleFunc("GET /api/orders/{number}", a.apiOrder)
	mux.HandleFunc("POST /api/checkout", a.apiCheckout)
	mux.HandleFunc("POST /api/profile", a.apiProfile)
	mux.HandleFunc("POST /api/image-preview", a.apiImagePreview)

	// Debug & internal
	mux.HandleFunc("GET /debug/config", a.debugConfig)
	mux.HandleFunc("GET /internal/metadata", a.internalMetadata)

	return logRequests(cors(mux))
}

// cors reflects any Origin and allows credentials.
//
// GB-20: any website can read authenticated API responses of a logged-in victim.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" {
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.RequestURI(), time.Since(start))
	})
}

// currentUser returns the session claims, or nil when not logged in.
func (a *App) currentUser(r *http.Request) *auth.Claims {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	claims, err := auth.Parse(c.Value, a.cfg.JWTSecret)
	if err != nil {
		return nil
	}
	return claims
}

func (a *App) setSession(w http.ResponseWriter, c auth.Claims) error {
	c.Exp = time.Now().Add(24 * time.Hour).Unix()
	tok, err := auth.Sign(c, a.cfg.JWTSecret)
	if err != nil {
		return err
	}
	// GB-01/02: no HttpOnly, so injected scripts can read the session cookie.
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: tok, Path: "/"})
	return nil
}

type page struct {
	Title string
	User  *auth.Claims
	Flash string
	Error string
	Data  any
}

func (a *App) render(w http.ResponseWriter, r *http.Request, name string, p page) {
	p.User = a.currentUser(r)
	t, ok := a.pages[name]
	if !ok {
		http.Error(w, "template not found: "+name, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "layout", p); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

// fail shows raw internal errors to the user (part of GB-16: verbose errors).
func (a *App) fail(w http.ResponseWriter, r *http.Request, status int, err error) {
	w.WriteHeader(status)
	a.render(w, r, "error.html", page{Title: "Error", Error: err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (a *App) requireLogin(w http.ResponseWriter, r *http.Request) *auth.Claims {
	u := a.currentUser(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
	return u
}

func formatMoney(f float64) string {
	return "$" + trimFloat(f)
}
