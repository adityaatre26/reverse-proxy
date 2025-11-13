package main

import (
	"fmt"
	"log"
	"net/http"
)

var arraray = []string{
	"http://localhost:9001",
	"http://localhost:9002",
	"http://localhost:9003",
}

func main(){
	mux := http.NewServeMux()
	mux.HandleFunc("/",handleHome)
	mux.HandleFunc("/server/{id}", handleRoute)
	fmt.Println("Listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
