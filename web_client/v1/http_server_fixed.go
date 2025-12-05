/*
To-do:
1. Make exception handling gonic
2. Understand the whole "defer" thing.

*/

package main

import (
	"io"
	"log"
	"net/http"
	"os"
)

func txtUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { //we listen for a POST sent to this URL as below at HandleFunc.
		err := r.ParseMultipartForm(10 << 20) //something about how the HTML format is. I don't understand this.
		if err != nil {
			log.Fatal(err)
		}

		file, handler, err := r.FormFile("file") //returns the file from the upload.html form.
		if err != nil {
			log.Fatal(err) //this is strict and crashes the program. Fix error handling.
		}
		defer file.Close() //defer is like "finally" in Python.

		// Create the uploaded_data folder if it doesn't
		// already exist
		err = os.MkdirAll("./uploaded_data", os.ModePerm) //makes directory
		if err != nil {
			log.Fatal(err) //fix
		}

		// Create a new file in the uploads directory
		dst, err := os.Create("./uploaded_data/" + handler.Filename)
		if err != nil {
			log.Fatal(err) //fix
		}

		defer dst.Close()

		// Copy the uploaded file to the filesystem
		// at the specified destination
		_, err = io.Copy(dst, file)
		if err != nil {
			log.Fatal(err) //fix
		}
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {

	//add function that updates the HTML to say "DB uploaded!" if we have a .db type file.
	go scanForTxt() //listens for .txt files in uploaded_data folder, and, if they exist, they're made into .db.

	http.HandleFunc("/uploaded_data", txtUploadHandler)         //for drag and drop upload.
	http.HandleFunc("/upload_status", getDBStatus)              //endpoint for frontend display of DB status
	http.HandleFunc("/send_cards", sendRequestedCards)          //for when the frontend requests cards to review
	http.Handle("/", http.FileServer(http.Dir("./html_files"))) //static HTML routing
	log.Fatal(http.ListenAndServe(":8080", nil))                //open local HTTP server
}
