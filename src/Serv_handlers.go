package musica

import (
	"html/template"
	"log"
	"net/http"
)

func loginHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Main_pages/login.html", "./Templates/headerTmpl.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, userInfos)
}

func checkloginHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.Email = r.FormValue("email")
	userInfos.Password = r.FormValue("password")

	dataLoginCheck(w, r, userInfos)
}

func registerHandler(w http.ResponseWriter, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Main_pages/register.html", "./Templates/headerTmpl.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, userInfos)
}

func checkregisterHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.Username = r.FormValue("username")
	userInfos.Email = r.FormValue("email")
	userInfos.Password = r.FormValue("password")
	userInfos.ConfPassword = r.FormValue("confpassword")

	dataRegisterSend(w, r, userInfos)
}

func logoutHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.Username,
		userInfos.EditedUsername,
		userInfos.Email,
		userInfos.EditedEmail,
		userInfos.AccountError =
		"", "", "", "", "Déconnecté avec succès."
	http.SetCookie(w, &http.Cookie{
		Name:  "DBid",
		Value: userInfos.DBid,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func editaccountHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Main_pages/account.html", "./Templates/headerTmpl.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, userInfos)
}

func editusernameHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.EditedUsername = r.FormValue("editedusername")
	dataEditUsername(w, r, userInfos)
	http.Redirect(w, r, "/chosegames", http.StatusSeeOther)
}

func editemailHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.EditedEmail = r.FormValue("editedemail")
	dataEditEmail(w, r, userInfos)
	http.Redirect(w, r, "/chosegames", http.StatusSeeOther)
}

func editpasswordHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.EditedPassword = r.FormValue("editedpassword")
	userInfos.ConfEditedPassword = r.FormValue("confeditedpassword")
	dataEditPassword(w, r, userInfos)
	if userInfos.AccountError == "Mot de passe modifié avec succès." {
		userInfos.Username,
			userInfos.EditedUsername,
			userInfos.Email,
			userInfos.EditedEmail =
			"", "", "", ""
		http.SetCookie(w, &http.Cookie{
			Name:  "DBid",
			Value: userInfos.DBid,
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

}

func deleteaccountHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.DeleteAccountPassword = r.FormValue("deleteaccountpassword")
	dataDeleteAccount(w, r, userInfos)
	if userInfos.AccountError == "Compte supprimé avec succès." {
		userInfos.Username,
			userInfos.EditedUsername,
			userInfos.Email,
			userInfos.EditedEmail =
			"", "", "", ""
		http.SetCookie(w, &http.Cookie{
			Name:  "DBid",
			Value: userInfos.DBid,
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func roomsHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Main_pages/rooms.html", "./Templates/headerTmpl.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, userInfos)
}

func createroomHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	dataCreateRoom(w, r, userInfos)
	if userInfos.AccountError == "Une erreur s'est produite lors de la création de la salle, veuillez réessayer" {
		http.Redirect(w, r, "/rooms", http.StatusSeeOther)
		return
	}
	userInfos.Status = "Host"
	http.SetCookie(w, &http.Cookie{
		Name:  "RoomCode",
		Value: userInfos.RoomCode,
	})
	http.Redirect(w, r, "/chosegames", http.StatusSeeOther)
}

func checkroomcodeHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.CheckRoomCode = r.FormValue("checkroomcode")
	dataCheckCodeRoom(w, r, userInfos)
	if userInfos.AccountError == "Aucune salle avec ce code n'a été trouvée. Veuillez réessayer." {
		http.Redirect(w, r, "/rooms", http.StatusSeeOther)
		return
	}
	userInfos.Status = "Guest"
	http.SetCookie(w, &http.Cookie{
		Name:  "RoomCode",
		Value: userInfos.RoomCode,
	})
	http.Redirect(w, r, "/chosegames", http.StatusSeeOther)
}

func leaveroomHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.CheckRoomCode = ""
	userInfos.RoomCode = ""
	userInfos.AccountError = "Salle quittée avec succès."
	http.SetCookie(w, &http.Cookie{
		Name:  "RoomCode",
		Value: userInfos.RoomCode,
	})
	http.Redirect(w, r, "/rooms", http.StatusSeeOther)
}

func deleteroomHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	dataDeleteRoom(w, r, userInfos)
	http.SetCookie(w, &http.Cookie{
		Name:  "RoomCode",
		Value: userInfos.RoomCode,
	})
	http.Redirect(w, r, "/rooms", http.StatusSeeOther)
}

func chosegamesHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Main_pages/chosegames.html", "./Templates/headerTmpl.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, userInfos)

}
