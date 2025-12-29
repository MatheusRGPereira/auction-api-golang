package auction_usecase

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/auction_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/bid_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/bid_usecase"
	"time"
)

type AuctionInputDTO struct {
	ProductName string           `json:"product_name" binding:"required,min=1"`
	Category    string           `json:"category" binding:"required,min=2"`
	Description string           `json:"description" binding:"required,min=10,max=500"`
	Condition   ProductCondition `json:"condition" binding:"oneof=0 1 2"`
}

type AuctionOutputDTO struct {
	ID          string           `json:"id"`
	ProductName string           `json:"product_name"`
	Category    string           `json:"category"`
	Description string           `json:"description"`
	Condition   ProductCondition `json:"condition"`
	Status      AuctionStatus    `json:"status"`
	TimeStamp   time.Time        `json:"timestamp" time_format:"2006-01-02 15:04:05"`
}

type WinningInfoOutputDTo struct {
	Auction AuctionOutputDTO          `json:"auction"`
	Bid     *bid_usecase.BidOutputDTO `json:"bid,omitempty"`
}

type ProductCondition int64
type AuctionStatus int64

type AuctionUseCase struct {
	auctionRepositoryInterface auction_entity.AuctionRepositoryInterface
	bidRepositoryInterface     bid_entity.BidEntityRepository
}

type AuctionUseCaseInterface interface {
	CreateAuction(input AuctionInputDTO) (*AuctionOutputDTO, error)
	FindAuctionById(ctx context.Context, auctionID string) (*AuctionOutputDTO, *internal_error.InternalError)
	FindAuctions(ctx context.Context, status AuctionStatus, category, productName string) *internal_error.InternalError
}

func (a *AuctionUseCase) CreateAuction(ctx context.Context, input AuctionInputDTO) *internal_error.InternalError {
	auction, err := auction_entity.CreateAuction(input.ProductName, input.Category, input.Description, auction_entity.ProductCondition(input.Condition))
	if err != nil {
		return err
	}

	if err := a.auctionRepositoryInterface.CreateAuction(ctx, auction); err != nil {
		return err
	}

	return nil
}
