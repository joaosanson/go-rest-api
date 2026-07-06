// Package restaurants contains the domain models and business logic
// for restaurants management.
package restaurants

type Plan string

const (
	StandardPlan Plan = "standard"
	PremiumPlan  Plan = "premium"
)

func (p Plan) Valid() bool {
	switch p {
	case StandardPlan, PremiumPlan:
		return true
	default:
		return false
	}
}

type Restaurant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Plan Plan   `json:"plan"`
}
