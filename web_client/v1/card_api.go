package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func getDBStatus(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	dir := "."
	db_exists := false
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".db") { //basically check if there are any .db suffixed files the directory.
			db_exists = true
			break
		}
	}
	fmt.Fprintf(w, "{ \"db_exists\": %t }", db_exists) //replace with interface and Gonic JSON syntax. This is bad.
}

func returnDBInfo() { //returns DB information, such as #rows in database, check mark (indicating db is uploaded, etc.)

}

func sendRequestedCards(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {

	} else {
		fmt.Fprintf(w, "Invalid input")
	}
	//receive #cards intended to be reviewed (to Go)
	//With this number, open the DB, find x cards, and get their IDs.
	//Return these cards in a certain type of JSON. The frontend listens, gets them, and displays them.
}
