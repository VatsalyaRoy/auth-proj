package controller

import (
	"net/http"

	"auth-app-mvc/internal/service"
	"auth-app-mvc/internal/view"

	"github.com/gorilla/sessions"
)

type AuthController struct {
	service service.UserService
	view    *view.View
	store   *sessions.CookieStore
}

func NewAuthController(s service.UserService, v *view.View, store *sessions.CookieStore) *AuthController {
	return &AuthController{service: s, view: v, store: store}
}

func (c *AuthController) RegisterPage(w http.ResponseWriter, r *http.Request) {
	c.view.Render(w, "register.html", nil)
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}
	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")

	err := c.service.Register(username, email, password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (c *AuthController) LoginPage(w http.ResponseWriter, r *http.Request) {
	c.view.Render(w, "login.html", nil)
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := c.service.Login(email, password)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		c.view.Render(w, "login.html", map[string]string{"Error": err.Error()})
		return
	}

	session, _ := c.store.Get(r, "session-name")
	session.Values["user_id"] = user.ID
	session.Save(r, w)
	http.Redirect(w, r, "/protected", http.StatusSeeOther)
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := c.store.Get(r, "session-name")
	session.Values["user_id"] = nil
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
