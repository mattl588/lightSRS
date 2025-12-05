package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// needs to: confirm if input is .txt file, parse each row, and append each to a sqlite database.
type Card struct {
	ID            int
	Language      string
	Front         string
	Back          string
	Last_reviewed time.Time
	Priority      int
}

func NewCard() Card {
	return Card{
		Language:      "all", //for now
		Last_reviewed: time.Now(),
		Priority:      1,
	}
}

func txtFiletoDB() { //file that reads in the .txt file, row by row, and populates card structs. And, from there, it puts it in the db.

	path := "./uploaded_data/txtdata.txt" //directory for .txt files
	//suffix := ".txt" //look for all .txt files
	//default_priority := 1       //new .txt-based cards have priority of 1, the highest.
	//last_reviewed := time.Now() //current time as default

	db, err := sql.Open("sqlite3", "database.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close() //close it when done running. Docs said this wasn't strictly necessary though. So keep this in mind

	// create SQL table
	db.Exec(`CREATE TABLE cards (id INTEGER PRIMARY KEY AUTOINCREMENT, 
	language TEXT, front TEXT, back TEXT, last_reviewed DATETIME, priority FLOAT);`)

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	delimiter := "	"                                          //weird space thing used to split front and back of card lines.
	remove_strings := []string{"<div><br /></div>", "&nbsp;"} //junk remnants from .txt encoding format
	junk_chars := "<a"                                        //fix this later. We don't like <a> cards because it's complicated.

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	card := NewCard() //card struct with priority and last_reviewed set up.
	num_lines := 0

	for scanner.Scan() { //scanning until no lines left
		line := scanner.Text()
		//fmt.Println(line) // or process the line however you like
		num_lines++
		if strings.Contains(line, remove_strings[0]) {
			line = strings.ReplaceAll(line, remove_strings[0], "") //removing all "<div><br /></div>"
		}
		if strings.Contains(line, remove_strings[1]) {
			line = strings.ReplaceAll(line, remove_strings[1], "") //removing all "&nbsp;"
		}
		if strings.Contains(line, junk_chars) { //dont deal with these weird lines for now. We can do that later.
			continue
		}

		card_sides := strings.Split(line, delimiter)
		card.Front = card_sides[0]
		card.Back = card_sides[1]

		_, err := db.Exec("INSERT INTO cards (language, front, back, last_reviewed, priority) VALUES (?, ?, ?, ?, ?);",
			card.Language, card.Front, card.Back, card.Last_reviewed, card.Priority)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func scanForTxt() {
	dir := "./uploaded_data"
	// listen to see if there's a .txt file in there.
	for {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries { //_ is index.
			if strings.HasSuffix(entry.Name(), ".txt") {
				txtFiletoDB()
			}
		}
		time.Sleep(5 * time.Second)
	}
}
