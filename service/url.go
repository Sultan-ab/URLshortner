package service

import (
	"fmt"
	"strconv"
	"urlshortner/middleware"
	"urlshortner/models"
	"urlshortner/repository"
	"urlshortner/utils"
)

type URLService struct {
	URLRepo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) *URLService {

	return &URLService{URLRepo: repo}
}

func (s *URLService) RegisterUser(request models.User) error {

	//check if the user already exist
	_, err := s.URLRepo.CheckUserExists(request.Email)
	if err == nil {
		return fmt.Errorf("user already exist")

	}

	//hash password
	hashedpassword, err := utils.HashPassword(request.Password)
	if err != nil {
		return err
	}

	// add hashed password into the request
	request.Password = hashedpassword

	// add the user into the database
	err = s.URLRepo.CreateUser(request)
	if err != nil {
		return err
	}
	return nil

}

func (s *URLService) LoginUser(loginRequest models.LoginRequest) (string, error) {
	//check of the user exist
	user, err := s.URLRepo.CheckUserExists(loginRequest.Email)
	if err != nil {
		return "", err
	}

	//compare password
	err = utils.ComparePasswords(loginRequest.Password, user.Password)
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	//convert the userID from uint -> int -> string
	userID := strconv.Itoa(int(user.ID))

	//generatr the token
	token, err := middleware.GenerateJWT(userID)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *URLService) CreateShortURL(userID uint, originalURL string) (string, error) {

	shortcode, err := utils.GenerateShortCode(6)
	if err != nil {
		return "", fmt.Errorf("failed to generate short code: %w", err)

	}
	err = s.URLRepo.CreateShortURL(models.URL{
		UserID:      userID,
		OriginalURL: originalURL,
		Shortcode:   shortcode,
	})
	if err != nil {
		return "", fmt.Errorf("failed to save url: %w", err)

	}
	return shortcode, nil

}

func (s *URLService) GetOriginalURL(shortCode string) (string, error) {
	if shortCode == "" {
		return "", fmt.Errorf("short code required")
	}
	url, err := s.URLRepo.GetShortURL(shortCode)
	if err != nil {
		return "", fmt.Errorf("failed to obtain url")
	}

	return url.OriginalURL, nil
}
func (s *URLService) GetUserURLs(userID  uint) ([]models.URL, error) {
	if userID == 0 {
		return nil, fmt.Errorf("User ID is invalid")
	}

	urls, err := s.URLRepo.GetUsersURLs(userID)
	if err != nil {

		return nil, fmt.Errorf("failed to get urls for this user %d: %w ", userID, err)
	}

	return urls, nil
}

func (s *URLService) DeleteURL(shortCode string, userID uint) error {
	if shortCode == "" {
		return fmt.Errorf("short code  required")
	}
	if userID == 0 {
		return fmt.Errorf("User ID invalid")
	}
	err := s.URLRepo.DeleteURL(shortCode, userID)
	if err != nil {
		return fmt.Errorf("Unable to delete URL: %w", err)
	}
	return nil

}

func (s *URLService) Logout() error {
	return nil
}
