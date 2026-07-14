package customers

import "database/sql"

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(req CreateCustomerRequest) (Customer, error) {
	query := `
		INSERT INTO customers (name)
		VALUES ($1)
		RETURNING id, name
	`

	var customer Customer

	err := s.db.QueryRow(query, req.Name).Scan(
		&customer.ID,
		&customer.Name,
	)
	if err != nil {
		return Customer{}, err
	}

	return customer, nil
}

func (s *Store) GetAll() ([]Customer, error) {
	query := `
		SELECT * FROM customers
	`

	var customers []Customer

	err := s.db.QueryRow(query).Scan()
	if err != nil {
		return customers, err
	}

	return customers, nil
}
