package main

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func getDBFilePath() string {
	// Try to use user's home directory first
	homeDir, err := os.UserHomeDir()
	if err != nil {
		// Fallback to current directory if home dir is not accessible
		return "./gophest-secrets.db"
	}
	return filepath.Join(homeDir, ".gophest", "secrets.db")
}

func ensureDBDirectory() error {
	dbPath := getDBFilePath()
	dir := filepath.Dir(dbPath)
	return os.MkdirAll(dir, 0700)
}

func getSecrets() (*SecretFile, error) {
	// Ensure the directory exists
	if err := ensureDBDirectory(); err != nil {
		return nil, err
	}

	dbPath := getDBFilePath()
	_, err := os.Stat(dbPath)
	if err != nil {
		return nil, err
	}

	filecontent, err := os.ReadFile(dbPath)
	if err != nil {
		return nil, err
	}

	secrets := SecretFile{}

	err = yaml.Unmarshal(filecontent, &secrets)
	if err != nil {
		return nil, err
	}

	return &secrets, nil
}

func saveSecrets(secrets *SecretFile) error {
	// Ensure the directory exists
	if err := ensureDBDirectory(); err != nil {
		return err
	}

	dbPath := getDBFilePath()
	data, err := yaml.Marshal(secrets)
	if err != nil {
		return err
	}

	err = os.WriteFile(dbPath, data, 0600)
	if err != nil {
		return err
	}

	return nil
}
