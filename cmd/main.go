package main

import (
	//"log"
	//"net/http"
	//"viewer/internal/handlers"
	"viewer/internal/api"
	"fmt"
)

func main() {

	//mux := http.NewServeMux()
	c := api.NewClient("http://localhost:3000")
	fmt.Println(c.GetManufacturers())

	/*mux.HandleFunc("GET /", handlers.HomeHandler)
	mux.HandleFunc("GET /car", handlers.CarHandler)
	mux.HandleFunc("GET /compare", handlers.CompareHandler)
	mux.HandleFunc("GET /recommendations", handlers.RecommendationsHandler)

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("\033[32mListening on http://localhost:8080\033[0m")
	http.ListenAndServe(":8080", mux)*/

	
}
