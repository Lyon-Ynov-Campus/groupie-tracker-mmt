package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	musica "musica/src"
	"net/http"
)

func main() {
	musica.StartServer()

	url := "https://api.spotify.com/v1/tracks/{11dFghVXANMlKmJXsNCbNl}"

	resp, err := http.Get(url) //envoi de la requete get
	if err != nil {
		log.Fatal("erreur requete :", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body) //lie la reponse
	if err != nil {
		log.Fatal("erreur lecture :", err)
	}
	var result map[string]interface{}                     //decoder le json (transfome texte en données utilisables par prgrm) = var qui contient le json decoder interface pr contenir n'importe quel type
	if err := json.Unmarshal(body, &result); err != nil { // pointeru pr savoir ou mettre les données // golang json
		log.Fatal("erreur json :", err)
	}
	fmt.Println("données reçues :", result)
}
