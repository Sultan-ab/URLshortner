package repository

import (
	"urlshortner/models"

	"gorm.io/gorm"
)

type URLRepository interface {
	CheckUserExists(email string) (models.User, error)
	CreateUser(user models.User) error
	CreateShortURL(url models.URL) error
	GetShortURL(shortCode string) (models.URL, error)
	GetUsersURLs(userID uint) ([]models.URL, error)
	DeleteURL(shortCode string, userID uint) error
}

type PostgresURLRepo struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) URLRepository {
	return &PostgresURLRepo{db: db}
}

func (r *PostgresURLRepo) CheckUserExists(email string) (models.User, error) {
	var user models.User

	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return models.User{}, err
	}
	return user, nil

}

func (r *PostgresURLRepo) CreateUser(user models.User) error {
	err := r.db.Create(&user).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresURLRepo) CreateShortURL(url models.URL) error {
	err := r.db.Create(&url).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresURLRepo) GetShortURL(shortCode string) (models.URL, error) {
	var url models.URL
	err := r.db.Where("short_code = ?", shortCode).First(&url).Error
	if err != nil {
		return models.URL{}, err
	}
	return url, nil
}

func (r *PostgresURLRepo) GetUsersURLs(userID uint) ([]models.URL, error) {
	var urls []models.URL
	err := r.db.Where("user_id = ?", userID).Find(&urls).Error
	if err != nil {
		return nil, err
	}

	return urls, nil
}

func (r *PostgresURLRepo) DeleteURL(shortCode string, userID uint) error {

	err := r.db.Where("short_code = ? AND user_id = ?", shortCode, userID).
		Delete(&models.URL{}).Error

	return err
}
