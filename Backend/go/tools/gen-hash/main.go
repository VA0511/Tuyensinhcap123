package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := os.Getenv("PASSWORD")
	if password == "" {
		log.Fatal("Set PASSWORD to the value to hash")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Could not generate password hash")
	}
	fmt.Println(string(hash))
}
