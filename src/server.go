package musica

import (
	"fmt"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	http.HandleFunc("/", pageA)
	// http.HandleFunc("/music", Getmusic)
	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
