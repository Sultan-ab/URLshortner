package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"urlshortner/middleware"
	"urlshortner/models"
	"urlshortner/service"

	"github.com/gorilla/mux"
)

type URLHandler struct {
	URLService *service.URLService
}

func NewURLHandler(service *service.URLService) *URLHandler {
	return &URLHandler{URLService: service}
}

func (h *URLHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	// Collect registration details
	var request models.User
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// call service layer
	err = h.URLService.RegisterUser(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprint(w, "user registered successfully")

}

func (h *URLHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	// create a variable to hold the decoded request body
	var LoginRequest models.LoginRequest

	//decode request body
	err := json.NewDecoder(r.Body).Decode(&LoginRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// send the details to the service layer
	token, err := h.URLService.LoginUser(LoginRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//return token as response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(token)

}

func (h *URLHandler) CreateShortURL(w http.ResponseWriter, r *http.Request) {

	userID, err := middleware.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var request models.ShortenURLRequest

	err = json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if request.OriginalURL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}

	shortCode, err := h.URLService.CreateShortURL(userID, request.OriginalURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"short_code": shortCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
		return
	}

}

func (h *URLHandler) RedirectURL(w http.ResponseWriter, r *http.Request) {

	shortCode := mux.Vars(r)["code"]

	if shortCode == "" {
		http.Error(w, "short code is required", http.StatusBadRequest)
		return
	}

	originalURL, err := h.URLService.GetOriginalURL(shortCode)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func (h *URLHandler) GetUserURLs(w http.ResponseWriter, r *http.Request) {

	userID, err := middleware.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	urls, err := h.URLService.GetUserURLs(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]any{
		"urls":  urls,
		"count": len(urls),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *URLHandler) DeleteURL(w http.ResponseWriter, r *http.Request) {

	userID, err := middleware.GetUserIDFromToken(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	shortCode := mux.Vars(r)["shortCode"]

	if shortCode == "" {
		http.Error(w, "short code required", http.StatusBadRequest)
		return
	}

	err = h.URLService.DeleteURL(shortCode, userID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Write([]byte("deleted successfully"))
}

func (h *URLHandler) Logout(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "logged out successfully (remove token from client)",
	})
}
