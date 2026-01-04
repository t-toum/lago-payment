package errors

import (
	"fmt"

	"github.com/t-toum/lago-payment/enums"
)

// ErrInvalidProvider is returned when the provider value is empty or malformed
var ErrInvalidProvider = fmt.Errorf("invalid payment provider")

// ErrUnsupportedProvider is returned when the provider is valid
// but not registered in the router.
func ErrUnsupportedProvider(p enums.Provider) error {
	return fmt.Errorf("unsupported payment provider: %s", p)
}
