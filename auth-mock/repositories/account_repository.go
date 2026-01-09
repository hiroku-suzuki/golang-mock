package repositories

import (
	"context"

	"auth-mock/models"
)

type AccountRepository interface {
	FindByID(ctx context.Context, id string) (*models.Account, error)
}
