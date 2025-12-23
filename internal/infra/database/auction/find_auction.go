package auction

import (
	"context"
	"errors"
	"fmt"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/auction_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (r *AuctionRepository) FindAuctionByID(ctx context.Context, auctionId string) (*auction_entity.Auction, *internal_error.InternalError) {

	filter := bson.M{"_id": auctionId}

	var auctionEntityMongo AuctionEntityMongo
	err := r.Collection.FindOne(ctx, filter).Decode(&auctionEntityMongo)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			logger.Error(fmt.Sprintf("Auction not found with this id = %s", auctionId), err)
			return nil, internal_error.NewNotFoundError(fmt.Sprintf("Auction not found with this id = %s", auctionId))
		}
		return nil, internal_error.NewInternalServerError("Failed to find auction")
	}

	auction := &auction_entity.Auction{
		ID:          auctionEntityMongo.ID,
		ProductName: auctionEntityMongo.ProductName,
		Category:    auctionEntityMongo.Category,
		Description: auctionEntityMongo.Description,
		Condition:   auctionEntityMongo.Condition,
		Status:      auctionEntityMongo.Status,
		TimeStamp:   time.Unix(auctionEntityMongo.TimeStamp, 0),
	}

	return auction, nil

}

func (r *AuctionRepository) FindAuctions(
	ctx context.Context,
	status auction_entity.AuctionStatus,
	category, productName string,
) ([]auction_entity.Auction, *internal_error.InternalError) {

	filter := bson.M{}

	if status != 0 {
		filter["status"] = status
	}
	if category != "" {
		filter["category"] = category
	}
	if productName != "" {
		filter["product_name"] = bson.M{"$regex": productName, "$options": "i"}
	}

	cursor, err := r.Collection.Find(ctx, filter)
	if err != nil {
		logger.Error("Failed to find auctions", err)
		return nil, internal_error.NewInternalServerError("Failed to find auctions")
	}
	defer cursor.Close(ctx)

	var auctionEntityMongo []AuctionEntityMongo
	if err = cursor.All(ctx, &auctionEntityMongo); err != nil {
		logger.Error("Failed to decode auctions", err)
		return nil, internal_error.NewInternalServerError("Failed to decode auctions")
	}

	var auctionEntity []auction_entity.Auction
	for _, auction := range auctionEntityMongo {
		auctionEntity = append(auctionEntity, auction_entity.Auction{
			ID:          auction.ID,
			ProductName: auction.ProductName,
			Category:    auction.Category,
			Description: auction.Description,
			Condition:   auction.Condition,
			Status:      auction.Status,
			TimeStamp:   time.Unix(auction.TimeStamp, 0),
		})
	}

	return auctionEntity, nil

}
