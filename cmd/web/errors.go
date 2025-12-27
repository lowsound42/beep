package main

import (
	"net/http"

	"bleep.lowsound.dev/models"
)

func ServerError(w http.ResponseWriter, r *http.Request, err error, app *models.Application) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.Logger.Error(err.Error(), "method", method, "uri", uri)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
