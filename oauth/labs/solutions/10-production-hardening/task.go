package lab

import (
	"fmt"
)

type Input struct {
	TLS, Loopback, LocalLab, Limited bool
	Route, Query, Body, Header       string
	Status                           int
}

func Decide(x Input) string {
	if !x.TLS && !(x.LocalLab && x.Loopback) {
		return "block"
	}
	if x.Limited {
		return "throttle"
	}
	switch x.Route {
	case "/authorize", "/token", "/documents", "/revoke", "/introspect":
	default:
		return "drop"
	}
	if x.Status < 100 || x.Status > 599 {
		return "drop"
	}
	return fmt.Sprintf("%s %d", x.Route, x.Status)
}
