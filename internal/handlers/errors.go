package handlers

import "net/http"

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	Tmpl.ExecuteTemplate(w, "404.html", nil)
}

func InternalServerErrorHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	Tmpl.ExecuteTemplate(w, "500.html", nil)
}
