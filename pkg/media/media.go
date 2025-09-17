package media

import (
	"context"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Media struct {
	ID       primitive.ObjectID `bson:"_id"`
	Name string
	Type string
}

func NewMedia(name, t string) (*Media, error) {
	_ = godotenv.Load()

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(os.Getenv("MONGODB_URI")))

	if err != nil {
		return nil, err
	}

	defer func() {
		_ = client.Disconnect(context.TODO())
	}()

	coll := client.Database("bday").Collection("rooms")

	newMedia := Media{
		ID: primitive.NewObjectID(),
		Name: name,
		Type: t,
	}
	_, err = coll.InsertOne(context.TODO(), newMedia)

	if err != nil {
		return nil, err
	}

	return &newMedia, nil
}
