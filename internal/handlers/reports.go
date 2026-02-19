package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/ghisl/electronic-shop-api/internal/db"
	"github.com/ghisl/electronic-shop-api/internal/middleware"
)

type LowStockProduct struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Stock int    `json:"stock"`
}

type DashboardResponse struct {
	TotalSales    float64           `json:"totalSales"`
	TotalExpenses float64           `json:"totalExpenses"`
	Cogs          float64           `json:"cogs"`
	NetProfit     float64           `json:"netProfit"`
	LowStockItems []LowStockProduct `json:"lowStockItems"`
}

// DashboardReport godoc
// @Summary Dashboard report
// @Description Returns total sales, expenses, net profit, and low-stock items (SuperAdmin only)
// @Tags Reports
// @Produce json
// @Security BearerAuth
// @Success 200 {object} DashboardResponse
// @Router /reports/dashboard [get]
func DashboardReport(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)
	ctx := context.Background()

	var totalSales float64
	_ = db.DB.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM transactions
		WHERE shop_id=$1 AND type='Sale'
	`, shopID).Scan(&totalSales)

	var totalExpenses float64
	_ = db.DB.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM transactions
		WHERE shop_id=$1 AND type IN ('Expense','Withdrawal')
	`, shopID).Scan(&totalExpenses)

	var cogs float64
	_ = db.DB.QueryRow(ctx, `
		SELECT COALESCE(SUM(t.quantity * p.purchase_price), 0)
		FROM transactions t
		JOIN products p ON p.id = t.product_id
		WHERE t.shop_id=$1 AND t.type='Sale'
	`, shopID).Scan(&cogs)

	netProfit := totalSales - totalExpenses - cogs

	rows, err := db.DB.Query(ctx, `
		SELECT id, name, stock
		FROM products
		WHERE shop_id=$1 AND stock < 5
		ORDER BY stock ASC, id ASC
	`, shopID)
	if err != nil {
		http.Error(w, "db error (low stock)", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	lowStock := []LowStockProduct{}
	for rows.Next() {
		var p LowStockProduct
		if err := rows.Scan(&p.ID, &p.Name, &p.Stock); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		lowStock = append(lowStock, p)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(DashboardResponse{
		TotalSales:    totalSales,
		TotalExpenses: totalExpenses,
		Cogs:          cogs,
		NetProfit:     netProfit,
		LowStockItems: lowStock,
	})
}
