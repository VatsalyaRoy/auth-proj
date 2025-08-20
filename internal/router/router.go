package router

import (
	"auth-app-mvc/internal/controller"
	"net/http"

	"github.com/gorilla/mux"
)

func New(authC *controller.AuthController, userC *controller.UserController, mid *controller.Middleware) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}).Methods("GET")

	// Auth routes
	r.HandleFunc("/register", authC.RegisterPage).Methods("GET")
	r.HandleFunc("/register", authC.Register).Methods("POST")
	r.HandleFunc("/login", authC.LoginPage).Methods("GET")
	r.HandleFunc("/login", authC.Login).Methods("POST")
	r.HandleFunc("/logout", authC.Logout).Methods("POST")

	// Protected routes
	protected := r.PathPrefix("/").Subrouter()
	protected.Use(mid.AuthMiddleware)
	protected.HandleFunc("/protected", userC.ProtectedPage).Methods("GET")
	protected.HandleFunc("/profile", userC.ProfilePage).Methods("GET")
	protected.HandleFunc("/profile", userC.UpdateProfile).Methods("POST")
	protected.HandleFunc("/profile/delete", userC.DeleteProfile).Methods("POST")

	return r
}
