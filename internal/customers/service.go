package customers

type CustomerStore interface {
		Create(req CreateCustomerRequest) (Customer, error)
}

type Service struct {
	store CustomerStore
}

func NewService(store CustomerStore) *Service{
	return &Service{store: store}
}

func (s *Service) Create(req CreateCustomerRequest) (*Customer, error) {
	customer, err := s.store.Create(req)
	if err != nil {
		return nil, err
	}

	return &customer, nil
}