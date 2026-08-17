Bookstore API

REST API untuk mengelola Books dan Categories menggunakan Go, PostgreSQL, JWT Authentication, dan Swagger UI.

Project ini dibuat sebagai backend API dengan konsep CRUD, authentication, validation, serta dokumentasi API menggunakan Swagger.

* Tech Stack
Go
Gorilla Mux — routing HTTP
PostgreSQL — database
JWT — authentication
Swagger / Swaggo — API documentation
godotenv — environment configuration
lib/pq — PostgreSQL driver
* Project Structure
api_buku_nodp/
│
├── config/
│   └── database.go
│
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── handlers/
│   ├── auth_handler.go
│   ├── category_handler.go
│   └── book_handler.go
│
├── middleware/
│   └── jwt_auth.go
│
├── models/
│   ├── book.go
│   ├── category.go
│   └── user.go
│
├── routes/
│   └── routes.go
│
├── utils/
│   ├── hash.go
│   ├── jwt.go
│   └── response.go
│
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── main.go

* API Documentation

Swagger UI dapat digunakan untuk melihat dan melakukan testing terhadap seluruh endpoint API.

Setelah server berjalan, buka:

http://localhost:8080/swagger/index.html

Swagger menyediakan dokumentasi untuk:

Authentication
Categories
Books

Endpoint yang membutuhkan authentication dapat dites langsung melalui Swagger menggunakan tombol:

Authorize

Kemudian masukkan:

Bearer <JWT_TOKEN># api_buku_nodp
