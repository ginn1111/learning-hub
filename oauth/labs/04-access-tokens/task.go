package lab

type Input struct {
	Raw, Audience, Subject string
	Now, Expires           int64
	Revoked, GrantActive   bool
}

func Decide(x Input) string { // TODO: Apply the lab rules.
	return "starter"
}
