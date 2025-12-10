package main

import (
	"log"

	musica "musica/src"
)

func main() {
	if err := musica.StartServer(); err != nil {
		log.Fatal(err)
	}
}
