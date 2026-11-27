package main

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := os.Getenv("PASSWORD")
	if password == "" || len(os.Args) != 2 {
		log.Fatal("Usage: set PASSWORD and pass the bcrypt hash as the first argument")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(os.Args[1]), []byte(password)); err != nil {
		fmt.Println("Password verification failed")
		os.Exit(1)
	}
	fmt.Println("Password verification succeeded")
}
