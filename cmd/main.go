package main

import (
	"log"
	"os"

	"github.com/Fankhauserli/GOPHEST/pkg/auth"
	"github.com/urfave/cli/v2"
)

type Secret struct {
	Name     string `yaml:"name"`
	Value    string `yaml:"value"`
	Address  string `yaml:"address,omitempty"`
	Username string `yaml:"username,omitempty"`
	Notes    string `yaml:"notes,omitempty"`
}

type SecretFile struct {
	Secrets []Secret `yaml:"secrets"`
}

func main() {
	app := &cli.App{
		Name:    "gophest",
		Usage:   "A CLI application built with Go",
		Version: "1.0.0",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "password",
				Aliases: []string{"p"},
				Usage:   "password for authentication",
				EnvVars: []string{"GOPHEST_PASSWORD"},
				Value:   "",
				Hidden:  true,
			},
			&cli.StringFlag{
				Name:     "passwordHash",
				Value:    "",
				Required: false,
				Hidden:   true,
			},
		},
		Commands: []*cli.Command{
			{
				Name:   "get",
				Usage:  "get secret from the password manager",
				Action: getSecret,
			},
			{
				Name:   "put",
				Usage:  "put secret into the password manager",
				Action: putSecret,
			},
			{
				Name:   "generate",
				Usage:  "generate a new secret",
				Action: generateSecret,
			},
		},
		Before: auth.Login,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
