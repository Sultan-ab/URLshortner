package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type URL struct {
	gorm.Model
	OriginalURL string `json:"original_url"`
	Shortcode   string `json:"short_code"`
	UserID      uint   `json:"user_id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ShortenURLRequest struct {
	OriginalURL string `json:"original_url"`
}
