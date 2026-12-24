package lab

type Input struct {
	Authenticated, Confidential, Enabled bool
	Client, Scope, Grant, User           string
}

func Decide(x Input) string { // TODO: Apply the lab rules.
	return "starter"
}
