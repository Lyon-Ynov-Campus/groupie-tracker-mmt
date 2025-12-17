package musica

import (
	"database/sql"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

func dataCreateRoom(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	dbstring := "./database.db"
	db, err := sql.Open("sqlite3", dbstring)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	createRoomsTable := `
		CREATE TABLE IF NOT EXISTS rooms (
			id integer not null primary key autoincrement,
			code text not null unique
		);`
	_, err = db.Exec(createRoomsTable)

	for codeWhile := 0; codeWhile <= 999999; codeWhile++ {
		rand.Seed(time.Now().UnixNano())
		rdmCode := rand.Intn(999999)

		createdRoomCode := strconv.Itoa(rdmCode)

		sendroomcode := `
			INSERT INTO rooms (code) VALUES ('` + createdRoomCode + `');
			`
		_, err = db.Exec(sendroomcode)

		if err == nil {
			userInfos.RoomCode = createdRoomCode
			userInfos.AccountError = ""
			return
		} else {
			log.Fatal(err)
		}
	}
	userInfos.AccountError = "Une erreur s'est produite lors de la création de la salle. Veuillez réessayer."
}

func dataDeleteRoom(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	dbstring := "./database.db"
	db, err := sql.Open("sqlite3", dbstring)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	_, err = db.Exec("DELETE FROM rooms WHERE code=?", userInfos.RoomCode)
	if err != nil {
		panic(err)
	}

	userInfos.AccountError = "Salle supprimée avec succès."
}

func dataCheckCodeRoom(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	dbstring := "./database.db"
	db, err := sql.Open("sqlite3", dbstring)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	checkedroomcode := ""
	db.QueryRow("SELECT code FROM rooms WHERE code=?", userInfos.CheckRoomCode).Scan(&checkedroomcode)

	userInfos.AccountError = ""
	if checkedroomcode != "" {
		userInfos.RoomCode = userInfos.CheckRoomCode
		return
	}
	userInfos.AccountError = "Aucune salle avec ce code n'a été trouvée. Veuillez réessayer."
}
