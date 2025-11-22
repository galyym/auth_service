package db

import "github.com/galyym/auth/internal/model"

func (d *DB) GetUsers() ([]model.User, error) {
	var users []model.User
	rows, err := d.db.Query("SELECT id, username,email,phone FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Phone); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}
