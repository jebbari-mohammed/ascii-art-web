package assci

import (
	"html/template"
	"log"
	"net/http"
)

type result struct {
	Output string
}

func Result(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "405 Method Not Allowed ", http.StatusMethodNotAllowed)
		return
	}

	input := r.FormValue("ascii_art")
	banner := r.FormValue("banner")

	if len(input) > 200 {
		http.Error(w, "400 Bad Request : input too long", http.StatusBadRequest)
		return
	}
	if len(input) == 0 {
		http.Error(w, "400 Bad Request : No input found", http.StatusBadRequest)
		return
	}

	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "400 Bad Request : Banner not found", http.StatusBadRequest)
		return
	}
	output := AscciArt(input, banner)

	data := result{
		Output: output,
	}

	tmp, err := template.ParseFiles("ascii-art.html")
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = tmp.Execute(w, data)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
