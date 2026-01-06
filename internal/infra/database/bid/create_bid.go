package bid

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/auction_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/bid_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/database/auction"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type BidEntityMongo struct {
	ID        string    `bson:"_id"`
	AuctionID string    `bson:"auction_id"`
	UserID    string    `bson:"user_id"`
	Amount    float64   `bson:"amount"`
	TimeStamp time.Time `bson:"time_stamp"`
}

type BidRepository struct {
	Collection        *mongo.Collection
	AuctionRepository *auction.AuctionRepository
}

func NewBidRepository(database *mongo.Database, auctionRepository *auction.AuctionRepository) *BidRepository {
	return &BidRepository{
		Collection:        database.Collection("bids"),
		AuctionRepository: auctionRepository,
	}
}

func (bd *BidRepository) CreateBid(ctx context.Context, bidEntities []bid_entity.Bid) *internal_error.InternalError {

	var wg sync.WaitGroup

	for _, bid := range bidEntities {
		wg.Add(1)

		go func(bidValue bid_entity.Bid) {
			defer wg.Done()

			auctionEntity, err := bd.AuctionRepository.FindAuctionByID(ctx, bidValue.AuctionID)
			if err != nil {
				logger.Error("Failed to find auction for bid creation", err)
				return
			}

			if auctionEntity.Status != auction_entity.Active {
				logger.Error("Cannot place bid on inactive auction", nil)
				return
			}

			bidMongo := &BidEntityMongo{
				ID:        bidValue.ID,
				AuctionID: bidValue.AuctionID,
				UserID:    bidValue.UserID,
				Amount:    bidValue.Amount,
				TimeStamp: bidValue.TimeStamp,
			}
			if _, err := bd.Collection.InsertOne(ctx, bidMongo); err != nil {
				logger.Error("Failed to create bid", err)
				return
			}

		}(bid)
	}

	wg.Wait()

	return nil
}
