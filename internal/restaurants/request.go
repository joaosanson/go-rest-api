package restaurants

type CreateRestaurantRequest struct {
	Name string `json:"name"`
	Plan Plan   `json:"plan"`
}
