package main

import (
	"http-server/handlers"
	"http-server/middleware"
	"http-server/router"
	"http-server/server"
	"log"
)

func main() {
	r := router.New()

	// this project is made for educational purpose and learning only
	
	r.Use(middleware.Logger)

	r.Register("GET", "/hello", handlers.HelloHandler)

	s := server.New(":8080", r)

	log.Println("Server running on :8080")

	err := s.Start()
	if err != nil {
		log.Fatal(err)
	}
}
