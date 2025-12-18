package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017/")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("MongoDB connection failed")
	}

	fmt.Println("✅ MongoDB connected successfully")

	DB = client.Database("url_shortener_db")
}

func InsertURL(data interface{}) error {
	collection := DB.Collection("urls")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, data)
	return err
}

func FindByShortURL(shortUrl string) (*mongo.SingleResult, error) {
	collection := DB.Collection("urls")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result := collection.FindOne(ctx, map[string]string{
		"short_url": shortUrl,
	})
	fmt.Printf("\n")
	fmt.Println("error", result.Err())
	fmt.Printf("\n")
	return result, result.Err()
}
