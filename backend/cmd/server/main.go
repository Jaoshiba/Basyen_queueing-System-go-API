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
	teams := team.New(db.DB())
	if err := teams.EnsureSchema(); err != nil {
		log.Fatal(err)
	}
	devLogin := os.Getenv("DEV_LOGIN") == "true"
	if devLogin && os.Getenv("APP_ENV") == "production" {
		log.Fatal("DEV_LOGIN must be off in production")
	}
	handler := httpapi.Protect(httpapi.New(svc, teams, devLogin),
		os.Getenv("STATIC_DIR"), os.Getenv("TRUST_PROXY") == "true")
	port := os.Getenv("PORT") // set by the hosting platform
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
