package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"api_buku_nodp/models"
	"api_buku_nodp/utils"

	"github.com/gorilla/mux"
)

type BookHandler struct {
	DB *sql.DB
}

func NewBookHandler(db *sql.DB) *BookHandler {
	return &BookHandler{DB: db}
}

// List godoc
// @Summary      List semua buku
// @Tags         books
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} utils.APIResponse{data=[]models.Book}
// @Failure      401 {object} utils.APIResponse
// @Router       /books [get]
func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, title, category_id, description, image_url, release_year,
		       price, total_page, thickness, created_at, created_by, modified_at, modified_by
		FROM books
		ORDER BY id`

	rows, err := h.DB.Query(query)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to fetch books")
		return
	}
	defer rows.Close()

	books := []models.Book{}
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(
			&b.ID, &b.Title, &b.CategoryID, &b.Description, &b.ImageURL, &b.ReleaseYear,
			&b.Price, &b.TotalPage, &b.Thickness, &b.CreatedAt, &b.CreatedBy, &b.ModifiedAt, &b.ModifiedBy,
		); err != nil {
			utils.Error(w, http.StatusInternalServerError, "failed to scan book")
			return
		}
		books = append(books, b)
	}

	utils.Success(w, http.StatusOK, "books fetched successfully", books)
}

// Create godoc
// @Summary      Tambah buku baru
// @Description  thickness dihitung otomatis dari total_page (>100 = "tebal", selain itu = "tipis")
// @Tags         books
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.CreateBookRequest true "Book data"
// @Success      201 {object} utils.APIResponse{data=models.Book}
// @Failure      400 {object} utils.APIResponse
// @Router       /books [post]
func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		utils.Error(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.CategoryID == 0 {
		utils.Error(w, http.StatusBadRequest, "category_id is required")
		return
	}

	if err := validateReleaseYear(req.ReleaseYear); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if !h.categoryExists(req.CategoryID) {
		utils.Error(w, http.StatusBadRequest, "category not found for the given category_id")
		return
	}

	thickness := calculateThickness(req.TotalPage)

	var book models.Book
	query := `
		INSERT INTO books (title, category_id, description, image_url, release_year, price, total_page, thickness, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, title, category_id, description, image_url, release_year, price, total_page, thickness,
		          created_at, created_by, modified_at, modified_by`

	err := h.DB.QueryRow(
		query, req.Title, req.CategoryID, req.Description, req.ImageURL, req.ReleaseYear, req.Price, req.TotalPage, thickness, req.CreatedBy,
	).Scan(
		&book.ID, &book.Title, &book.CategoryID, &book.Description, &book.ImageURL, &book.ReleaseYear,
		&book.Price, &book.TotalPage, &book.Thickness, &book.CreatedAt, &book.CreatedBy, &book.ModifiedAt, &book.ModifiedBy,
	)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to create book")
		return
	}

	utils.Success(w, http.StatusCreated, "book created successfully", book)
}

func validateReleaseYear(year *int) error {
	if year == nil {
		return fmt.Errorf("release_year is required")
	}
	if *year < models.MinReleaseYear || *year > models.MaxReleaseYear {
		return fmt.Errorf("release_year must be between %d and %d", models.MinReleaseYear, models.MaxReleaseYear)
	}
	return nil
}

func calculateThickness(totalPage *int) string {
	if totalPage != nil && *totalPage > 100 {
		return "tebal"
	}
	return "tipis"
}

func (h *BookHandler) categoryExists(id int) bool {
	var exists bool
	_ = h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM categories WHERE id = $1)`, id).Scan(&exists)
	return exists
}

func (h *BookHandler) bookExists(id int) bool {
	var exists bool
	_ = h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM books WHERE id = $1)`, id).Scan(&exists)
	return exists
}

// GetByID godoc
// @Summary      Detail buku
// @Tags         books
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Book ID"
// @Success      200 {object} utils.APIResponse{data=models.Book}
// @Failure      404 {object} utils.APIResponse
// @Router       /books/{id} [get]
func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid book id")
		return
	}

	query := `
		SELECT id, title, category_id, description, image_url, release_year,
		       price, total_page, thickness, created_at, created_by, modified_at, modified_by
		FROM books
		WHERE id = $1`

	var book models.Book
	err = h.DB.QueryRow(query, id).Scan(
		&book.ID, &book.Title, &book.CategoryID, &book.Description, &book.ImageURL, &book.ReleaseYear,
		&book.Price, &book.TotalPage, &book.Thickness, &book.CreatedAt, &book.CreatedBy, &book.ModifiedAt, &book.ModifiedBy,
	)

	if err == sql.ErrNoRows {
		utils.Error(w, http.StatusNotFound, "book not found")
		return
	} else if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to fetch book")
		return
	}

	utils.Success(w, http.StatusOK, "book fetched successfully", book)
}

// Update godoc
// @Summary      Update buku
// @Tags         books
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path int true "Book ID"
// @Param        request body models.UpdateBookRequest true "Book data"
// @Success      200 {object} utils.APIResponse{data=models.Book}
// @Failure      404 {object} utils.APIResponse
// @Router       /books/{id} [put]
func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid book id")
		return
	}

	var req models.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		utils.Error(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.CategoryID == 0 {
		utils.Error(w, http.StatusBadRequest, "category_id is required")
		return
	}
	if err := validateReleaseYear(req.ReleaseYear); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if !h.bookExists(id) {
		utils.Error(w, http.StatusNotFound, "book not found, cannot update")
		return
	}
	if !h.categoryExists(req.CategoryID) {
		utils.Error(w, http.StatusBadRequest, "category not found for the given category_id")
		return
	}

	thickness := calculateThickness(req.TotalPage)

	query := `
		UPDATE books
		SET title = $1, category_id = $2, description = $3, image_url = $4, release_year = $5,
		    price = $6, total_page = $7, thickness = $8, modified_by = $9, modified_at = NOW()
		WHERE id = $10
		RETURNING id, title, category_id, description, image_url, release_year, price, total_page, thickness,
		          created_at, created_by, modified_at, modified_by`

	var book models.Book
	err = h.DB.QueryRow(
		query, req.Title, req.CategoryID, req.Description, req.ImageURL, req.ReleaseYear,
		req.Price, req.TotalPage, thickness, req.ModifiedBy, id,
	).Scan(
		&book.ID, &book.Title, &book.CategoryID, &book.Description, &book.ImageURL, &book.ReleaseYear,
		&book.Price, &book.TotalPage, &book.Thickness, &book.CreatedAt, &book.CreatedBy, &book.ModifiedAt, &book.ModifiedBy,
	)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to update book")
		return
	}

	utils.Success(w, http.StatusOK, "book updated successfully", book)
}

// Delete godoc
// @Summary      Hapus buku
// @Tags         books
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Book ID"
// @Success      200 {object} utils.APIResponse
// @Failure      404 {object} utils.APIResponse
// @Router       /books/{id} [delete]
func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid book id")
		return
	}

	if !h.bookExists(id) {
		utils.Error(w, http.StatusNotFound, "book not found, cannot delete")
		return
	}

	if _, err := h.DB.Exec(`DELETE FROM books WHERE id = $1`, id); err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to delete book")
		return
	}

	utils.Success(w, http.StatusOK, "book deleted successfully", nil)
}
