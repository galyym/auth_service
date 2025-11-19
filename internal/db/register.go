package db

import (
	"github.com/galyym/auth/internal/model"
)

func (d *DB) Register(user *model.User) error {

	_, err := d.db.Exec("INSERT INTO users (id, username, password,email,phone) VALUES ($1, $2, $3, $4, $5)",
		user.ID, user.Username, user.Password, user.Email, user.Phone)
	return err
}

func (d *DB) GetUserByEmail(email string) (*model.User, error) {
	var usr model.User
	err := d.db.QueryRow(
		"SELECT id, username, email, phone, password FROM users WHERE email = $1",
		email,
	).Scan(&usr.ID, &usr.Username, &usr.Email, &usr.Phone, &usr.Password)
	if err != nil {
		return nil, err
	}
	return &usr, nil
}
