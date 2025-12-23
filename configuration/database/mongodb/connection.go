package mongodb

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	MONGOdB_URL = "MONGODB_URL"
	MONGOdB_DB  = "MONGODB_DB"
)

func NewMongoDBConnection(ctx context.Context) (*mongo.Database, error) {
	mongoDBUrl := os.Getenv(MONGOdB_URL)
	mongoDatabase := os.Getenv(MONGOdB_DB)

	client, err := mongo.Connect(
		ctx, options.Client().ApplyURI(mongoDBUrl))
	if err != nil {
		logger.Error("error when trying to connect to mongodb", err)
	}

	if err = client.Ping(ctx, nil); err != nil {
		logger.Error("error when trying to ping mongodb", err)
		return nil, err
	}

	return client.Database(mongoDatabase), nil
}
