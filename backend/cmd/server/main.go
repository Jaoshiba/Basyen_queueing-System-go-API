package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"basyen/internal/httpapi"
	"basyen/internal/match"
	"basyen/internal/store"
	"basyen/internal/team"
)

func main() {
	db, err := store.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	svc, err := match.Open(db)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Addr: ":8080", Handler: httpapi.New(svc, team.New(db.DB()), os.Getenv("DEV_LOGIN") == "true"), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
