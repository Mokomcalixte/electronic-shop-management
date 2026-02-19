// @title Electronic Shop Management System API
// @version 1.0
// @description Secure Multi-Tenant Electronic Shop Management API in Go.
// @host localhost:8080
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "github.com/ghisl/electronic-shop-api/docs"

	"github.com/ghisl/electronic-shop-api/internal/db"
	"github.com/ghisl/electronic-shop-api/internal/handlers"
	"github.com/ghisl/electronic-shop-api/internal/middleware"
)

// Health godoc
// @Summary Health check
// @Description Check if API is running
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	_ = godotenv.Load()

	if err := db.Connect(); err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	log.Println("Database connected successfully")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := chi.NewRouter()

	// 🟢 Routes publiques
	r.Get("/health", Health)
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Post("/register", handlers.Register)
	r.Post("/login", handlers.Login)

	// Catalogue public, sans auth
	r.Get("/public/products", handlers.GetAllPublicProducts)

	// 🔐 Routes protégées (JWT obligatoire)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthRequired)

		// 👥 Users (SuperAdmin uniquement)
		r.With(middleware.RequireRole("SuperAdmin")).Post("/users", handlers.CreateUser)
		r.With(middleware.RequireRole("SuperAdmin")).Get("/users", handlers.GetUsers)

		// 📦 Products
		r.With(middleware.RequireRole("Staff", "Admin", "SuperAdmin")).Get("/products", handlers.GetProducts)
		r.With(middleware.RequireRole("Admin", "SuperAdmin")).Post("/products", handlers.CreateProduct)
		r.With(middleware.RequireRole("Admin", "SuperAdmin")).Put("/products/{id}", handlers.UpdateProduct)
		r.With(middleware.RequireRole("Admin", "SuperAdmin")).Delete("/products/{id}", handlers.DeleteProduct)

		// 💰 Transactions
		r.With(middleware.RequireRole("Admin", "SuperAdmin")).Post("/transactions", handlers.CreateTransaction)
		r.With(middleware.RequireRole("Admin", "SuperAdmin")).Get("/transactions", handlers.GetTransactions)

		// 📊 Reports (Admin + SuperAdmin)
		r.With(middleware.RequireRole("Admin", "SuperAdmin")).Get("/reports/dashboard", handlers.DashboardReport)
	})

	// 🌐 Frontend statique (HTML/CSS/JS) servi depuis ./web
	fileServer := http.FileServer(http.Dir("./web"))
	r.Handle("/app/*", http.StripPrefix("/app/", fileServer))

	log.Println("API listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
