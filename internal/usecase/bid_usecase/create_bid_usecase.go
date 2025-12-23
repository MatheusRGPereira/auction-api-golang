package bid_usecase

import (
	"context"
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
	BidRepository bid_entity.BidEntityRepository

	timer               *time.Timer
	maxBatchSize        int
	batchInsertInterval time.Duration
}

func NewBidUseCase(b bid_entity.BidEntityRepository) *BidUseCase {
	maxSizeInterval := getMaxBatchSizeInterval()
	return &BidUseCase{
		BidRepository:       b,
		maxBatchSize:        getMaxBatchSize(),
		batchInsertInterval: maxSizeInterval,
		timer:               time.NewTimer(maxSizeInterval),
	}
}

type BidUseCaseInterface interface {
	CreateBid(ctx context.Context, input BidInputDTO) *internal_error.InternalError
	FindWinningBidAuctionId(ctx context.Context, auctionId string) (*BidOutputDTO, *internal_error.InternalError)
	FindByAuctionId(ctx context.Context, auctionId string) ([]BidOutputDTO, *internal_error.InternalError)
}

func (b BidUseCase) CreateBid(ctx context.Context, input BidInputDTO) *internal_error.InternalError {

	bidChannel := make(chan bid_entity.Bid, b.maxBatchSize)

	go func() {
		defer close(bidChannel)
	}()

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
