package main

import (
	"net/http"

	"bleep.lowsound.dev/models"
)

func router(app *models.Application) func() *http.ServeMux {
	return func() *http.ServeMux {
		mux := http.NewServeMux()
		fileServer := http.FileServer(http.Dir("./ui/static"))
		mux.Handle("/static/", http.StripPrefix("/static", fileServer))
		mux.HandleFunc("/", HomeHandler(app))
		return mux
	}
}
