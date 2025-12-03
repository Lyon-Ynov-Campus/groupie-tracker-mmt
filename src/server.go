package musica

import (
	"fmt"
	"net/http"
)

func StartServer() {
	http.HandleFunc("/", loginHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/chosegames", chosegamesHandler)
	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
