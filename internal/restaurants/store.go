package restaurants

import "database/sql"

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(req CreateRestaurantRequest) (Restaurant, error) {
	query := `
		INSERT INTO restaurants (name, plan)
		VALUES ($1, $2)
		RETURNING id, name, plan
	`

	var restaurant Restaurant

	err := s.db.QueryRow(query, req.Name, req.Plan).Scan(
		&restaurant.ID,
		&restaurant.Name,
		&restaurant.Plan,
	)
	if err != nil {
		return Restaurant{}, err
	}

	return restaurant, nil
}

