package auction_usecase

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/auction_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/bid_usecase"
)

func (a *AuctionUseCase) FindAuctionById(ctx context.Context, auctionID string) (*AuctionOutputDTO, *internal_error.InternalError) {
	auctionEntity, err := a.auctionRepositoryInterface.FindAuctionById(ctx, auctionID)
	if err != nil {
		return nil, err
	}
	return &AuctionOutputDTO{
		ID:          auctionEntity.ID,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   ProductCondition(auctionEntity.Condition),
		Status:      AuctionStatus(auctionEntity.Status),
		TimeStamp:   auctionEntity.TimeStamp,
	}, nil
}

func (a *AuctionUseCase) FindAuctions(ctx context.Context, status AuctionStatus, category, productName string) ([]AuctionOutputDTO, *internal_error.InternalError) {
	auctionEntities, err := a.auctionRepositoryInterface.FindAuctions(ctx, auction_entity.AuctionStatus(status), category, productName)
	if err != nil {
		return nil, err
	}

	var auctionOutputs []AuctionOutputDTO
	for _, auctionEntity := range auctionEntities {
		auctionOutputs = append(auctionOutputs, AuctionOutputDTO{
			ID:          auctionEntity.ID,
			ProductName: auctionEntity.ProductName,
			Category:    auctionEntity.Category,
			Description: auctionEntity.Description,
			Condition:   ProductCondition(auctionEntity.Condition),
			Status:      AuctionStatus(auctionEntity.Status),
			TimeStamp:   auctionEntity.TimeStamp,
		})
	}

	return auctionOutputs, nil
}

func (a *AuctionUseCase) FindWinningBidAuctionId(ctx context.Context, auctionID string) (*WinningInfoOutputDTo, *internal_error.InternalError) {
	auction, err := a.auctionRepositoryInterface.FindAuctionById(ctx, auctionID)
	if err != nil {
		return nil, err
	}

	AuctionOutputDTO := AuctionOutputDTO{
		ID:          auction.ID,
		ProductName: auction.ProductName,
		Category:    auction.Category,
		Description: auction.Description,
		Condition:   ProductCondition(auction.Condition),
		Status:      AuctionStatus(auction.Status),
		TimeStamp:   auction.TimeStamp,
	}

	bidWinning, err := a.bidRepositoryInterface.FindWinningBidAuctionId(ctx, auctionID)
	if err != nil {
		return &WinningInfoOutputDTo{
			Auction: AuctionOutputDTO,
			Bid:     nil,
		}, nil
	}

	BidOutputDTO := &bid_usecase.BidOutputDTO{
		ID:        bidWinning.ID,
		AuctionID: bidWinning.AuctionID,
		UserID:    bidWinning.UserID,
		Amount:    bidWinning.Amount,
		TimeStamp: bidWinning.TimeStamp,
	}

	return &WinningInfoOutputDTo{
		Auction: AuctionOutputDTO,
		Bid:     BidOutputDTO,
	}, nil

}
