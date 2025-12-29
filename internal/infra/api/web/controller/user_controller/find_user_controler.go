package user_controller

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/rest_err"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/user_usecase"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type userController struct {
	userUseCase user_usecase.UserUseCase
}

func NewUserController(userUse user_usecase.UserUseCase) *userController {
	return &userController{
		userUseCase: userUse,
	}
}

func (u *userController) FindUserById(c *gin.Context) {
	userId := c.Param("user_id")

	if err := uuid.Validate(userId); err != nil {
		errRest := rest_err.NewBadRequestError("Invalid fields", rest_err.Causes{
			Field:   "UserId",
			Message: "Invalid UUID value",
		})

		c.JSON(errRest.Code, errRest)
	}

	userData, err := u.userUseCase.FindUserByID(context.Background(), userId)
	if err != nil {
		restErr := rest_err.ConvertError(err)
		c.JSON(restErr.Code, restErr)
		return
	}
	c.JSON(http.StatusOK, userData)
}
