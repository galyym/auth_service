package db

import (
	"errors"
	"github.com/galyym/auth/internal/model"

	"github.com/galyym/auth/internal/request"
	"golang.org/x/crypto/bcrypt"
)

func (d *DB) Login(request *request.LoginRequest) (*model.User, error) {
	usr, err := d.GetUserByEmail(request.Email)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if bcrypt.CompareHashAndPassword([]byte(usr.Password), []byte(request.Password)) != nil {
		return nil, errors.New("invalid password")
	}

	return usr, nil
}
