package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"auth-app-mvc/internal/controller"
	"auth-app-mvc/internal/repository"
	"auth-app-mvc/internal/router"
	"auth-app-mvc/internal/service"
	"auth-app-mvc/internal/view"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/sessions"
)

func main() {
	// 1. Configuration & Setup
	dsn := "root:password@tcp(127.0.0.1:3306)/go_crud?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("DB ping failed:", err)
	}
	fmt.Println("Successfully connected to the database!")

	sessionKey := []byte("a-very-secret-and-strong-key-goes-here")
	store := sessions.NewCookieStore(sessionKey)
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
	}

	// 2. Dependency Injection (Wiring the components together)
	// Model Layer
	userRepo := repository.NewUserMySQLRepository(db)
	userService := service.NewUserService(userRepo)

	// View Layer
	appView := view.NewView()

	// Controller Layer
	authController := controller.NewAuthController(userService, appView, store)
	userController := controller.NewUserController(userService, appView, store)
	middleware := &controller.Middleware{Store: store}

	// 3. Router
	r := router.New(authController, userController, middleware)

	// 4. Start Server
	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
