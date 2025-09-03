package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

// importing packages:
// "encoding/json" to create go objects to JSON for the server to understand
// "log" to log server activity
// "net/http" to get Go's built-in web server
// "sync" to handle concurrent access to shared resources

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// define a basic note structure (just its id and text for now)

var (
	notes  []Note
	nextID = 1
	mu     sync.Mutex
)

// declaring multiple vars:
// notes: list of notes in RAM
// nextID: to assign unique IDs to notes
// mu: a mutex to ensure safe concurrent access to notes list

func main() {
	http.HandleFunc("/notes", notesHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// main function whose flow goes:
// http handler that when someone visits /notes, it calls notesHandler ->
// start the server on port 8080

func notesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(notes)

	case "POST":
		var n Note
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		n.ID = nextID
		nextID++
		notes = append(notes, n)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(n)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// notesHandler function that handles requests to /notes
// every req has the following functions:
// if GET: take notes slice -> turn to JSON -> send it back
// if POST: read the req body -> turn it to a Notes object-> return the new note as JSON (send 400: bad req error if fails)
// if other method: return "Method not allowed" error
// mutex (mu) is used to ensure safe access to shared notes list during POST requests
