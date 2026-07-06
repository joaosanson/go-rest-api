// Package customers contains the domain models and business logic
// for customers management.
package customers

type Customer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
