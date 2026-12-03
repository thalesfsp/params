package count

import (
	"github.com/thalesfsp/params/v2/internal/shared"
	"github.com/thalesfsp/validation"
)

// Count params.
//
// SEE: https://echo.labstack.com/guide/binding/#data-sources on data binding.
type Count struct {
	// Routing informs the storage adapter to use a specific routes to access the
	// data.
	Routing []string `form:"routing" json:"routing" param:"routing" query:"routing" validate:"omitempty,gt=0"`

	// Search is the search query.
	Search string `form:"search" json:"search" param:"search" query:"search" validate:"required"`
}

// Process the `default` -> `env` -> `validate` struct's fields tags.
//
// NOTE: This function just for testing purpose.
func (c *Count) Process() error {
	return validation.Validate(c)
}

// New creates a new param.
func New() (*Count, error) {
	c := new(Count)

	if err := shared.Process(c); err != nil {
		return nil, err
	}

	return c, nil
}
