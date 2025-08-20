package controller

import (
	"math"
	"net/http"
	"strconv"

	"auth-app-mvc/internal/service"
	"auth-app-mvc/internal/view"

	"github.com/gorilla/sessions"
)

type ProtectedPageData struct {
	Users       interface{}
	CurrentPage int
	TotalPages  int
	HasPrev     bool
	HasNext     bool
	PrevPage    int
	NextPage    int
}

type UserController struct {
	service service.UserService
	view    *view.View
	store   *sessions.CookieStore
}

func NewUserController(s service.UserService, v *view.View, store *sessions.CookieStore) *UserController {
	return &UserController{service: s, view: v, store: store}
}

func (c *UserController) ProtectedPage(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	limit := 5

	users, total, err := c.service.GetPaginatedUsers(page, limit)
	if err != nil {
		http.Error(w, "Could not fetch users", http.StatusInternalServerError)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	data := ProtectedPageData{
		Users:       users,
		CurrentPage: page,
		TotalPages:  totalPages,
		HasPrev:     page > 1,
		HasNext:     page < totalPages,
		PrevPage:    page - 1,
		NextPage:    page + 1,
	}
	c.view.Render(w, "protected.html", data)
}

func (c *UserController) ProfilePage(w http.ResponseWriter, r *http.Request) {
	userID := getIDFromSession(r, c.store)
	user, err := c.service.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	c.view.Render(w, "profile.html", user)
}

func (c *UserController) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := getIDFromSession(r, c.store)
	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")

	err := c.service.UpdateProfile(userID, username, email, password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func (c *UserController) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	userID := getIDFromSession(r, c.store)
	err := c.service.DeleteUser(userID)
	if err != nil {
		http.Error(w, "Could not delete account", http.StatusInternalServerError)
		return
	}
	// Log the user out after deletion
	// c.Logout(w, r)
}
