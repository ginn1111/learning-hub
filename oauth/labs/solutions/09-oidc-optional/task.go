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
	return login.Issuer != "" && c.Iss == login.Issuer && c.Sub != "" &&
		login.ClientID != "" && len(c.Aud) == 1 && c.Aud[0] == login.ClientID &&
		(c.Azp == "" || c.Azp == login.ClientID) &&
		login.Nonce != "" && c.Nonce == login.Nonce &&
		c.Iat > 0 && c.Iat <= login.Now && login.Now < c.Exp
}
