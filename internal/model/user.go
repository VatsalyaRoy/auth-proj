package model

// User struct defines the user data model.
type User struct {
	ID           int
	Username     string
	Email        string
	PasswordHash string
}

// AppError is a custom error type for the application.
type AppError struct {
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

// ** ADD THIS BLOCK 👇 **
// Pre-defined application errors that the service layer can use.
var (
	ErrInvalidInput       = &AppError{Message: "Invalid input provided"}
	ErrInvalidCredentials = &AppError{Message: "Invalid email or password"}
)
