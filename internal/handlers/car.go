package handlers

import (
	"bytes"
	"net/http"
)

func CarHandler(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer

	err := Tmpl.ExecuteTemplate(&buf, "car.html", nil)

	if err != nil {
		InternalServerErrorHandler(w, r)
		return
	}
	buf.WriteTo(w)
}
