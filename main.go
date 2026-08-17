// @title           API BUKU NODP
// @version         1.0
// @description     API untuk mengelola buku dan kategori.
// @host            localhost:8080
// @BasePath        /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Ketik "Bearer" diikuti spasi dan token JWT. Contoh: "Bearer eyJhbGci..."
package main

import (
	"log"
	"net/http"
	"os"

	"api_buku_nodp/config"
	"api_buku_nodp/routes"

	_ "api_buku_nodp/docs"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment variables")
	}

	db := config.ConnectDB()
	defer db.Close()

	router := routes.SetupRouter(db)

	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "8080"
	}

	log.Printf("server running on port %s", port)
	log.Printf("swagger docs available at http://localhost:%s/swagger/index.html", port)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
