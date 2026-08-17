package models

import "time"

type Category struct {
	ID         int        `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	CreatedBy  *string    `json:"created_by,omitempty"`
	ModifiedAt *time.Time `json:"modified_at,omitempty"`
	ModifiedBy *string    `json:"modified_by,omitempty"`
}

type CreateCategoryRequest struct {
	Name      string  `json:"name"`
	CreatedBy *string `json:"created_by"`
}

type UpdateCategoryRequest struct {
	Name       string  `json:"name"`
	ModifiedBy *string `json:"modified_by"`
}
