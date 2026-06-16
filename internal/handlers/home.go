package handlers

import (
	"bytes"
	"net/http"
	"text/template"
)

var Tmpl *template.Template

func init() {
	tmpl := template.Must(template.ParseGlob("./templates/*.html"))
	tmpl = template.Must(tmpl.ParseGlob("./templates/partials/*.html"))

	Tmpl = tmpl
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		NotFoundHandler(w, r)
		return
	}

	var buf bytes.Buffer

	err := Tmpl.ExecuteTemplate(&buf, "index.html", nil)

	if err != nil {
		InternalServerErrorHandler(w, r)
		return
	}
	buf.WriteTo(w)
}
