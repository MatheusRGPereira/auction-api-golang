package bid_controller

import (
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/rest_err"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/infra/api/web/validation"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/bid_usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type bidController struct {
	bidUseCase bid_usecase.BidUseCaseInterface
}

func NewBidController(bidUse bid_usecase.BidUseCaseInterface) *bidController {
	return &bidController{
		bidUseCase: bidUse,
	}
}

func (b *bidController) CreateBid(c *gin.Context) {
	var bidInputDto bid_usecase.BidInputDTO

	if err := c.ShouldBindJSON(&bidInputDto); err != nil {
		restErr := validation.ValidateErr(err)
		c.JSON(restErr.Code, restErr)
		return
	}

	err := b.bidUseCase.CreateBid(c.Request.Context(), bidInputDto)
	if err != nil {
		restErr := rest_err.ConvertError(err)

		c.JSON(restErr.Code, restErr)
		return
	}

	c.Status(http.StatusCreated)
}
