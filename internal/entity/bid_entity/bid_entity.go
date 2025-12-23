package bid_entity

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"time"
)

type Bid struct {
	ID        string
	AuctionID string
	UserID    string
	Amount    float64
	TimeStamp time.Time
}

type BidEntityRepository interface {
	CreateBid(ctx context.Context, bidEntities []Bid) *internal_error.InternalError
	FindByAuctionId(ctx context.Context, auctionId string) ([]Bid, *internal_error.InternalError)
	FindWinningBidAuctionId(ctx context.Context, auctionId string) (*Bid, *internal_error.InternalError)
}
