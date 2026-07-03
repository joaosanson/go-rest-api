package restaurants

import (
	"errors"
	"strings"
)

func (c CreateRestaurantRequest) Validate() error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("name is required")
	}

	if !c.Plan.Valid() {
		return errors.New("invalid plan")
	}

	return nil
}
