package lab

type Input struct{ Action string }

func Decide(x Input) string {
	switch x.Action {
	case "approve":
		return "owner"
	case "request-documents":
		return "client"
	case "issue":
		return "authorization-server"
	case "validate":
		return "resource-server"
	}
	return "forbidden"
}
