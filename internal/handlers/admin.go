package handlers

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/meliketepeli/gopher-bazaar/internal/challenges"
	"github.com/meliketepeli/gopher-bazaar/internal/models"
)

const adminFlag = "BAZAAR{w3lc0m3_t0_th3_4dm1n_p4n3l}"

// isAdmin trusts the role claim inside the JWT (see GB-13 and GB-17).
func (a *App) isAdmin(r *http.Request) bool {
	c := a.currentUser(r)
	return c != nil && c.Role == "admin"
}

func (a *App) adminData(r *http.Request, output string) (map[string]any, error) {
	cur, err := a.db.Collection("users").Find(r.Context(), bson.M{})
	if err != nil {
		return nil, err
	}
	var us []models.User
	if err := cur.All(r.Context(), &us); err != nil {
		return nil, err
	}
	return map[string]any{"Users": us, "Flag": adminFlag, "Output": output}, nil
}

func (a *App) adminPage(w http.ResponseWriter, r *http.Request) {
	if !a.isAdmin(r) {
		a.fail(w, r, 403, errForbidden)
		return
	}
	d, err := a.adminData(r, "")
	if err != nil {
		a.fail(w, r, 500, err)
		return
	}
	a.render(w, r, "admin.html", page{Title: "Admin", Data: d})
}

// adminDiagnostics pings a host to check connectivity to suppliers.
//
// GB-15: the host is concatenated into a shell command: "127.0.0.1; id".
func (a *App) adminDiagnostics(w http.ResponseWriter, r *http.Request) {
	if !a.isAdmin(r) {
		a.fail(w, r, 403, errForbidden)
		return
	}
	host := r.FormValue("host")
	out, err := exec.CommandContext(r.Context(), "sh", "-c", "ping -c 1 -W 1 "+host).CombinedOutput()
	result := string(out)
	if err != nil {
		result += "\n(exit: " + err.Error() + ")"
	}
	d, derr := a.adminData(r, result)
	if derr != nil {
		a.fail(w, r, 500, derr)
		return
	}
	a.render(w, r, "admin.html", page{Title: "Admin", Data: d})
}

// debugConfig dumps the running configuration.
//
// GB-16: left enabled by default, it leaks the JWT secret and database URI.
func (a *App) debugConfig(w http.ResponseWriter, r *http.Request) {
	if !a.cfg.Debug {
		http.NotFound(w, r)
		return
	}
	host, _ := os.Hostname()
	writeJSON(w, 200, map[string]any{"config": a.cfg, "go": runtime.Version(), "hostname": host})
}

// internalMetadata simulates a cloud metadata service that only trusts localhost.
// It is the target for GB-14 (SSRF).
func (a *App) internalMetadata(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		http.Error(w, "internal access only", http.StatusForbidden)
		return
	}
	writeJSON(w, 200, map[string]string{
		"instance_id":    "i-0g0ph3rb4z44r",
		"region":         "local-1",
		"service_token":  "BAZAAR{ssrf_r34ch3s_1nt3rn4l}",
		"internal_notes": "Never expose this endpoint.",
	})
}

func (a *App) challengesPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("format") == "json" {
		writeJSON(w, 200, challenges.All)
		return
	}
	a.render(w, r, "challenges.html", page{Title: "Challenges", Data: challenges.All})
}
