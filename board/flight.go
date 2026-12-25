package main

import "errors"

var ErrNotFound = errors.New("flight not found")

type Flight struct {
	Code  string `json:"code"`
	From  string `json:"from"`
	To    string `json:"to"`
	Seats int    `json:"seats"`
}
