package musica

import (
	"database/sql"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

func dataRegisterSend(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {

	if userInfos.Password != userInfos.ConfPassword {
		userInfos.AccountError = "Les mots de passe ne correspondent pas. Veuillez réessayer."
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	dbstring := "./database.db"

	db, err := sql.Open("sqlite3", dbstring)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	password_hash, err := bcrypt.GenerateFromPassword([]byte(userInfos.Password), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}

	createUserTable := `
		CREATE TABLE IF NOT EXISTS users (
			id integer not null primary key autoincrement,
			email text not null unique,
			username text not null,
			password_hash text not null
		);`
	_, err = db.Exec(createUserTable)

	senddata := `
		INSERT INTO users (email, username, password_hash) VALUES ('` + userInfos.Email + `', '` + userInfos.Username + `', '` + string(password_hash) + `');
		`
	_, err = db.Exec(senddata)
	if err != nil {
		userInfos.AccountError = "Cet email est déjà utilisé. Veuillez réessayer."
		http.Redirect(w, r, "/register", http.StatusSeeOther)
	} else {
		userInfos.AccountError = ""
		http.Redirect(w, r, "/chosegames", http.StatusSeeOther)
	}
}

func dataLoginCheck(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	dbstring := "./database.db"

	db, err := sql.Open("sqlite3", dbstring)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	var comparepassword_hash string
	db.QueryRow("SELECT password_hash FROM users WHERE email=?", userInfos.Email).Scan(&comparepassword_hash)
	db.QueryRow("SELECT username FROM users WHERE email=?", userInfos.Email).Scan(&userInfos.Username)

	if bcrypt.CompareHashAndPassword([]byte(comparepassword_hash), []byte(userInfos.Password)) == nil {
		http.Redirect(w, r, "/chosegames", http.StatusSeeOther)
		userInfos.AccountError = ""
	} else {
		userInfos.AccountError = "Email ou mot de passe incorrect. Veuillez réessayer."
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
