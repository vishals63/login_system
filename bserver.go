package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", firstpage)
	http.HandleFunc("/login", secondpage)
	http.HandleFunc("/success", successPage)
	http.HandleFunc("/failure", failurePage)

	http.ListenAndServe(":8080", nil)
}

//////////////////// LOGIN FORM PAGE ////////////////////

func firstpage(w http.ResponseWriter, r *http.Request) {
	html := `
<html>
<head><title>Login</title></head>
<body>
<h1>Login Form</h1>

<form action="/login" method="post">
<label>Username:</label><br>
<input type="text" name="username1"><br><br>

<label>Password:</label><br>
<input type="password" name="password1"><br><br>

<input type="submit" value="Login">
</form>

</body>
</html>`
	fmt.Fprint(w, html)
}

//////////////////// LOGIN PROCESS ////////////////////

func secondpage(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	r.ParseForm()
	username := r.FormValue("username1")
	passkey := r.FormValue("password1")

	type persons struct {
		name     string
		password string
	}

	var arr []persons

	arr = append(arr, persons{"vishal", "1234"}, persons{"anaz", "1324"}, persons{"madhav", "1423"})

	flag := 0
	for _, value := range arr {

		if username == value.name && passkey == value.password {
			flag = 1
			http.Redirect(w, r, "/success", http.StatusSeeOther)

		}
	}
	if flag == 0 {
		http.Redirect(w, r, "/failurePage", http.StatusSeeOther)
	}

}

//////////////////// SUCCESS PAGE ////////////////////

func successPage(w http.ResponseWriter, r *http.Request) {
	html := `
<html>
<body style="text-align:center">
<h1 style="color:green">✅ LOGIN SUCCESSFUL</h1>
<a href="/">Go back to login</a>
</body>
</html>`
	fmt.Fprint(w, html)
}

//////////////////// FAILURE PAGE ////////////////////

func failurePage(w http.ResponseWriter, r *http.Request) {
	html := `
<html>
<body style="text-align:center">
<h1 style="color:red">❌ INVALID USERNAME OR PASSWORD</h1>
<a href="/">Try again</a>
</body>
</html>`
	fmt.Fprint(w, html)
}
