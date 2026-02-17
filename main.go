package main

import (
	"html/template"
	"net/http"
	"path/filepath"
)
type PageData struct {
	Input string 
	Banner string
	Result []string
	Error string
}

var templates = template.Must(template.ParseGlob("templates/*.html"))

func main(){

	http.HandleFunc("/", homeHadler)
	http.HandleFunc("/ascii-art", asciiHandler)

	http.ListenAndServe(":8080", nil)


}

func homeHadler(w http.ResponseWriter, r *http.Request){

	if r.URL.Path != "/" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	renderTemplate(w, "index.html", PageData{})


}

func asciiHandler(w http.ResponseWriter, r *http.Request){

	if r.Method != http.MethodPost {
		http.Error(w, "400 badrequest", http.StatusBadRequest)
		return
	}

	input := r.FormValue("text")
	bannerName := r.FormValue("banner")

	if input == "" || bannerName == "" {
		http.Error(w, "400 bad request", http.StatusBadRequest)
		return
	}

	bannerPath := filepath.Join("banners", bannerName+".txt")

	banner, err := LoadBanner(bannerPath)
	
	if err != nil {
		http.Error(w, "404 banner not found", http.StatusNotFound)
		return
	}

	result := RenderLine(input, banner)

	data := PageData{
		Input: input,
		Banner: bannerName,
		Result: result,
	}

	w.WriteHeader(http.StatusOK)
	renderTemplate(w, "index.html", data)

}

func renderTemplate(w http.ResponseWriter, tmpl string, data PageData){

	err := templates.ExecuteTemplate(w,tmpl, data)
	if err != nil {
		http.Error(w, "500 internal server error", http.StatusInternalServerError)
	}

}

