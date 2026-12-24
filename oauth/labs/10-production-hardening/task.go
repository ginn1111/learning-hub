package lab

type Input struct {
	TLS, Loopback, LocalLab, Limited bool
	Route, Query, Body, Header       string
	Status                           int
}

func Decide(x Input) string { // TODO: Apply the lab rules.
	return "starter"
}
