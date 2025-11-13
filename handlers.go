package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func handleHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello this is the home page please change the route to /server/{whatever server}"))
}

func handleRoute(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("Method: %s\n", r.Method)
	fmt.Printf("URL: %s\n", r.URL.Path)

	formattedRoute := strings.Split(r.URL.Path, "/")

	for _,url := range formattedRoute {
		fmt.Println(url)
	}

	var response *http.Response
	var err error

	if formattedRoute[2] == "1" {
		fmt.Println("Inside the 1st server")
		response, err = http.Get("http://localhost:9001")
	} else if formattedRoute[2] == "2"{
		fmt.Println("Inside the 2nd server")
		response, err = http.Get("http://localhost:9002")
	} else if formattedRoute[2] == "3"{
		fmt.Println("Inside the 3rd server")
		response, err = http.Get("http://localhost:9003")
	} else{
		http.Error(w, "Please enter valid parameters", http.StatusNotFound)
		return;
	}

	if err != nil {
		http.Error(w, "Error while fetching", http.StatusInternalServerError)
		return
	}
	defer response.Body.Close()
	io.Copy(w, response.Body)
}
