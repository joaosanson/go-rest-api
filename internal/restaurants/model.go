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
