package usecase

import (
	"context"
	"log"
)

type MessageUsecase struct{}

func NewMessageUsecase() *MessageUsecase {
	return &MessageUsecase{}
}

func (u *MessageUsecase) ProcessMessage(ctx context.Context, msg string) {
	// business logic เช่น log, transform, call DB
	log.Printf("Processing message: %s", msg)
}
