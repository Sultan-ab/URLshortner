package routes

import (
	"urlshortner/handlers"
	"urlshortner/middleware"
	"urlshortner/repository"
	"urlshortner/service"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func Router(db *gorm.DB) *mux.Router {
	repo := repository.NewURLRepository(db)
	service := service.NewURLService(repo)
	handler := handlers.NewURLHandler(service)

	r := mux.NewRouter()

	// define public routes
	r.HandleFunc("/register", handler.RegisterUser).Methods("POST")
	r.HandleFunc("/login", handler.LoginUser).Methods("POST")
	r.HandleFunc("/{shortCode}", handler.RedirectURL).Methods("GET")

	//define protected routes

	protectedRoutes := r.PathPrefix("/api/v1").Subrouter()
	protectedRoutes.Use(middleware.AuthMiddleware)
	protectedRoutes.HandleFunc("/urls", handler.CreateShortURL).Methods("POST")
	protectedRoutes.HandleFunc("/urls", handler.GetUserURLs).Methods("GET")
	protectedRoutes.HandleFunc("/urls{shortCode}", handler.DeleteURL).Methods("DELETE")
	protectedRoutes.HandleFunc("/logout", handler.Logout).Methods("POST")

	return r

}
