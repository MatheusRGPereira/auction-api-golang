package user

import (
	"context"
	"errors"
	"fmt"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/user_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserEntityMongo struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
}

type UserRepository struct {
	Collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		Collection: db.Collection("users"),
	}
}

func (r *UserRepository) FindUserByID(ctx context.Context, userId string) (*user_entity.User, *internal_error.InternalError) {

	filter := bson.M{"_id": userId}

	var userEntityMongo UserEntityMongo
	err := r.Collection.FindOne(ctx, filter).Decode(&userEntityMongo)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			logger.Error(fmt.Sprintf("User not found with this id = %s", userId), err)
			return nil, internal_error.NewNotFoundError(fmt.Sprintf("User not found with this id = %s", userId))
		}
		return nil, internal_error.NewInternalServerError("Failed to find user")
	}

	user := &user_entity.User{
		ID:   userEntityMongo.ID,
		Name: userEntityMongo.Name,
	}

	return user, nil

}
