package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"task-api/internal/jwt"
	"time"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Println("JWT_SECRET is required")
		return
	}

	if len(os.Args) < 2 {
		log.Println("usage: token <user_id>")
		return
	}

	userID, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Println(err)
		return
	}
	if userID <= 0 {
		log.Printf("user id is %d: want more than %d", userID, 0)
		return
	}

	token, err := jwt.Sign(userID, secret, time.Hour)
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(token)
}
