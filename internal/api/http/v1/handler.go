package v1

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/vladen41k/event-collector/internal/adapters/kafka"
	"github.com/vladen41k/event-collector/internal/entity"
	"github.com/vladen41k/event-collector/internal/usecases"
)

type HandlerServer struct {
	appName  string
	log      *slog.Logger
	producer *kafka.Producer
}

func NewHandlerServer(log *slog.Logger, producer *kafka.Producer, appName string) *HandlerServer {
	return &HandlerServer{log: log, producer: producer, appName: appName}
}

func (s *HandlerServer) GetHealth(ctx context.Context, request GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Name: s.appName}, nil
}

func (s *HandlerServer) CreateEvent(ctx context.Context, request CreateEventRequestObject) (CreateEventResponseObject, error) {
	body := request.Body
	if body == nil {
		s.log.ErrorContext(ctx, "empty create event body")
		return CreateEvent400JSONResponse{ErrorMessage: "body is empty"}, nil
	}

	bodyJSON, err := json.Marshal(body)
	if err != nil {
		s.log.ErrorContext(ctx, "marshal event body failed", "err", err)
		return CreateEvent400JSONResponse{ErrorMessage: "marshal event body failed"}, nil
	} else {
		s.log.InfoContext(ctx, "event received", slog.String("body", string(bodyJSON)))
	}

	usecase := usecases.NewEventUseCase(s.producer)
	err = usecase.SendMessage(
		ctx,
		&entity.Event{
			EventID:    uuid.NewString(),
			EventType:  body.EventType,
			SessionID:  body.SessionId,
			PageURL:    body.PageUrl,
			ElementID:  *body.ElementId,
			Timestamp:  body.Timestamp.Format(time.RFC3339),
			ReceivedAt: time.Now().Format(time.RFC3339),
			Metadata:   *body.Metadata,
		},
	)
	if err != nil {
		s.log.ErrorContext(ctx, "send event failed", "err", err)
		return CreateEvent400JSONResponse{ErrorMessage: "something wrong"}, nil
	}

	return CreateEvent204Response{}, nil
}
