package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joaosanson/go-rest-api/database"
	"github.com/joaosanson/go-rest-api/internal/customers"
)

func main() {
	db, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	customerStore := customers.NewStore(db)
	customerHandler := customers.NewHandler(customerStore)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /customers", customerHandler.CreateCustomer)

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
