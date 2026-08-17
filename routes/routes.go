package routes

import (
	"database/sql"
	"net/http"

	"api_buku_nodp/handlers"
	"api_buku_nodp/middleware"

	_ "api_buku_nodp/docs"

	"github.com/gorilla/mux"

	httpSwagger "github.com/swaggo/http-swagger"
)

func SetupRouter(db *sql.DB) *mux.Router {
	router := mux.NewRouter()

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	authHandler := handlers.NewAuthHandler(db)
	categoryHandler := handlers.NewCategoryHandler(db)
	bookHandler := handlers.NewBookHandler(db)

	api := router.PathPrefix("/api").Subrouter()

	// ---------- PUBLIC ----------
	api.HandleFunc("/users/login", authHandler.Login).Methods(http.MethodPost)

	// ---------- PROTECTED (wajib JWT) ----------
	protected := api.PathPrefix("").Subrouter()
	protected.Use(middleware.JWTAuth)

	protected.HandleFunc("/categories", categoryHandler.List).Methods(http.MethodGet)
	protected.HandleFunc("/categories", categoryHandler.Create).Methods(http.MethodPost)
	protected.HandleFunc("/categories/{id}", categoryHandler.GetByID).Methods(http.MethodGet)
	protected.HandleFunc("/categories/{id}", categoryHandler.Update).Methods(http.MethodPut)
	protected.HandleFunc("/categories/{id}", categoryHandler.Delete).Methods(http.MethodDelete)
	protected.HandleFunc("/categories/{id}/books", categoryHandler.BooksByCategory).Methods(http.MethodGet)

	// Books
	protected.HandleFunc("/books", bookHandler.List).Methods(http.MethodGet)
	protected.HandleFunc("/books", bookHandler.Create).Methods(http.MethodPost)
	protected.HandleFunc("/books/{id}", bookHandler.GetByID).Methods(http.MethodGet)
	protected.HandleFunc("/books/{id}", bookHandler.Update).Methods(http.MethodPut)
	protected.HandleFunc("/books/{id}", bookHandler.Delete).Methods(http.MethodDelete)

	return router
}
