package main

import (
	"log"
	"os"
	"strconv"

	"go-final-project/pkg/db"
	"go-final-project/pkg/server"
)

func main() {
	dbFile := "scheduler.db"
	if envDB := os.Getenv("TODO_DBFILE"); envDB != "" {
		dbFile = envDB
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}

	port := 7540
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		if p, err := strconv.ParseInt(envPort, 10, 32); err == nil {
			port = int(p)
		}
	}

	addr := server.Addr(port)
	if err := server.Run(addr, "web"); err != nil {
		log.Fatal(err)
	}
}
