package musica

import (
	"fmt"
	"net/http"
)

func StartServer() {
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/register", registerHandler)
	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
