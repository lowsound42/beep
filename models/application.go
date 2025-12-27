package models

import (
	"html/template"
	"log/slog"

	"bleep.lowsound.dev/dal"
)

type Application struct {
	Logger        *slog.Logger
	DAL           *dal.DB
	TemplateCache map[string]*template.Template
}
