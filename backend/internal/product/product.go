// Package product gère le catalogue des produits du dépôt.
package product

import (
	"errors"
	"time"
)

// Product est un article du dépôt (schéma Product du contrat).
type Product struct {
	ID           int64     `json:"id"`
	SKU          string    `json:"sku"`
	Name         string    `json:"name"`
	Unit         string    `json:"unit"`
	MinThreshold int       `json:"minThreshold"`
	CreatedAt    time.Time `json:"createdAt"`
}

// NewProduct contient les données de création d'un produit (schéma NewProduct).
type NewProduct struct {
	SKU          string
	Name         string
	Unit         string
	MinThreshold int
}

// ProductUpdate contient les champs modifiables ; nil signifie « inchangé ».
type ProductUpdate struct {
	Name         *string
	Unit         *string
	MinThreshold *int
}

// Limites de longueur, comptées en caractères (runes) après retrait des espaces.
const (
	maxSKULen  = 50
	maxNameLen = 200
	maxUnitLen = 20
)

var (
	// ErrNotFound : le produit n'existe pas.
	ErrNotFound = errors.New("produit introuvable")
	// ErrDuplicateSKU : un autre produit utilise déjà ce SKU (sans tenir compte de la casse).
	ErrDuplicateSKU = errors.New("SKU déjà utilisé")
	// ErrHasMovements : le produit a des mouvements de stock et ne peut pas être supprimé.
	ErrHasMovements = errors.New("le produit a des mouvements de stock")
	// ErrInvalidInput : données invalides.
	ErrInvalidInput = errors.New("données invalides")
)
