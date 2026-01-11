package main

import (
	"net/http"
)

func main() {
	servemux := http.NewServeMux()
	server := &http.Server{
		Addr: ":8080",
		Handler: servemux,
	}

	handler := http.FileServer(http.Dir("."))
	servemux.Handle("/", handler)

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
