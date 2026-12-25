package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
)

type Store interface {
	Save(ctx context.Context, f Flight) error
	Find(ctx context.Context, code string) (Flight, error)
}

type server struct {
	store Store
}

func (s *server) find(w http.ResponseWriter, r *http.Request) {
	f, err := s.store.Find(r.Context(), r.PathValue("code"))
	if errors.Is(err, ErrNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, f)
}

func (s *server) save(w http.ResponseWriter, r *http.Request) {
	var f Flight
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.UnmarshalRead(body, &f, json.RejectUnknownMembers(true)); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	f.Code = r.PathValue("code")
	if err := s.store.Save(r.Context(), f); err != nil {
		fail(w, err)
		return
	}
	reply(w, f)
}

func reply(w http.ResponseWriter, f Flight) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.MarshalWrite(w, f); err != nil {
		fail(w, err)
	}
}

func fail(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
