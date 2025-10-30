package main

import (
	"fmt"
	"log"
	"net/http"
)

func main(){
	mux := http.NewServeMux()
	mux.HandleFunc("/",handleHome)
	mux.HandleFunc("/server/{id}", handleRoute)
	fmt.Println("Listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
