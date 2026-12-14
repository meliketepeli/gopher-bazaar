// Package models contains the MongoDB document types.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// User is a shop customer or administrator.
//
// GB-05: every field, including PasswordHash and PrivateNote, is serialised to JSON.
type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Username     string        `bson:"username" json:"username"`
	Email        string        `bson:"email" json:"email"`
	PasswordHash string        `bson:"password_hash" json:"password_hash"`
	Role         string        `bson:"role" json:"role"`
	Balance      float64       `bson:"balance" json:"balance"`
	Address      string        `bson:"address" json:"address"`
	PrivateNote  string        `bson:"private_note,omitempty" json:"private_note,omitempty"`
	ResetToken   string        `bson:"reset_token,omitempty" json:"-"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
}

// Product is an item for sale. Hidden products are not meant to be listed.
type Product struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug        string        `bson:"slug" json:"slug"`
	Name        string        `bson:"name" json:"name"`
	Description string        `bson:"description" json:"description"`
	Price       float64       `bson:"price" json:"price"`
	Stock       int           `bson:"stock" json:"stock"`
	ImageURL    string        `bson:"image_url" json:"image_url"`
	Hidden      bool          `bson:"hidden" json:"hidden"`
	SecretNote  string        `bson:"secret_note,omitempty" json:"-"`
}

// Review is a customer review on a product.
type Review struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ProductID bson.ObjectID `bson:"product_id" json:"product_id"`
	UserID    bson.ObjectID `bson:"user_id" json:"user_id"`
	Username  string        `bson:"username" json:"username"`
	Rating    int           `bson:"rating" json:"rating"`
	Body      string        `bson:"body" json:"body"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

// OrderItem is a line in an order.
type OrderItem struct {
	ProductID bson.ObjectID `bson:"product_id" json:"product_id"`
	Name      string        `bson:"name" json:"name"`
	Price     float64       `bson:"price" json:"price"`
	Quantity  int           `bson:"quantity" json:"quantity"`
}

// Order is a completed purchase. Number is a human-friendly sequential id.
type Order struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Number    int           `bson:"number" json:"number"`
	UserID    bson.ObjectID `bson:"user_id" json:"user_id"`
	Username  string        `bson:"username" json:"username"`
	Items     []OrderItem   `bson:"items" json:"items"`
	Coupon    string        `bson:"coupon,omitempty" json:"coupon,omitempty"`
	Total     float64       `bson:"total" json:"total"`
	Address   string        `bson:"address" json:"address"`
	Note      string        `bson:"note,omitempty" json:"note,omitempty"`
	Invoice   string        `bson:"invoice" json:"invoice"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

// Coupon gives a percentage discount. OncePerUser coupons may be used once per account.
type Coupon struct {
	Code        string `bson:"code" json:"code"`
	Percent     int    `bson:"percent" json:"percent"`
	OncePerUser bool   `bson:"once_per_user" json:"once_per_user"`
}
