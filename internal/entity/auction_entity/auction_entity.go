package auction_entity

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"time"

	"github.com/google/uuid"
)

func CreateAuction(productName, category, description string, condition ProductCondition) (*Auction, *internal_error.InternalError) {
	auction := &Auction{
		ID:          uuid.New().String(), // Assume this function generates a unique ID
		ProductName: productName,
		Category:    category,
		Description: description,
		Condition:   condition,
		Status:      Active,
		TimeStamp:   time.Now(),
	}

	if err := auction.Validate(); err != nil {
		return nil, err
	}
	return auction, nil
}

func (a *Auction) Validate() *internal_error.InternalError {
	if len(a.ProductName) <= 1 ||
		len(a.Category) <= 1 ||
		len(a.Description) <= 1 &&
			(a.Condition != New && a.Condition != Used && a.Condition != Refurbished) {
		return internal_error.NewBadRequestError("Invalid auction object")
	}
	return nil
}

type Auction struct {
	ID          string
	ProductName string
	Category    string
	Description string
	Condition   ProductCondition
	Status      AuctionStatus
	TimeStamp   time.Time
}

type ProductCondition int
type AuctionStatus int

const (
	Active AuctionStatus = iota
	Closed
)

const (
	New ProductCondition = iota
	Used
	Refurbished
)

type AuctionRepositoryInterface interface {
	CreateAuction(ctx context.Context, auctionEntity *Auction) *internal_error.InternalError
	FindAuctionById(ctx context.Context, auctionID string) (*Auction, *internal_error.InternalError)
	FindAuctions(ctx context.Context, status AuctionStatus, category, productName string) ([]*Auction, *internal_error.InternalError)
}
