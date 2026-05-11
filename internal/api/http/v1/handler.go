package v1

import (
	"context"
	"log/slog"

	"github.com/vladen41k/event-collector/internal/adapters/kafka"
	"github.com/vladen41k/event-collector/internal/entity"
	"github.com/vladen41k/event-collector/internal/usecases"
)

type HandlerServer struct {
	log *slog.Logger
	producer *kafka.Producer
}

func NewHandlerServer(log *slog.Logger, producer *kafka.Producer) *HandlerServer {
	return &HandlerServer{log: log, producer: producer}
}

func (s *HandlerServer) CreateEvent(ctx context.Context, request CreateEventRequestObject) (CreateEventResponseObject, error) {
	body := request.Body
	if body == nil {
		s.log.WarnContext(ctx, "empty create event body")
		return CreateEvent400JSONResponse {ErrorMessage: "" }, nil
	}

	s.log.InfoContext(ctx, "event received",
		slog.String("event", body.Event),
		slog.String("message", body.Message),
	)

	usecase := usecases.NewEventUseCase(s.producer)
	usecase.SendMesage(
		ctx,
		&entity.Event{Event: body.Event, Message: body.Message},
	)

	return CreateEvent204Response{}, nil
}
