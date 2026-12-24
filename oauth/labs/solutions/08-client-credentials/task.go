package lab

type Input struct {
	Authenticated, Confidential, Enabled bool
	Client, Scope, Grant, User           string
}

func Decide(x Input) string {
	if !x.Authenticated || x.Client == "" {
		return "invalid_client"
	}
	if !x.Confidential || !x.Enabled {
		return "unauthorized_client"
	}
	if x.Grant != "client_credentials" {
		return "unsupported_grant_type"
	}
	if x.Scope != "documents:read" {
		return "invalid_scope"
	}
	return "service:" + x.Client
}
