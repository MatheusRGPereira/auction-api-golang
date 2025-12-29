package auction_controller

import (
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/api/web/validation"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/auction_usecase"

	"github.com/gin-gonic/gin"
)

type auctionController struct {
	auctionUseCase auction_usecase.AuctionUseCase
}

func NewAuctionController(auctionUse auction_usecase.AuctionUseCase) *auctionController {
	return &auctionController{
		auctionUseCase: auctionUse,
	}
}

func (a *auctionController) CreateAuction(c *gin.Context) {
	var auctionInputDto auction_usecase.AuctionInputDTO

	if err := c.ShouldBindJSON(&auctionInputDto); err != nil {
		restErr := validation.ValidateErr(err)
		c.JSON(restErr.Code, restErr)
		return
	}
	err := a.auctionUseCase.CreateAuction(c.Request.Context(), auctionInputDto)
	if err != nil {
		restErr := validation.ValidateErr(err)
		c.JSON(restErr.Code, restErr)
		return
	}
}
