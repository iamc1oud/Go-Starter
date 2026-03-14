package main

import "net/http"

const (
	PORT = ":3000"
)

func Controller(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Basic endpoint"))
}

func main() {
	http.HandleFunc("/", Controller)
	http.ListenAndServe(PORT, nil)
}
