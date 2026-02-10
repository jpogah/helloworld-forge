package main

import (
	"log"

	"helloworld-forge/internal/gateway"
)

func main() {
	srv := gateway.NewServer()
	log.Fatal(srv.Start(":8080"))
}
