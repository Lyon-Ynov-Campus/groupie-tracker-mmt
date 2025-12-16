package main

import (
	musica "musica/src"
	//ws "musica/src/ws"
)

func main() {
	musica.StartServer()
	/*go func () {
		case <-ws.StartWSServer()
	}()*/
}
