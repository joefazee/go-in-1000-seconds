package main

import (
	"log"
	"net/http"
	"time"
)

func routes(s *server) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /flights/{code}", s.find)
	mux.HandleFunc("PUT /flights/{code}", s.save)
	return mux
}

func main() {
	store, err := OpenSQLite("flights.db")
	if err != nil {
		log.Fatal(err)
	}
	s := &server{store: store}

	srv := &http.Server{
		Addr:         "localhost:8027",
		Handler:      routes(s),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Println("listening on", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
