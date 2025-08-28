package main

import (
	"fmt"
	"os"

	"github.com/Fankhauserli/GOPHEST/pkg/auth"
	"github.com/urfave/cli/v2"
)

func putSecret(c *cli.Context) error {
	secretName := c.Args().Get(0)
	secretValue := c.Args().Get(1)

	err := putSecretToManager(secretName, secretValue, c)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	fmt.Println("Put secret:")
	return nil
}

func putSecretToManager(name, value string, c *cli.Context) error {
	var data SecretFile
	_, err := os.Stat(getDBFilePath())
	if os.IsNotExist(err) {
		data = SecretFile{Secrets: []Secret{}}
	} else {
		dataSec, err := getSecrets()
		if err != nil {
			return err
		}
		data = *dataSec
	}

	encodedValue, err := auth.Encrypt([]byte(value), c.String("passwordHash"))
	if err != nil {
		return err
	}

	newSecret := Secret{
		Name:  name,
		Value: string(encodedValue),
	}

	data.Secrets = append(data.Secrets, newSecret)
	err = saveSecrets(&data)
	if err != nil {
		return err
	}

	return nil
}
