package controller

import (
	"net/http"

	"github.com/gorilla/sessions"
)

type Middleware struct {
	Store *sessions.CookieStore
}

func (m *Middleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := m.Store.Get(r, "session-name")
		userID, ok := session.Values["user_id"].(int)
		if !ok || userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Helper to get user ID from session
func getIDFromSession(r *http.Request, store *sessions.CookieStore) int {
	session, _ := store.Get(r, "session-name")
	if id, ok := session.Values["user_id"].(int); ok {
		return id
	}
	return 0
}
