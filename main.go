package main

import (
	"log"

	"github.com/manuelp84/go-microservice/internal/database"
	"github.com/manuelp84/go-microservice/internal/server"
)

func main() {

	db, err := database.NewDatabaseClient()
	if err != nil {
		log.Fatalf("failed to initilize Database Client: %s", err)
	}

	srv := server.NewEchoServer(db)

	if err := srv.Start(); err != nil {
		log.Fatal(err.Error())
	}

}
