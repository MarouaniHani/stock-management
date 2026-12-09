// Package movement gère les mouvements de stock (entrées, sorties) et le stock actuel.
package movement

import (
	"errors"
	"time"
)

// Type est le sens d'un mouvement (schéma MovementType).
type Type string

const (
	// TypeIn : entrée (réception).
	TypeIn Type = "in"
	// TypeOut : sortie (expédition).
	TypeOut Type = "out"
)

// Movement est un mouvement de stock enregistré (schéma Movement).
type Movement struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"productId"`
	Type      Type      `json:"type"`
	Quantity  int64     `json:"quantity"`
	Date      time.Time `json:"date"`
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// NewMovement contient les données de création d'un mouvement (schéma NewMovement).
// Date nil signifie « maintenant » ; Comment vide signifie « pas de commentaire ».
type NewMovement struct {
	ProductID int64
	Type      Type
	Quantity  int64
	Date      *time.Time
	Comment   string
}

// StockLevel est le stock actuel d'un produit (schéma StockLevel).
type StockLevel struct {
	ProductID      int64  `json:"productId"`
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Unit           string `json:"unit"`
	MinThreshold   int    `json:"minThreshold"`
	Quantity       int64  `json:"quantity"`
	BelowThreshold bool   `json:"belowThreshold"`
}

const (
	minQuantity      = 1
	maxQuantity      = 1_000_000_000
	maxCommentLen    = 500
	futureDateMargin = 5 * time.Minute
)

var (
	// ErrInvalidInput : données invalides (400).
	ErrInvalidInput = errors.New("données invalides")
	// ErrProductNotFound : le produit n'existe pas (404).
	ErrProductNotFound = errors.New("produit introuvable")
	// ErrInsufficientStock : la sortie rendrait le stock négatif (409).
	ErrInsufficientStock = errors.New("stock insuffisant")
)
