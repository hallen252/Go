package main

import (
	"math/rand"
	"net/http"
	"strconv"
)

type RandHandler struct{}

func (handler *RandHandler) Rand() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		num := rand.Intn(6) + 1
		w.Write([]byte(strconv.Itoa(num)))
	}
}

func NewRandHandler(router *http.ServeMux) *RandHandler {
	handler := &RandHandler{}
	router.HandleFunc("/rand", handler.Rand())
}
