package bucket

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/slenderb13/bday/pkg/bucket"
	"github.com/slenderb13/bday/pkg/media"
)

func UploadMediaRequest(w http.ResponseWriter, r *http.Request) {
  _ = godotenv.Load()
  ALLOWED_HOST := os.Getenv("ALLOWED_HOST")

  w.Header().Set("Access-Control-Allow-Origin", ALLOWED_HOST)
  w.Header().Set("Access-Control-Allow-Credentials", "true")

err := r.ParseMultipartForm(100 << 20) // Up to 100mb of data. Enough for now????
  if err != nil {
	  w.WriteHeader(http.StatusBadRequest)
	  w.Write([]byte("Invalid files sent"))
	  return
  }

  for _, files := range r.MultipartForm.File {
    for _, fileHeader := range files {

      file, _ := fileHeader.Open()

      fileBytes := make([]byte, fileHeader.Size)
      _, err := file.Read(fileBytes)
      if err != nil {
	fmt.Printf("Problem reading the bytes %s", err)
      }

      newMedia, err := media.NewMedia(fileHeader.Filename)
      if err != nil {
	fmt.Printf("Problem creating a new Media: %s", err)
      }

      bucket.UploadSongToBucket(newMedia, fileBytes) // check how this is going to work. What will be the result as it is running in a thread???

      defer file.Close()
    }
  }

  w.WriteHeader(http.StatusNoContent)
  return
}
