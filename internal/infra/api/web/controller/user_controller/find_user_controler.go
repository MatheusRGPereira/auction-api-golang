package user_controller

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/configuration/rest_err"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/usecase/user_usecase"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserController struct {
	userUseCase user_usecase.UserUseCaseInterface
}

func NewUserController(userUseCase user_usecase.UserUseCaseInterface) *UserController {
	return &UserController{
		userUseCase: userUseCase,
	}
}

func (u *UserController) FindUserById(c *gin.Context) {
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
