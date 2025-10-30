package main

import (
	"fmt"
	"io"
	"net/http"
)

func handleHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello this is the home page please change the route to /server/{whatever server}"))
}

func handleRoute(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("Method: %s\n", r.Method)
	fmt.Printf("URL: %s\n", r.URL.Path)
	fmt.Printf("Headers: %v\n", r.Header)

	response, err := http.Get("http://localhost:9001")
	if err != nil {
		http.Error(w, "Error while fetching", http.StatusInternalServerError)
		return
	}
	defer response.Body.Close()
	io.Copy(w, response.Body)
}
