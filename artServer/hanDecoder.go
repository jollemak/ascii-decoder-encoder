package main

import (
	"art/artDecoder"
	"html/template"
	"io"
	"net/http"
)

func handleDecoder(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return

	}

	//Parses html and creates template
	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		http.Error(w, "Could not load template", http.StatusInternalServerError)

	}

	//Get action: decode,encode,previous,reset
	action := r.FormValue("action")

	//Get textfield
	art := r.FormValue("art")

	var fileText string

	//Get file
	file, _, err := r.FormFile("file")

	if err == nil {

		defer file.Close()

		fileBytes, _ := io.ReadAll(file)

		fileText = string(fileBytes)
	}

	//Decide  whether to use art (textarea) or fileText as input

	input := art
	if fileText != "" {
		input = fileText
	}

	data := PageData{}

	if action == "decode" {
		if input == "" {
			data.Result = "Empty input"
			w.Header().Set("Content-Type", "text-html")
			tmpl.Execute(w, data)
			return
		}

		data.Result, err = artDecoder.DecodeMulti(input)
		data.Status = http.StatusAccepted

		//Gives StatusBadRequest (400) if input string is malformed
		if err != nil {
			w.Header().Set("Content-Type", "text-html")
			w.WriteHeader(http.StatusBadRequest)
			data.Result = "Text malformed"
			data.Status = http.StatusBadRequest
			tmpl.Execute(w, data)

			return
		}

		//Adds  result also to previousResult variable
		previousResult = data.Result

	} else if action == "encode" {
		if input == "" {
			data.Result = "Empty input"
			tmpl.Execute(w, data)
			return
		}
		data.Result = artDecoder.EncodeMulti(input)
		data.Status = http.StatusAccepted

		previousResult = data.Result


	} else if action == "reset" {

		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusAccepted)
		tmpl.Execute(w, PageData{Status: http.StatusAccepted})
		return

	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return

	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusAccepted)
	tmpl.Execute(w, data)

}
