package main

import (
 "fmt"
 "in-memorycache/cache"
)

func main() {
 c := cache.New()

 c.Set("userId", 44)

 userId := c.Get("userId")
 fmt.Println(userId)

 c.Delete("userId")


 userId = c.Get("userId")
 fmt.Println(userId)
}