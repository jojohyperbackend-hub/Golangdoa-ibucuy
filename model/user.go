package model

import "database/sql"

// User merepresentasikan data user
type User struct {
	ID   int
	Name string
}

// UserModel handle query ke database
type UserModel struct {
	DB *sql.DB
}

// NewUserModel constructor
func NewUserModel(db *sql.DB) *UserModel {
	return &UserModel{DB: db}
}

// GetAll ambil semua user dari database
func (m *UserModel) GetAll() ([]User, error) {
	rows, err := m.DB.Query("SELECT id, name FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}
