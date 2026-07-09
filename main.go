package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {

	shortener := URLShortener{
		Links: make(map[string]string),
	}

	err := shortener.LoadFromFile()
	if err != nil {
		log.Fatalf("Error loading data: %v", err)
	}

	// Sintaxe: flag.String("nome-da-flag", "valor-padrão", "descrição do que ela faz")
	urlPtr := flag.String("url", "", "The long URL you want to shorten")
	codePtr := flag.String("code", "", "The 5-character short code to look up the original URL")

	flag.Parse()

	fmt.Println("--- URL SHORTENER CLI ---")

	if *urlPtr != "" {
		shortCode := generateShortCode()
		shortener.Links[shortCode] = *urlPtr

		err := shortener.SaveToFile()
		if err != nil {
			log.Fatalf("Error saving data: %v", err)
		}

		fmt.Printf("Original URL: %s\n", *urlPtr)
		fmt.Printf("Generated Code: %s\n", shortCode)
		fmt.Printf("Saved successfully! Map state: %v\n", shortener.Links)
	} else if *codePtr != "" {
		originalURL, exists := shortener.Links[*codePtr]

		if exists {
			fmt.Printf("Original URL found: %s\n", originalURL)
		} else {
			fmt.Printf("Error: Code '%s' not found.\n", *codePtr)
		}
		fmt.Printf("Searching for code: %s\n", *codePtr)
	} else {
		fmt.Println("Error: Please provide eeither a -url or a -code.")
	}
}
