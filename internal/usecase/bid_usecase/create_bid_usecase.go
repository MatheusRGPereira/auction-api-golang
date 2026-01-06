package bid_usecase

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/bid_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"os"
	"strconv"
	"time"
)

type BidInputDTO struct {
	AuctionID string  `json:"auction_id"`
	UserID    string  `json:"user_id"`
	Amount    float64 `json:"amount"`
}

type BidOutputDTO struct {
	ID        string    `json:"id"`
	AuctionID string    `json:"auction_id"`
	UserID    string    `json:"user_id"`
	Amount    float64   `json:"amount"`
	TimeStamp time.Time `json:"timestamp" time_format:"2006-01-02 15:04:05"`
}

type BidUseCase struct {
	BidRepository       bid_entity.BidEntityRepository
	timer               *time.Timer
	maxBatchSize        int
	batchInsertInterval time.Duration
	bidChannel          chan bid_entity.Bid
}

func NewBidUseCase(b bid_entity.BidEntityRepository) *BidUseCase {
	maxSizeInterval := getMaxBatchSizeInterval()
	maxBatchSize := getMaxBatchSize()
	bidUseCase := &BidUseCase{
		BidRepository:       b,
		maxBatchSize:        maxBatchSize,
		batchInsertInterval: maxSizeInterval,
		timer:               time.NewTimer(maxSizeInterval),
		bidChannel:          make(chan bid_entity.Bid, maxBatchSize),
	}
	bidUseCase.triggerCreateRoutine(context.Background())
	return bidUseCase
}

var bidBatch []bid_entity.Bid

type BidUseCaseInterface interface {
	CreateBid(ctx context.Context, input BidInputDTO) *internal_error.InternalError
	FindWinningBidByAuctionID(ctx context.Context, auctionID string) (*BidOutputDTO, *internal_error.InternalError)
	FindByAuctionId(ctx context.Context, auctionId string) ([]BidOutputDTO, *internal_error.InternalError)
}

func (b BidUseCase) triggerCreateRoutine(ctx context.Context) {
	go func() {
		defer close(b.bidChannel)

		for {
			select {
			case bidEntity, ok := <-b.bidChannel:
				if !ok {
					if len(bidBatch) > 0 {
						if err := b.BidRepository.CreateBid(ctx, bidBatch); err != nil {
							logger.Error("Failed to insert bid batch:", err)
						}
					}
					return
				}

				bidBatch = append(bidBatch, bidEntity)
				if len(bidBatch) >= b.maxBatchSize {
					if err := b.BidRepository.CreateBid(ctx, bidBatch); err != nil {
						logger.Error("error trying to process bid batch:", err)
					}

					bidBatch = nil
					b.timer.Reset(b.batchInsertInterval)
				}

			case <-b.timer.C:
				if len(bidBatch) > 0 {
					if err := b.BidRepository.CreateBid(ctx, bidBatch); err != nil {
						logger.Error("Failed to insert bid batch:", err)
					}
					bidBatch = nil
				}
			}
		}
	}()
}

func (b BidUseCase) CreateBid(ctx context.Context, input BidInputDTO) *internal_error.InternalError {

	bidEntity, err := bid_entity.CreateBid(input.UserID, input.AuctionID, input.Amount)
	if err != nil {
		return err
	}

	b.bidChannel <- *bidEntity

	return nil
}

func getMaxBatchSizeInterval() time.Duration {
	batchInsertInterval := os.Getenv("BATCH_INSERT_INTERVAL")

	duration, err := time.ParseDuration(batchInsertInterval)
	if err != nil {
		return 3 * time.Minute
	}

	return duration
}

func getMaxBatchSize() int {
	value, err := strconv.Atoi(os.Getenv("MAX_BATCH_SIZE"))
	if err != nil {
		return 5
	}
	return value
}
