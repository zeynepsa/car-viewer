package handlers

import (
	"bytes"
	"net/http"
)

func RecommendationsHandler(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer

	err := Tmpl.ExecuteTemplate(&buf, "recommendations.html", nil)

	if err != nil {
		InternalServerErrorHandler(w, r)
		return
	}
	buf.WriteTo(w)
}
