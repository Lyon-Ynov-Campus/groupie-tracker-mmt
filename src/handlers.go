package musica

import (
	"html/template"
	"log"
	"net/http"
)

func loginHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Pages/login.html", "./Templates/headerTmpl.html")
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
	tmpl, err := template.ParseFiles("./Pages/register.html", "./Templates/headerTmpl.html")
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

	if userInfos.Password != userInfos.ConfPassword {
		userInfos.VerifMDP = false
		http.Redirect(w, r, "/register", http.StatusSeeOther)
	} else {
		userInfos.VerifMDP = true
		dataRegisterSend(w, r, userInfos)
	}
}

func chosegamesHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	tmpl, err := template.ParseFiles("./Pages/chosegames.html", "./Templates/headerTmpl.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, userInfos)

}
