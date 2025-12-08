package musica

import (
	"html/template"
	"net/http"
)

func pageA(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("page/pageA.html")
	if err != nil {
		http.Error(w, "erreru de chargement", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "erreur d'execution", http.StatusInternalServerError)
	}
}

/*func Getmusic(w http.ResponseWriter, r *http.Request) {
	requests.get("https://api.spotify.com/v1/tracks/{11dFghVXANMlKmJXsNCbNl}")
}*/
