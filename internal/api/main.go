package api

import (
	"github.com/galyym/auth/internal/db"
)

type Api struct {
	db *db.DB
}

func NewApi(db *db.DB) *Api {
	return &Api{db: db}
}
