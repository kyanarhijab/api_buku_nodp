package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"api_buku_nodp/models"
	"api_buku_nodp/utils"

	"github.com/gorilla/mux"
)

type CategoryHandler struct {
	DB *sql.DB
}

func NewCategoryHandler(db *sql.DB) *CategoryHandler {
	return &CategoryHandler{DB: db}
}

// List godoc
// @Summary      List semua kategori
// @Tags         categories
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} utils.APIResponse{data=[]models.Category}
// @Failure      401 {object} utils.APIResponse
// @Router       /categories [get]
func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, name, created_at, created_by, modified_at, modified_by FROM categories ORDER BY id`)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}
	defer rows.Close()

	categories := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt, &c.CreatedBy, &c.ModifiedAt, &c.ModifiedBy); err != nil {
			utils.Error(w, http.StatusInternalServerError, "failed to scan category")
			return
		}
		categories = append(categories, c)
	}

	utils.Success(w, http.StatusOK, "categories fetched successfully", categories)
}

// Create godoc
// @Summary      Tambah kategori baru
// @Tags         categories
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.CreateCategoryRequest true "Category data"
// @Success      201 {object} utils.APIResponse{data=models.Category}
// @Failure      400 {object} utils.APIResponse
// @Router       /categories [post]
func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		utils.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	var category models.Category
	query := `
		INSERT INTO categories (name, created_by)
		VALUES ($1, $2)
		RETURNING id, name, created_at, created_by, modified_at, modified_by`

	err := h.DB.QueryRow(query, req.Name, req.CreatedBy).Scan(
		&category.ID, &category.Name, &category.CreatedAt, &category.CreatedBy, &category.ModifiedAt, &category.ModifiedBy,
	)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to create category")
		return
	}

	utils.Success(w, http.StatusCreated, "category created successfully", category)
}

// GetByID godoc
// @Summary      Detail kategori
// @Tags         categories
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Category ID"
// @Success      200 {object} utils.APIResponse{data=models.Category}
// @Failure      404 {object} utils.APIResponse
// @Router       /categories/{id} [get]
func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid category id")
		return
	}

	var category models.Category
	query := `SELECT id, name, created_at, created_by, modified_at, modified_by FROM categories WHERE id = $1`
	err = h.DB.QueryRow(query, id).Scan(
		&category.ID, &category.Name, &category.CreatedAt, &category.CreatedBy, &category.ModifiedAt, &category.ModifiedBy,
	)

	if err == sql.ErrNoRows {
		utils.Error(w, http.StatusNotFound, "category not found")
		return
	} else if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to fetch category")
		return
	}

	utils.Success(w, http.StatusOK, "category fetched successfully", category)
}

// Update godoc
// @Summary      Update kategori
// @Tags         categories
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path int true "Category ID"
// @Param        request body models.UpdateCategoryRequest true "Category data"
// @Success      200 {object} utils.APIResponse{data=models.Category}
// @Failure      404 {object} utils.APIResponse
// @Router       /categories/{id} [put]
func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid category id")
		return
	}

	var req models.UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		utils.Error(w, http.StatusBadRequest, "name is required")
		return
	}

	if !h.categoryExists(id) {
		utils.Error(w, http.StatusNotFound, "category not found, cannot update")
		return
	}

	var category models.Category
	query := `
		UPDATE categories
		SET name = $1, modified_by = $2, modified_at = NOW()
		WHERE id = $3
		RETURNING id, name, created_at, created_by, modified_at, modified_by`

	err = h.DB.QueryRow(query, req.Name, req.ModifiedBy, id).Scan(
		&category.ID, &category.Name, &category.CreatedAt, &category.CreatedBy, &category.ModifiedAt, &category.ModifiedBy,
	)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to update category")
		return
	}

	utils.Success(w, http.StatusOK, "category updated successfully", category)
}

// Delete godoc
// @Summary      Hapus kategori
// @Tags         categories
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Category ID"
// @Success      200 {object} utils.APIResponse
// @Failure      404 {object} utils.APIResponse
// @Router       /categories/{id} [delete]
func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid category id")
		return
	}

	if !h.categoryExists(id) {
		utils.Error(w, http.StatusNotFound, "category not found, cannot delete")
		return
	}

	if _, err := h.DB.Exec(`DELETE FROM categories WHERE id = $1`, id); err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to delete category")
		return
	}

	utils.Success(w, http.StatusOK, "category deleted successfully", nil)
}

// BooksByCategory godoc
// @Summary      List buku berdasarkan kategori
// @Tags         categories
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Category ID"
// @Success      200 {object} utils.APIResponse{data=[]models.Book}
// @Failure      404 {object} utils.APIResponse
// @Router       /categories/{id}/books [get]
func (h *CategoryHandler) BooksByCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid category id")
		return
	}

	if !h.categoryExists(id) {
		utils.Error(w, http.StatusNotFound, "category not found")
		return
	}

	query := `
		SELECT id, title, category_id, description, image_url, release_year,
		       price, total_page, thickness, created_at, created_by, modified_at, modified_by
		FROM books
		WHERE category_id = $1
		ORDER BY id`

	rows, err := h.DB.Query(query, id)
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

func (h *CategoryHandler) categoryExists(id int) bool {
	var exists bool
	_ = h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM categories WHERE id = $1)`, id).Scan(&exists)
	return exists
}
