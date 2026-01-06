package bid_usecase

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
)

func (b *BidUseCase) FindByAuctionId(ctx context.Context, auctionId string) ([]BidOutputDTO, *internal_error.InternalError) {
	bidList, err := b.BidRepository.FindBidByAuctionID(ctx, auctionId)
	if err != nil {
		return nil, err
	}

	var bidOutputList []BidOutputDTO
	for _, bid := range bidList {
		bidOutput := BidOutputDTO{
			ID:        bid.ID,
			AuctionID: bid.AuctionID,
			UserID:    bid.UserID,
			Amount:    bid.Amount,
			TimeStamp: bid.TimeStamp,
		}
		bidOutputList = append(bidOutputList, bidOutput)
	}

	return bidOutputList, nil
}

func (b *BidUseCase) FindWinningBidByAuctionID(ctx context.Context, auctionID string) (*BidOutputDTO, *internal_error.InternalError) {
	bid, err := b.BidRepository.FindWinningBidByAuctionID(ctx, auctionID)
	if err != nil {
		return nil, err
	}

	return &BidOutputDTO{
		ID:        bid.ID,
		AuctionID: bid.AuctionID,
		UserID:    bid.UserID,
		Amount:    bid.Amount,
		TimeStamp: bid.TimeStamp,
	}, nil
}
