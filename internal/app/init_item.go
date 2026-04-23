package app

import (
	"time"

	"BE-FINANCE/internal/domain"
	itemUsecase "BE-FINANCE/internal/usecase/item"
)

func InitializeItemUsecase(repos *Repositories) domain.ItemUsecase {
	return itemUsecase.NewItemUsecase(
		repos.Item,
		10*time.Second,
	)
}
