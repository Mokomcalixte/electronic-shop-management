package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ghisl/electronic-shop-api/internal/db"
	"github.com/ghisl/electronic-shop-api/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type Product struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	PurchasePrice float64 `json:"purchasePrice"`
	SellingPrice  float64 `json:"sellingPrice"`
	Stock         int     `json:"stock"`
}

type ProductPublic struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	SellingPrice float64 `json:"sellingPrice"`
	Stock        int     `json:"stock"`
}

// Produit pour le catalogue public (tous shops)
type ProductCatalogPublic struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	SellingPrice float64 `json:"sellingPrice"`
	ShopName     string  `json:"shopName"`
}

// CreateProduct godoc
// @Summary Create product
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body Product true "Product payload"
// @Success 200 {object} Product
// @Failure 400 {string} string
// @Router /products [post]
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)
	role := r.Context().Value(middleware.CtxRole).(string)

	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if p.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	err := db.DB.QueryRow(ctx, `
		INSERT INTO products (name, category, purchase_price, selling_price, stock, shop_id)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id
	`, p.Name, p.Category, p.PurchasePrice, p.SellingPrice, p.Stock, shopID).Scan(&p.ID)

	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Masquer purchasePrice pour Admin/Staff
	if role != "SuperAdmin" {
		_ = json.NewEncoder(w).Encode(ProductPublic{
			ID:           p.ID,
			Name:         p.Name,
			Category:     p.Category,
			SellingPrice: p.SellingPrice,
			Stock:        p.Stock,
		})
		return
	}

	_ = json.NewEncoder(w).Encode(p)
}

// GetProducts godoc
// @Summary List products (by shop from JWT)
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Success 200 {array} ProductPublic
// @Router /products [get]
func GetProducts(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)
	role := r.Context().Value(middleware.CtxRole).(string)

	ctx := context.Background()
	rows, err := db.DB.Query(ctx, `
		SELECT id, name, category, purchase_price, selling_price, stock
		FROM products
		WHERE shop_id=$1
		ORDER BY id
	`, shopID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "application/json")

	// SuperAdmin voit aussi purchasePrice
	if role == "SuperAdmin" {
		products := []Product{}
		for rows.Next() {
			var p Product
			if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.PurchasePrice, &p.SellingPrice, &p.Stock); err != nil {
				http.Error(w, "scan error", http.StatusInternalServerError)
				return
			}
			products = append(products, p)
		}
		_ = json.NewEncoder(w).Encode(products)
		return
	}

	// Admin / Staff : version publique
	products := []ProductPublic{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.PurchasePrice, &p.SellingPrice, &p.Stock); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		products = append(products, ProductPublic{
			ID:           p.ID,
			Name:         p.Name,
			Category:     p.Category,
			SellingPrice: p.SellingPrice,
			Stock:        p.Stock,
		})
	}
	_ = json.NewEncoder(w).Encode(products)
}

// UpdateProduct godoc
// @Summary Update product
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param request body Product true "Product payload"
// @Success 200 {object} map[string]string
// @Failure 404 {string} string
// @Router /products/{id} [put]
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)

	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	cmd, err := db.DB.Exec(ctx, `
		UPDATE products
		SET name=$1, category=$2, purchase_price=$3, selling_price=$4, stock=$5
		WHERE id=$6 AND shop_id=$7
	`, p.Name, p.Category, p.PurchasePrice, p.SellingPrice, p.Stock, idStr, shopID)

	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if cmd.RowsAffected() == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

// DeleteProduct godoc
// @Summary Delete product
// @Tags Products
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 204 {string} string
// @Failure 404 {string} string
// @Router /products/{id} [delete]
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)

	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	cmd, err := db.DB.Exec(ctx, `
		DELETE FROM products
		WHERE id=$1 AND shop_id=$2
	`, idStr, shopID)

	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if cmd.RowsAffected() == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetAllPublicProducts godoc
// @Summary Public catalog - all products from all shops
// @Tags Public
// @Produce json
// @Success 200 {array} ProductCatalogPublic
// @Router /public/products [get]
func GetAllPublicProducts(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	rows, err := db.DB.Query(ctx, `
		SELECT p.id, p.name, p.category, p.selling_price, s.name
		FROM products p
		JOIN shops s ON s.id = p.shop_id
		ORDER BY s.name, p.name
	`)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	products := []ProductCatalogPublic{}
	for rows.Next() {
		var p ProductCatalogPublic
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.SellingPrice, &p.ShopName); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(products)
}
