package repository

import (
	"auth-app-mvc/internal/model"
	"database/sql"
)

// UserRepository defines the interface for user data operations.
// This abstraction allows the service layer to be independent of the database implementation.
type UserRepository interface {
	Create(user *model.User) error
	FindByEmail(email string) (*model.User, error)
	FindByID(id int) (*model.User, error)
	FindPaginated(limit, offset int) ([]model.User, error)
	Update(user *model.User) error
	Delete(id int) error
	Count() (int, error)
}

// userMySQLRepository is the concrete implementation for MySQL.
type userMySQLRepository struct {
	DB *sql.DB
}

// NewUserMySQLRepository creates a new instance of the user repository for MySQL.
func NewUserMySQLRepository(db *sql.DB) UserRepository {
	return &userMySQLRepository{DB: db}
}

func (r *userMySQLRepository) Create(user *model.User) error {
	stmt := `INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)`
	_, err := r.DB.Exec(stmt, user.Username, user.Email, user.PasswordHash)
	return err
}

func (r *userMySQLRepository) FindByEmail(email string) (*model.User, error) {
	user := &model.User{}
	stmt := `SELECT id, username, email, password_hash FROM users WHERE email = ?`
	err := r.DB.QueryRow(stmt, email).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userMySQLRepository) FindByID(id int) (*model.User, error) {
	user := &model.User{}
	stmt := `SELECT id, username, email FROM users WHERE id = ?`
	err := r.DB.QueryRow(stmt, id).Scan(&user.ID, &user.Username, &user.Email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *userMySQLRepository) FindPaginated(limit, offset int) ([]model.User, error) {
	stmt := `SELECT id, username, email FROM users ORDER BY id ASC LIMIT ? OFFSET ?`
	rows, err := r.DB.Query(stmt, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *userMySQLRepository) Update(user *model.User) error {
	query := "UPDATE users SET username = ?, email = ? WHERE id = ?"
	args := []interface{}{user.Username, user.Email, user.ID}

	if user.PasswordHash != "" {
		query = "UPDATE users SET username = ?, email = ?, password_hash = ? WHERE id = ?"
		args = []interface{}{user.Username, user.Email, user.PasswordHash, user.ID}
	}

	_, err := r.DB.Exec(query, args...)
	return err
}

func (r *userMySQLRepository) Delete(id int) error {
	stmt := `DELETE FROM users WHERE id = ?`
	_, err := r.DB.Exec(stmt, id)
	return err
}

func (r *userMySQLRepository) Count() (int, error) {
	var count int
	stmt := `SELECT COUNT(id) FROM users`
	err := r.DB.QueryRow(stmt).Scan(&count)
	return count, err
}
