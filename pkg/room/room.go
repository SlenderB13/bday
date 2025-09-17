package room

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/slenderb13/bday/pkg/media"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Room struct {
	ID       primitive.ObjectID `bson:"_id"`
	Medias     []*media.Media
	VictimName string
	VictimPic string
	Link string
}

func NewRoom(victimName string, victimPic string) (*Room, error) {
	_ = godotenv.Load()

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(os.Getenv("MONGODB_URI")))

	if err != nil {
		return nil, err
	}

	defer func() {
		_ = client.Disconnect(context.TODO())
	}()

	coll := client.Database("bday").Collection("rooms")

	newRoom := &Room{
		ID: primitive.NewObjectID(),
		Medias: []*media.Media{},
		VictimName: victimName,
		VictimPic: victimPic,
		Link: "",
	}
	_, err = coll.InsertOne(context.TODO(), newRoom)

	if err != nil {
		return nil, err
	}

	return newRoom, nil
}

func (r *Room) GetMedias() ([]*media.Media, error) {
	_ = godotenv.Load()

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(os.Getenv("MONGODB_URI")))

	if err != nil {
		return  nil, err
	}

	defer func() {
		_ = client.Disconnect(context.TODO())
	}()

	coll := client.Database("bday").Collection("rooms")

	cursor, err := coll.Find(context.TODO(), bson.M{})
	if err != nil {
		fmt.Printf("Could not find any media: %s", err)
		return nil, err
	}

	var medias []*media.Media
	err = cursor.All(context.TODO(), &medias)
	if err != nil {
		fmt.Printf("Could not decode the messages to an object: %s", err)
		return nil, err
	}

	return medias, nil
}

func (r *Room) GenerateLink() (string, error) {
	link := base64.StdEncoding.EncodeToString([]byte(r.ID.Hex()))
	r.Link = link
	return r.Link, nil
}
