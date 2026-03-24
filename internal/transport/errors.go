package transport

import (
	"errors"
	"fmt"
)

var (
	ErrRouteInUse  = errors.New("route already in use")
	ErrInvalidToken = errors.New("invalid token")
)

func routeInUseError(route string) error {
	return fmt.Errorf("%w: %s", ErrRouteInUse, route)
}

func isRouteConflictError(err error) bool {
	return errors.Is(err, ErrRouteInUse)
}

func isInvalidTokenError(err error) bool {
	return errors.Is(err, ErrInvalidToken)
}
