package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ghisl/electronic-shop-api/internal/db"
	"github.com/ghisl/electronic-shop-api/internal/middleware"
)

type TransactionRequest struct {
	Type      string  `json:"type"`      // Sale, Expense, Withdrawal
	ProductID *int    `json:"productID"` // nullable
	Quantity  *int    `json:"quantity"`  // nullable
	Amount    float64 `json:"amount"`
}

type Transaction struct {
	ID        int     `json:"id"`
	Type      string  `json:"type"`
	ProductID *int    `json:"productID"`
	Quantity  *int    `json:"quantity"`
	Amount    float64 `json:"amount"`
	CreatedAt string  `json:"createdAt"` // string pour JSON
}

type IDResponse struct {
	ID int `json:"id"`
}

// CreateTransaction godoc
// @Summary Create transaction
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body TransactionRequest true "Transaction payload"
// @Success 200 {object} IDResponse
// @Failure 400 {string} string
// @Router /transactions [post]
func CreateTransaction(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)

	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Type != "Sale" && req.Type != "Expense" && req.Type != "Withdrawal" {
		http.Error(w, "invalid type", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		http.Error(w, "amount must be > 0", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	tx, err := db.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	// Logique de stock pour les ventes
	if req.Type == "Sale" {
		if req.ProductID == nil || req.Quantity == nil || *req.Quantity <= 0 {
			http.Error(w, "productID and quantity required for Sale", http.StatusBadRequest)
			return
		}

		var stock int
		err = tx.QueryRow(ctx, `
			SELECT stock FROM products
			WHERE id=$1 AND shop_id=$2
		`, *req.ProductID, shopID).Scan(&stock)
		if err != nil {
			http.Error(w, "product not found", http.StatusNotFound)
			return
		}
		if stock < *req.Quantity {
			http.Error(w, "insufficient stock", http.StatusBadRequest)
			return
		}

		_, err = tx.Exec(ctx, `
			UPDATE products
			SET stock = stock - $1
			WHERE id=$2 AND shop_id=$3
		`, *req.Quantity, *req.ProductID, shopID)
		if err != nil {
			http.Error(w, "db error (update stock)", http.StatusInternalServerError)
			return
		}
	} else {
		// Pour Expense / Withdrawal on force à null
		req.ProductID = nil
		req.Quantity = nil
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO transactions (type, product_id, quantity, amount, shop_id)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id
	`, req.Type, req.ProductID, req.Quantity, req.Amount, shopID).Scan(&id)
	if err != nil {
		http.Error(w, "db error (insert)", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "db commit error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(IDResponse{ID: id})
}

// GetTransactions godoc
// @Summary List transactions
// @Tags Transactions
// @Produce json
// @Security BearerAuth
// @Success 200 {array} Transaction
// @Router /transactions [get]
func GetTransactions(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)

	ctx := context.Background()
	rows, err := db.DB.Query(ctx, `
		SELECT 
			id, 
			type, 
			product_id, 
			quantity, 
			amount, 
			TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SS') AS created_at
		FROM transactions
		WHERE shop_id=$1
		ORDER BY id DESC
	`, shopID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	transactions := []Transaction{}
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.ID, &t.Type, &t.ProductID, &t.Quantity, &t.Amount, &t.CreatedAt); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		transactions = append(transactions, t)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(transactions)
}
