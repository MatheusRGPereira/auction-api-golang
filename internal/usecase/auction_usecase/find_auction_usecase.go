package auction_usecase

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/logger"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/auction_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/bid_usecase"
)

func (a *AuctionUseCase) FindAuctionByID(ctx context.Context, auctionID string) (*AuctionOutputDTO, *internal_error.InternalError) {
	auctionEntity, err := a.auctionRepositoryInterface.FindAuctionByID(ctx, auctionID)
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

func (au *AuctionUseCase) FindAuctions(
	ctx context.Context,
	status AuctionStatus,
	category, productName string) ([]AuctionOutputDTO, *internal_error.InternalError) {
	auctionEntities, err := au.auctionRepositoryInterface.FindAuctions(
		ctx, auction_entity.AuctionStatus(status), category, productName)
	if err != nil {
		return nil, err
	}

	var auctionOutputs []AuctionOutputDTO
	for _, value := range auctionEntities {
		auctionOutputs = append(auctionOutputs, AuctionOutputDTO{
			ID:          value.ID,
			ProductName: value.ProductName,
			Category:    value.Category,
			Description: value.Description,
			Condition:   ProductCondition(value.Condition),
			Status:      AuctionStatus(value.Status),
			TimeStamp:   value.TimeStamp,
		})
	}

	return auctionOutputs, nil
}

func (au *AuctionUseCase) FindWinningBidAuctionId(
	ctx context.Context,
	auctionId string) (*WinningInfoOutputDTo, *internal_error.InternalError) {
	auction, err := au.auctionRepositoryInterface.FindAuctionByID(ctx, auctionId)
	if err != nil {
		return nil, err
	}

	auctionOutputDTO := AuctionOutputDTO{
		ID:          auction.ID,
		ProductName: auction.ProductName,
		Category:    auction.Category,
		Description: auction.Description,
		Condition:   ProductCondition(auction.Condition),
		Status:      AuctionStatus(auction.Status),
		TimeStamp:   auction.TimeStamp,
	}

	bidWinning, err := au.bidRepositoryInterface.FindWinningBidByAuctionID(ctx, auction.ID)
	if err != nil {
		logger.Error("", err)
		return &WinningInfoOutputDTo{
			Auction: auctionOutputDTO,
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
		Auction: auctionOutputDTO,
		Bid:     BidOutputDTO,
	}, nil
}
