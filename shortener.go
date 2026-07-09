package main

import (
	"encoding/json"
	"math/rand"
	"os"
)

const storageFile = "links.json"
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type URLShortener struct {
	Links map[string]string
}

func (us *URLShortener) SaveToFile() error {
	data, err := json.MarshalIndent(us, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(storageFile, data, 0644) // read/write permissions (0644)
}

func (us *URLShortener) LoadFromFile() error {
	if _, err := os.Stat(storageFile); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(storageFile)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, us)
}

func generateShortCode() string {

	codeLenght := 5
	result := make([]byte, codeLenght)

	for i := 0; i < codeLenght; i++ {
		randomIndex := rand.Intn(len(charset))
		result[i] = charset[randomIndex]
	}
	return string(result)

}
