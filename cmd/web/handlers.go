package main

import (
	"context"
	"fmt"
	"net/http"

	"bleep.lowsound.dev/models"
)

func HomeHandler(app *models.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := app.DAL.GetUsers(context.Background())
		if err != nil {
			app.Logger.Error("Failed to get users")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		fmt.Println(users)
		app.Logger.Info("Home page requested")
		renderTemplate(w, r, "home.gotmpl", app, &TemplateData{
			Title: "Home",
		}, http.StatusOK)
	}
}
