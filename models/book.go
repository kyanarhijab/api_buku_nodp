package models

import "time"

type Book struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	CategoryID  int        `json:"category_id"`
	Description *string    `json:"description,omitempty"`
	ImageURL    *string    `json:"image_url,omitempty"`
	ReleaseYear *int       `json:"release_year,omitempty"`
	Price       *float64   `json:"price,omitempty"`
	TotalPage   *int       `json:"total_page,omitempty"`
	Thickness   *string    `json:"thickness,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   *string    `json:"created_by,omitempty"`
	ModifiedAt  *time.Time `json:"modified_at,omitempty"`
	ModifiedBy  *string    `json:"modified_by,omitempty"`
}

type CreateBookRequest struct {
	Title       string   `json:"title"`
	CategoryID  int      `json:"category_id"`
	Description *string  `json:"description"`
	ImageURL    *string  `json:"image_url"`
	ReleaseYear *int     `json:"release_year"`
	Price       *float64 `json:"price"`
	TotalPage   *int     `json:"total_page"`
	CreatedBy   *string  `json:"created_by"`
}

type UpdateBookRequest struct {
	Title       string   `json:"title"`
	CategoryID  int      `json:"category_id"`
	Description *string  `json:"description"`
	ImageURL    *string  `json:"image_url"`
	ReleaseYear *int     `json:"release_year"`
	Price       *float64 `json:"price"`
	TotalPage   *int     `json:"total_page"`
	ModifiedBy  *string  `json:"modified_by"`
}

const (
	MinReleaseYear = 1980
	MaxReleaseYear = 2024
)
