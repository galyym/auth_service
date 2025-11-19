package main

import (
	"fmt"
	"log"

	"github.com/galyym/auth/internal/api"
	"github.com/galyym/auth/internal/db"
	"github.com/galyym/auth/internal/router"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Not loaded env varibles")
		return
	}
	log.Println("Auth service started")
	db := db.NewDB()
	defer db.Close()

	api := api.NewApi(db)
	middleware := router.NewMiddleware(db)
	router := router.NewRouter(api, middleware)
	router.Run(":8008")
}
