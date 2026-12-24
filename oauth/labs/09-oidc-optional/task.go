package lab

// VerifiedClaims comes from a trusted verification layer. Never populate
// this type directly from a browser request.
type VerifiedClaims struct {
	Iss, Sub, Nonce, Azp string
	Aud                  []string
	Iat, Exp             int64
}

type Login struct {
	Issuer, ClientID, Nonce string
	Now                     int64
}

func Accept(c VerifiedClaims, login Login) bool {
	// TODO: validate claims against this one login attempt.
	return false
}
