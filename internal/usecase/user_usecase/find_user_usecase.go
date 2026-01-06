package user_usecase

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/entity/user_entity"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
)

func NewUserUseCase(userRepo user_entity.UserRepositoryinterface) *UserUseCase {
	return &UserUseCase{
		UserRepository: userRepo,
	}
}

type UserUseCase struct {
	UserRepository user_entity.UserRepositoryinterface
}

type UserOutputDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type UserUseCaseInterface interface {
	FindUserByID(ctx context.Context, userID string) (*UserOutputDTO, *internal_error.InternalError)
}

func (u *UserUseCase) FindUserByID(ctx context.Context, userID string) (*UserOutputDTO, *internal_error.InternalError) {
	userEntity, err := u.UserRepository.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UserOutputDTO{
		ID:   userEntity.ID,
		Name: userEntity.Name,
	}, nil
}
