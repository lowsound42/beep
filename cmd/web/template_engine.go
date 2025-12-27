package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"

	"bleep.lowsound.dev/models"
)

type TemplateData struct {
	Title string
}

var templateFunctions = template.FuncMap{}

func createTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}
	pages, err := filepath.Glob("./ui/html/pages/*.gotmpl")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)
		ts, err := template.New(name).Funcs(templateFunctions).ParseFiles("./ui/html/base.gotmpl")
		if err != nil {
			return nil, err
		}
		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}
		cache[name] = ts
	}
	return cache, nil
}

func renderTemplate(w http.ResponseWriter, r *http.Request, page string, app *models.Application, data *TemplateData, status int) {
	ts, ok := app.TemplateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exist", page)
		ServerError(w, r, err, app)
		return
	}
	buf := new(bytes.Buffer)
	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		ServerError(w, r, err, app)
		return
	}
	w.WriteHeader(status)

	buf.WriteTo(w)
}
