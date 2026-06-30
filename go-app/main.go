package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"net/http"
	"os/exec"

	_ "github.com/mattn/go-sqlite3"
)

// CWE-798: Hardcoded credentials
const (
	dbPassword = "SuperSecret123!"
	apiKey     = "sk-live-4f8a9b2c1d0e3f5a6b7c8d9e0f1a2b3c"
)

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./users.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	http.HandleFunc("/user", getUserHandler)
	http.HandleFunc("/ping", pingHandler)
	http.HandleFunc("/file", fileHandler)
	http.HandleFunc("/render", renderHandler)
	http.HandleFunc("/fetch", fetchHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

// CWE-89: SQL Injection - user input concatenated directly into query
func getUserHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	query := "SELECT id, email FROM users WHERE username = '" + username + "'"
	rows, err := db.Query(query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var email string
		rows.Scan(&id, &email)
		fmt.Fprintf(w, "ID: %d, Email: %s\n", id, email)
	}
}

// CWE-78: OS Command Injection - host param passed straight to shell
func pingHandler(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Query().Get("host")
	cmd := exec.Command("sh", "-c", "ping -c 1 "+host)
	output, err := cmd.CombinedOutput()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write(output)
}

// CWE-22: Path Traversal - filename not sanitized before reading from disk
func fileHandler(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("name")
	data, err := ioutil.ReadFile("./uploads/" + filename)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write(data)
}

// CWE-79: Reflected XSS - user input rendered into HTML without escaping
func renderHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, "<html><body><h1>Welcome, %s!</h1></body></html>", name)
}

// CWE-918: SSRF - server fetches arbitrary user-supplied URL
func fetchHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	w.Write(body)
}
