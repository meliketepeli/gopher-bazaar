// Command server runs Gopher Bazaar, a deliberately vulnerable web shop for
// security training. NEVER expose it to the internet.
package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"time"

	gb "github.com/meliketepeli/gopher-bazaar"
	"github.com/meliketepeli/gopher-bazaar/internal/config"
	"github.com/meliketepeli/gopher-bazaar/internal/db"
	"github.com/meliketepeli/gopher-bazaar/internal/handlers"
)

const banner = `
  ____             _                 ____
 / ___| ___  _ __ | |__   ___ _ __  | __ )  __ _ ______ _  __ _ _ __
| |  _ / _ \| '_ \| '_ \ / _ \ '__| |  _ \ / _' |_  / _' |/ _' | '__|
| |_| | (_) | |_) | | | |  __/ |    | |_) | (_| |/ / (_| | (_| | |
 \____|\___/| .__/|_| |_|\___|_|    |____/ \__,_/___\__,_|\__,_|_|
            |_|
 !! DELIBERATELY VULNERABLE - run only on localhost / isolated labs !!
`

func main() {
	log.Print(banner)
	cfg := config.Load()
	ctx := context.Background()

	database, err := db.Connect(ctx, cfg.MongoURI, cfg.DBName)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Seed(ctx, database, cfg.InvoiceDir); err != nil {
		log.Fatalf("seed: %v", err)
	}

	tpl, _ := fs.Sub(gb.WebFS, "web/templates")
	static, _ := fs.Sub(gb.WebFS, "web/static")
	app, err := handlers.New(cfg, database, tpl)
	if err != nil {
		log.Fatalf("templates: %v", err)
	}

	srv := &http.Server{Addr: cfg.Addr, Handler: app.Routes(static), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on %s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}
