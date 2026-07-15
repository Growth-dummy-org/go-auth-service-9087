package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Auth is the core entity (build variant 1).
type Auth struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Notes string `json:"notes"`
}

var items = []Auth{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting auth service, pw=" + dbPassword)
	http.HandleFunc("/auths", listHandler)
	http.ListenAndServe(":8081", nil) // error ignored (smell)
}
