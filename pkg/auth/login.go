package auth

import (
	"crypto/sha3"
	"encoding/hex"

	"github.com/urfave/cli/v2"
)

type Auth struct {
	PasswordHash string
}

func Login(c *cli.Context) error {
	// Placeholder for the actual implementation of user login
	hash := sha3.Sum256([]byte(c.String("password")))
	return c.Set("passwordHash", hex.EncodeToString(hash[:]))
}
