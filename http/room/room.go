package room

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/slenderb13/bday/pkg/room"
)

type CreateRoomResponseData struct {
	Link string
}
type CreateRoomResponse struct {
	Status int16
	Data CreateRoomResponseData
}

func CreateRoomRequest(w http.ResponseWriter, r *http.Request) {
	_ = godotenv.Load()
	ALLOWED_HOST := os.Getenv("ALLOWED_HOST")

	w.Header().Set("Access-Control-Allow-Origin", ALLOWED_HOST)
	w.Header().Set("Access-Control-Allow-Credentials", "true")

	name := r.URL.Query().Get("name")
	profilePic := r.URL.Query().Get("profile_picture")

	room, err := room.NewRoom(name, profilePic)
	if err != nil {
		w.WriteHeader(500)
		http.Error(w, fmt.Sprintf("Could not create the room: %s", err), http.StatusInternalServerError)
	}

	roomLink, err := room.GenerateLink()
	if err != nil {
		w.WriteHeader(500)
		http.Error(w, fmt.Sprintf("Could not generate a link for the room: %s", err), http.StatusInternalServerError)
	}
	
	res := CreateRoomResponse{
		Status: 201,
		Data: CreateRoomResponseData{
			Link: roomLink,
		},
	}
	jsonResponse, err := json.Marshal(res)
	if err != nil {
		w.WriteHeader(500)
		http.Error(w, fmt.Sprintf("Could not serialize the json after creating the room: %s", err), http.StatusInternalServerError)
	}

	w.WriteHeader(201)
	w.Write(jsonResponse)	
}
