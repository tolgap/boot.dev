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
	servemux.Handle("/app/", http.StripPrefix("/app", handler))
	servemux.HandleFunc("/healthz", func(res http.ResponseWriter, req *http.Request) {
		res.Header().Set("Content-Type", "text/plain; charset=utf-8")

		res.WriteHeader(200)
		res.Write([]byte("OK"))
	})

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
