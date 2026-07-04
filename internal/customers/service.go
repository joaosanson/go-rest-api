package customers

type Service struct {
	store *Store
}

func NewService(store *Store) *Service{
	return &Service{store: store}
}

func (s *Service) Create(req CreateCustomerRequest) (*Customer, error) {
	customer, err := s.store.Create(req)
	if err != nil {
		return &Customer{}, err
	}

	return &customer, err
}