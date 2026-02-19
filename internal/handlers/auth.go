package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ghisl/electronic-shop-api/internal/auth"
	"github.com/ghisl/electronic-shop-api/internal/db"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	ShopName string `json:"shopName"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"` // SuperAdmin/Admin/Staff
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token  string `json:"token"`
	UserID int    `json:"userID"`
	ShopID int    `json:"shopID"`
	Role   string `json:"role"`
}

// Register godoc
// @Summary Register shop and first user
// @Description Creates a new shop and its first user. Returns JWT.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Register payload"
// @Success 200 {object} AuthResponse
// @Failure 400 {string} string
// @Router /register [post]
func Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Role = strings.TrimSpace(req.Role)
	if req.Role == "" {
		req.Role = "SuperAdmin"
	}

	if req.ShopName == "" || req.Name == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "hash error", http.StatusInternalServerError)
		return
	}

	ctx := context.Background()

	tx, err := db.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	var shopID int
	if err := tx.QueryRow(ctx, `INSERT INTO shops (name) VALUES ($1) RETURNING id`, req.ShopName).Scan(&shopID); err != nil {
		http.Error(w, "db error (shop)", http.StatusInternalServerError)
		return
	}

	var userID int
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (name, email, password, role, shop_id)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id
	`, req.Name, req.Email, string(hash), req.Role, shopID).Scan(&userID); err != nil {
		http.Error(w, "db error (user)", http.StatusBadRequest)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "db commit error", http.StatusInternalServerError)
		return
	}

	token, err := auth.GenerateJWT(userID, req.Role, shopID)
	if err != nil {
		http.Error(w, "token error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(AuthResponse{
		Token:  token,
		UserID: userID,
		ShopID: shopID,
		Role:   req.Role,
	})
}

// Login godoc
// @Summary Login
// @Description Authenticate user and return JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login payload"
// @Success 200 {object} AuthResponse
// @Failure 401 {string} string
// @Router /login [post]
func Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	var userID, shopID int
	var role, hashed string

	err := db.DB.QueryRow(ctx, `
		SELECT id, shop_id, role, password
		FROM users
		WHERE email=$1
	`, req.Email).Scan(&userID, &shopID, &role, &hashed)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(req.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateJWT(userID, role, shopID)
	if err != nil {
		http.Error(w, "token error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(AuthResponse{
		Token:  token,
		UserID: userID,
		ShopID: shopID,
		Role:   role,
	})
}
