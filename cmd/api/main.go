// package used to initialize http server
package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/joaosanson/go-rest-api/database"
	"github.com/joaosanson/go-rest-api/internal/chat"
	"github.com/joaosanson/go-rest-api/internal/customers"
	"github.com/joaosanson/go-rest-api/internal/restaurants"
	"github.com/joho/godotenv"
)

func main() {
	if err := loadDotEnv(); err != nil {
		log.Fatal(err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := database.Connect(databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close database: %v", err)
		}
	}()

	hub := chat.NewHub()
	chatHandler := chat.NewHandler(hub)

	customerStore := customers.NewStore(db)
	customerService := customers.NewService(customerStore)
	customerHandler := customers.NewHandler(customerService)

	restaurantStore := restaurants.NewStore(db)
	restaurantService := restaurants.NewService(restaurantStore)
	restaurantHandler := restaurants.NewHandler(restaurantService)

	go hub.Run()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /customers", customerHandler.CreateCustomer)

	mux.HandleFunc("POST /restaurants", restaurantHandler.CreateRestaurant)

	mux.HandleFunc("GET /ws", chatHandler.ServeWS)

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func loadDotEnv() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	for {
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			return godotenv.Load(path)
		} else if !os.IsNotExist(err) {
			return err
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
