package bid_usecase

import (
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/bid_entity"
	"time"
)

type BidOutputDTO struct {
	ID        string    `json:"id"`
	AuctionID string    `json:"auction_id"`
	UserID    string    `json:"user_id"`
	Amount    float64   `json:"amount"`
	TimeStamp time.Time `json:"timestamp" time_format:"2006-01-02 15:04:05"`
}

type BidUseCase struct {
	BidRepository bid_entity.BidEntityRepository
}
