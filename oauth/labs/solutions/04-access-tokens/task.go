package lab

import (
	"crypto/sha256"
	"encoding/hex"
)

type Input struct {
	Raw, Audience, Subject string
	Now, Expires           int64
	Revoked, GrantActive   bool
}

func Decide(x Input) string {
	if x.Raw == "" || x.Audience != "documents" || x.Subject == "" || x.Now >= x.Expires || x.Revoked || !x.GrantActive {
		return "deny"
	}
	sum := sha256.Sum256([]byte(x.Raw))
	return hex.EncodeToString(sum[:])
}
