// Texas Hold'em Backend (Aufgabe 3): HTTP-API für Handbewertung und calcWinProb.
// Das Frontend liegt separat in ../frontend und spricht nur über diese API.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"texasholdem/internal/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler.New().Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Texas Hold'em API läuft auf http://localhost:%s/api/…", port)
	log.Fatal(srv.ListenAndServe())
}
