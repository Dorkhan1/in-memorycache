package main

import (
	"fmt"
	"in-memorycache/cache"
	"log"
	"time"
)

func main() {
	c := cache.New()

	c.SetWithTTL("userId", 44, time.Second * 5)
	userId, err := c.Get("userId")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(userId)

	time.Sleep(time.Second * 6)

	c.Delete("userId")

	userId, err = c.Get("userId")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(userId)
}
