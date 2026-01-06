package bid

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/bid_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (bd *BidRepository) FindBidByAuctionID(
	ctx context.Context,
	auctionID string,
) ([]bid_entity.Bid, *internal_error.InternalError) {

	filter := bson.M{"auction_id": auctionID}

	cursor, err := bd.Collection.Find(ctx, filter)
	if err != nil {
		logger.Error("Failed to find bids by auction ID", err)
		return nil, internal_error.NewInternalServerError("Failed to find bids by auction ID")
	}

	var bidEntitiesMongo []BidEntityMongo
	if err := cursor.All(ctx, &bidEntitiesMongo); err != nil {
		logger.Error("Failed to decode bids from database", err)
		return nil, internal_error.NewInternalServerError("Failed to decode bids from database")
	}

	var bidEntities []bid_entity.Bid
	for _, bidMongo := range bidEntitiesMongo {
		bidEntities = append(bidEntities, bid_entity.Bid{
			ID:        bidMongo.ID,
			AuctionID: bidMongo.AuctionID,
			UserID:    bidMongo.UserID,
			Amount:    bidMongo.Amount,
			TimeStamp: bidMongo.TimeStamp,
		})
	}

	return bidEntities, nil
}

func (bd *BidRepository) FindWinningBidByAuctionID(
	ctx context.Context, auctionID string,
) (*bid_entity.Bid, *internal_error.InternalError) {

	filter := bson.M{"auction_id": auctionID}

	var bidEntityMongo BidEntityMongo
	opts := options.FindOne().SetSort(bson.D{{"amount", -1}})
	if err := bd.Collection.FindOne(ctx, filter, opts).Decode(&bidEntityMongo); err != nil {
		logger.Error("Failed to find winning bid by auction ID", err)
		return nil, internal_error.NewInternalServerError("Failed to find winning bid by auction ID")
	}

	return &bid_entity.Bid{
		ID:        bidEntityMongo.ID,
		AuctionID: bidEntityMongo.AuctionID,
		UserID:    bidEntityMongo.UserID,
		Amount:    bidEntityMongo.Amount,
		TimeStamp: bidEntityMongo.TimeStamp,
	}, nil

}
