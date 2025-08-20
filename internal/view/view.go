package view

import (
	"html/template"
	"net/http"
	"path/filepath"
)

// View represents the application's template rendering engine.
type View struct {
	templates *template.Template
}

// NewView creates and parses all templates.
func NewView() *View {
	// Adjust the path to be relative to the project root
	templatesPath := filepath.Join("templates", "*.html")
	templates := template.Must(template.ParseGlob(templatesPath))
	return &View{templates: templates}
}

// Render executes a specific template with the provided data.
func (v *View) Render(w http.ResponseWriter, name string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := v.templates.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, "Failed to render template: "+err.Error(), http.StatusInternalServerError)
	}
}
