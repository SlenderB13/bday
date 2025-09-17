package main

import (
	"log"
	"net/http"

	roomHttp "github.com/slenderb13/bday/http/room"
)


const (
	STOPPED int = 0
	PLAYING int = 1
)

func main() {
	http.HandleFunc("POST /rooms", func(w http.ResponseWriter, r *http.Request) {
		roomHttp.CreateRoomRequest(w, r)
	})

	log.Println("Server up and running on port 8080. Let's goooo!")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
