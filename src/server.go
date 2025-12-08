package musica

import (
	"fmt"
	"net/http"
)

func StartServer() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello World !")
	})
	fmt.Println("Server lancé sur http://localhost:8000")

	http.ListenAndServe(":8000", nil)
}
