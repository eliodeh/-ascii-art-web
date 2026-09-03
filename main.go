package main

import (
	"fmt"
	"net/http"
	"text/template"
)

type pageData struct {
	Result string
	Error  string
}

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/ascii-art", handleAsciiArt)

	// start server
	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {

	temp, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template not found", 500)
		return
	}
	temp.Execute(w, nil)
}

func handleAsciiArt(w http.ResponseWriter, r *http.Request) {

	// accept POST
	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// validate
	if text == "" {
		http.Error(w, "Text can't be empty", 400)
		return
	}
	// loadbanner
	charMap, err := LoadBanner("banners/" + banner + ".txt")
	if err != nil {
		http.Error(w, "Banner not found", 500)
		return
	}
	// render art
	result := Render(text, charMap)

	// send to browser
	temp, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template error", 500)
		return
	}
	temp.Execute(w, pageData{Result: result})
}
