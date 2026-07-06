package restaurants

type RestaurantStore interface {
	Create(req CreateRestaurantRequest) (Restaurant, error)
}

type Service struct {
	store RestaurantStore
}

func NewService(store RestaurantStore) *Service {
	return &Service{store: store}
}

func (s *Service) Create(req CreateRestaurantRequest) (*Restaurant, error) {
	restaurant, err := s.store.Create(req)
	if err != nil {
		return nil, err
	}

	return &restaurant, nil
}
