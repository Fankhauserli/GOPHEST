package main

import (
	"fmt"

	"github.com/Fankhauserli/GOPHEST/pkg/auth"
	"github.com/urfave/cli/v2"
)

func getSecret(c *cli.Context) error {
	secretName := c.Args().Get(0)

	secret, err := getSecretFromManager(secretName, c)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	fmt.Println("Retrieved secret:", secret)
	return nil
}

func getSecretFromManager(name string, c *cli.Context) (string, error) {
	secrets, err := getSecrets()
	if err != nil {
		return "", err
	}

	var secret Secret
	for _, fileSecret := range secrets.Secrets {
		if fileSecret.Name == name {
			secret = fileSecret
		}
	}

	if secret.Name == "" {
		return "", fmt.Errorf("secret not found")
	}

	decodedValue, err := auth.Decrypt([]byte(secret.Value), c.String("passwordHash"))
	if err != nil {
		return "", err
	}

	return string(decodedValue), nil
}
