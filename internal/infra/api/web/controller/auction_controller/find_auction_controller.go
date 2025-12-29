package auction_controller

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/rest_err"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/auction_usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (a *auctionController) FindAuctionById(c *gin.Context) {

	auctionId := c.Param("auction_id")

	if err := uuid.Validate(auctionId); err != nil {
		errRest := rest_err.NewBadRequestError("Invalid fields", rest_err.Causes{
			Field:   "AuctionId",
			Message: "Invalid UUID value",
		})

		c.JSON(errRest.Code, errRest)
		return
	}

	auctionData, err := a.auctionUseCase.FindAuctionById(context.Background(), auctionId)
	if err != nil {
		restErr := rest_err.ConvertError(err)
		c.JSON(restErr.Code, restErr)
		return
	}
	c.JSON(http.StatusOK, auctionData)

}

func (a *auctionController) FindAuctions(c *gin.Context) {
	status := c.Param("status")
	category := c.Param("category")
	productName := c.Param("product_name")

	statusNumber, errConv := strconv.Atoi(status)
	if errConv != nil {
		errRest := rest_err.NewBadRequestError("Error trying to validate auction status param")

		c.JSON(errRest.Code, errRest)
		return
	}

	auctionData, err := a.auctionUseCase.FindAuctions(context.Background(), auction_usecase.AuctionStatus(statusNumber), category, productName)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.JSON(http.StatusOK, auctionData)

}

func (a *auctionController) FindWinningBidByAuctionId(c *gin.Context) {

	auctionId := c.Param("auction_id")

	if err := uuid.Validate(auctionId); err != nil {
		errRest := rest_err.NewBadRequestError("Invalid fields", rest_err.Causes{
			Field:   "AuctionId",
			Message: "Invalid UUID value",
		})

		c.JSON(errRest.Code, errRest)
		return
	}

	auctionData, err := a.auctionUseCase.FindWinningBidAuctionId(context.Background(), auctionId)
	if err != nil {
		restErr := rest_err.ConvertError(err)
		c.JSON(restErr.Code, restErr)
		return
	}
	c.JSON(http.StatusOK, auctionData)

}
