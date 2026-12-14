// Package db connects to MongoDB and seeds demo data.
package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/meliketepeli/gopher-bazaar/internal/auth"
	"github.com/meliketepeli/gopher-bazaar/internal/models"
)

// Connect opens a client and pings the server, retrying while MongoDB starts up.
func Connect(ctx context.Context, uri, name string) (*mongo.Database, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	var pingErr error
	for i := 0; i < 30; i++ {
		pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		pingErr = client.Ping(pctx, nil)
		cancel()
		if pingErr == nil {
			return client.Database(name), nil
		}
		log.Printf("waiting for MongoDB (%v)", pingErr)
		time.Sleep(time.Second)
	}
	return nil, fmt.Errorf("mongo not reachable: %w", pingErr)
}

// Seed inserts demo users, products, reviews, coupons and orders when the database is empty.
// Set RESET_DB=true to wipe and reseed on every start.
func Seed(ctx context.Context, d *mongo.Database, invoiceDir string) error {
	if os.Getenv("RESET_DB") == "true" {
		if err := d.Drop(ctx); err != nil {
			return err
		}
	}
	n, err := d.Collection("users").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	log.Println("seeding demo data")
	now := time.Now()

	users := []models.User{
		{ID: bson.NewObjectID(), Username: "admin", Email: "admin@gopher-bazaar.local", PasswordHash: auth.HashPassword("sunshine"),
			Role: "admin", Balance: 5000, Address: "1 Admin Way, Server Room",
			PrivateNote: "Remember to rotate the JWT secret. BAZAAR{1d0r_r3v34ls_4dm1n_n0t3s}", CreatedAt: now},
		{ID: bson.NewObjectID(), Username: "alice", Email: "alice@example.com", PasswordHash: auth.HashPassword("alice123"),
			Role: "user", Balance: 150, Address: "12 Rabbit Hole Rd", CreatedAt: now},
		{ID: bson.NewObjectID(), Username: "bob", Email: "bob@example.com", PasswordHash: auth.HashPassword("bob123"),
			Role: "user", Balance: 80, Address: "7 Builder St", CreatedAt: now},
	}
	var docs []any
	for _, u := range users {
		docs = append(docs, u)
	}
	if _, err := d.Collection("users").InsertMany(ctx, docs); err != nil {
		return err
	}

	products := []models.Product{
		{ID: bson.NewObjectID(), Slug: "gopher-plush", Name: "Gopher Plush", Description: "A soft, huggable gopher. Compiles in milliseconds.", Price: 19.99, Stock: 120, ImageURL: "/static/img/plush.svg"},
		{ID: bson.NewObjectID(), Slug: "goroutine-mug", Name: "Goroutine Mug", Description: "Holds many coffees concurrently. Data races not included.", Price: 12.50, Stock: 300, ImageURL: "/static/img/mug.svg"},
		{ID: bson.NewObjectID(), Slug: "channel-socks", Name: "Buffered Channel Socks", Description: "Pair of socks with a capacity of two feet.", Price: 8.00, Stock: 75, ImageURL: "/static/img/socks.svg"},
		{ID: bson.NewObjectID(), Slug: "nil-pointer-poster", Name: "Nil Pointer Poster", Description: "panic: runtime error - now framed.", Price: 15.00, Stock: 40, ImageURL: "/static/img/poster.svg"},
		{ID: bson.NewObjectID(), Slug: "golden-gopher", Name: "Golden Gopher Statue", Description: "Solid gold. Only for our wealthiest customers.", Price: 1000000, Stock: 1, ImageURL: "/static/img/golden.svg",
			SecretNote: "Congratulations, big spender! BAZAAR{n3g4t1v3_qu4nt1ty_r1ch3s}"},
		{ID: bson.NewObjectID(), Slug: "prototype-x", Name: "Prototype X (unreleased)", Description: "Internal only. BAZAAR{h1dd3n_pr0duct_n0sql_f1lt3r}", Price: 999, Stock: 0, ImageURL: "/static/img/poster.svg", Hidden: true},
	}
	docs = nil
	for _, p := range products {
		docs = append(docs, p)
	}
	if _, err := d.Collection("products").InsertMany(ctx, docs); err != nil {
		return err
	}

	reviews := []any{
		models.Review{ProductID: products[0].ID, UserID: users[1].ID, Username: "alice", Rating: 5, Body: "My kids love it!", CreatedAt: now},
		models.Review{ProductID: products[0].ID, UserID: users[0].ID, Username: "admin", Rating: 4, Body: "Official store review: great quality.", CreatedAt: now},
		models.Review{ProductID: products[1].ID, UserID: users[2].ID, Username: "bob", Rating: 3, Body: "Coffee went cold while waiting on a mutex.", CreatedAt: now},
	}
	if _, err := d.Collection("reviews").InsertMany(ctx, reviews); err != nil {
		return err
	}

	coupons := []any{
		models.Coupon{Code: "WELCOME10", Percent: 10},
		models.Coupon{Code: "GOPHER50", Percent: 50, OncePerUser: true},
	}
	if _, err := d.Collection("coupons").InsertMany(ctx, coupons); err != nil {
		return err
	}

	orders := []models.Order{
		{Number: 1001, UserID: users[0].ID, Username: "admin", Items: []models.OrderItem{{ProductID: products[3].ID, Name: products[3].Name, Price: 15, Quantity: 2}},
			Total: 30, Address: users[0].Address, Note: "Gift for the on-call engineer. BAZAAR{0rd3r_1d0r_n0_0wn3rsh1p}", Invoice: "INV-1001.txt", CreatedAt: now},
		{Number: 1002, UserID: users[1].ID, Username: "alice", Items: []models.OrderItem{{ProductID: products[0].ID, Name: products[0].Name, Price: 19.99, Quantity: 1}},
			Total: 19.99, Address: users[1].Address, Invoice: "INV-1002.txt", CreatedAt: now},
	}
	docs = nil
	for _, o := range orders {
		docs = append(docs, o)
		if err := WriteInvoice(invoiceDir, o); err != nil {
			log.Printf("invoice write failed: %v", err)
		}
	}
	_, err = d.Collection("orders").InsertMany(ctx, docs)
	return err
}

// WriteInvoice stores a plain-text invoice for an order.
func WriteInvoice(dir string, o models.Order) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf("GOPHER BAZAAR INVOICE\nOrder #%d\nCustomer: %s\nShip to: %s\n\n", o.Number, o.Username, o.Address)
	for _, it := range o.Items {
		body += fmt.Sprintf("%3d x %-30s %10.2f\n", it.Quantity, it.Name, it.Price*float64(it.Quantity))
	}
	body += fmt.Sprintf("\nTOTAL: %.2f\n", o.Total)
	return os.WriteFile(filepath.Join(dir, o.Invoice), []byte(body), 0o644)
}
