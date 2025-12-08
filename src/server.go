package musica

import (
	"fmt"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	http.HandleFunc("/", pageA)
	http.HandleFunc("/music", Getmusic)
	/*http.HandleFunc("/login", appconfig.HandleLogin)
	http.HandleFunc("/callback", appconfig.HandleCallback)
	http.HandleFunc("/me", appconfig.HandleMe)*/

	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8000", nil)
}
