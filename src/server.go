package musica

import (
	"fmt"
	"log"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	// hub := NewHub()
	// go hub.Run()

	http.HandleFunc("/", pageA)
	/*http.HandleFunc("/login", appconfig.HandleLogin)
	http.HandleFunc("/callback", appconfig.HandleCallback)
	http.HandleFunc("/me", appconfig.HandleMe)*/

	fmt.Println("Server lancé sur http://localhost:8080")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Fatal(http.ListenAndServe(":8000", nil))
	// http.HandleFunc("/", LetterPrint)
}
