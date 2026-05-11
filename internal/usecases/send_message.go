package usecases

import (
	"context"

	"github.com/vladen41k/event-collector/internal/entity"
)

type EventSender interface {
	Send(ctx context.Context, event *entity.Event) error
}

type EventUseCase struct {
	sender EventSender
}

func NewEventUseCase(sender EventSender) *EventUseCase {
	return &EventUseCase{sender: sender}
}

func (uc *EventUseCase) SendMessage(ctx context.Context, msg *entity.Event) error {
	return uc.sender.Send(ctx, msg)
}
