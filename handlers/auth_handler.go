package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"api_buku_nodp/models"
	"api_buku_nodp/utils"
)

type AuthHandler struct {
	DB *sql.DB
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{DB: db}
}

// Login godoc
// @Summary      Login user
// @Description  Login menggunakan username & password, mengembalikan JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body models.LoginRequest true "Login credentials"
// @Success      200 {object} utils.APIResponse{data=models.LoginResponse}
// @Failure      400 {object} utils.APIResponse
// @Failure      401 {object} utils.APIResponse
// @Router       /users/login [post]

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		utils.Error(w, http.StatusBadRequest, "username and password are required")
		return
	}

	var user models.User
	query := `SELECT id, username, password FROM users WHERE username = $1`
	err := h.DB.QueryRow(query, req.Username).Scan(&user.ID, &user.Username, &user.Password)

	if err == sql.ErrNoRows {
		utils.Error(w, http.StatusUnauthorized, "invalid username or password")
		return
	} else if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to query user")
		return
	}

	if !utils.CheckPasswordHash(req.Password, user.Password) {
		utils.Error(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	token, expiresAt, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		utils.Error(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	utils.Success(w, http.StatusOK, "login successful", models.LoginResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresAt: expiresAt,
	})
}
