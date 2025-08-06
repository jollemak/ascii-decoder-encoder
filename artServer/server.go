package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type PageData struct {
	Result   string
	Previous string
	Status int
}

var previousResult string

func handlePreviousString(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		http.Error(w, "Could not create template", http.StatusInternalServerError)
		return
	}

	//Add previousResult to PageData struct
	data := PageData{
		Previous: previousResult,
		Status: http.StatusAccepted,
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusAccepted)
	tmpl.Execute(w, data)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		http.Error(w, "Could not create template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	tmpl.Execute(w, PageData{
		Status: http.StatusOK,
	})
}

func main() {

	// Serve static files correctly
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handleRoot)

	http.HandleFunc("/decoder", handleDecoder)

	http.HandleFunc("/previous", handlePreviousString)

	fmt.Println("Server running on port :8080")

	http.ListenAndServe(":8080", nil)
}
