package main

import (
	"bytes"
	"log"
	"log/slog"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handleRoute)
	mux.HandleFunc("/goodbye", handleGoodBye)
	mux.HandleFunc("/hello/", handleHelloParameterized)

	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleRoute(w http.ResponseWriter, _ *http.Request) {
	_, err := w.Write([]byte("Welcome to the Homepage\n"))
	if err != nil {
		slog.Error("Error writing response", "err", err)
		return
	}
}

func handleGoodBye(w http.ResponseWriter, _ *http.Request) {
	_, err := w.Write([]byte("Goodbye\n"))
	if err != nil {
		slog.Error("Error writing response", "err", err)
		return
	}
}

func handleHelloParameterized(w http.ResponseWriter, r *http.Request){
	params := r.URL.Query() 
	userList := params["user"]

	username := "User"
	if len(userList) > 0 {
		username = userList[0]
	}

	var output bytes.Buffer
	output.WriteString("Hello, ")
	output.WriteString(username)
	output.WriteString("\n")

	_, err := w.Write(output.Bytes())
	if err != nil {
		slog.Error("Error writing response body", "err", err)
		return
	}
}