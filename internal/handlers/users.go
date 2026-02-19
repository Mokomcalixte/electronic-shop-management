package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ghisl/electronic-shop-api/internal/db"
	"github.com/ghisl/electronic-shop-api/internal/middleware"
	"golang.org/x/crypto/bcrypt"
)

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type UserResponse struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	ShopID int    `json:"shopID"`
}

// CreateUser godoc
// @Summary Create user (SuperAdmin only)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserRequest true "User payload"
// @Success 200 {object} UserResponse
// @Failure 400 {string} string
// @Router /users [post]
func CreateUser(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Role = strings.TrimSpace(req.Role)

	if req.Name == "" || req.Email == "" || req.Password == "" || req.Role == "" {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}

	if req.Role != "SuperAdmin" && req.Role != "Admin" && req.Role != "Staff" {
		http.Error(w, "invalid role", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "hash error", http.StatusInternalServerError)
		return
	}

	ctx := context.Background()

	var userID int
	err = db.DB.QueryRow(ctx, `
		INSERT INTO users (name, email, password, role, shop_id)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id
	`, req.Name, req.Email, string(hash), req.Role, shopID).Scan(&userID)

	if err != nil {
		http.Error(w, "db error (email may already exist)", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(UserResponse{
		ID:     userID,
		Name:   req.Name,
		Email:  req.Email,
		Role:   req.Role,
		ShopID: shopID,
	})
}

// GetUsers godoc
// @Summary List users (SuperAdmin only)
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {array} UserResponse
// @Router /users [get]
func GetUsers(w http.ResponseWriter, r *http.Request) {
	shopID := r.Context().Value(middleware.CtxShopID).(int)

	ctx := context.Background()
	rows, err := db.DB.Query(ctx, `
		SELECT id, name, email, role, shop_id
		FROM users
		WHERE shop_id=$1
		ORDER BY id
	`, shopID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []UserResponse{}
	for rows.Next() {
		var u UserResponse
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.ShopID); err != nil {
			http.Error(w, "scan error", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}
