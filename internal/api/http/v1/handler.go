package v1

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	grpcadapter "github.com/vladen41k/event-collector/internal/adapters/grpc"
	"github.com/vladen41k/event-collector/internal/adapters/kafka"
	"github.com/vladen41k/event-collector/internal/entity"
	"github.com/vladen41k/event-collector/internal/usecases"
)

type HandlerServer struct {
	appName  string
	log      *slog.Logger
	producer *kafka.Producer
	grpc     *grpcadapter.Client
}

func NewHandlerServer(log *slog.Logger, producer *kafka.Producer, grpcClient *grpcadapter.Client, appName string) *HandlerServer {
	return &HandlerServer{log: log, producer: producer, grpc: grpcClient, appName: appName}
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
	
	event := s.createEvent(body)
	var sender usecases.EventSender
	if body.Sync != nil && *body.Sync {
		sender = s.grpc
	} else {
		sender = s.producer
	}

	usecase := usecases.NewEventUseCase(sender)
	err = usecase.SendMessage(ctx, event)
	if err != nil {
		s.log.ErrorContext(ctx, "send event failed", "err", err)
		return CreateEvent400JSONResponse{ErrorMessage: "something wrong"}, nil
	}

	return CreateEvent204Response{}, nil
}

func (s *HandlerServer) createEvent(body *CreateEventJSONRequestBody) *entity.Event {
	var elementID string
	if body.ElementId != nil {
		elementID = *body.ElementId
	}

	var metadata map[string]any
	if body.Metadata != nil {
		metadata = *body.Metadata
	}

	return &entity.Event{
		EventID:    uuid.NewString(),
		EventType:  body.EventType,
		SessionID:  body.SessionId,
		PageURL:    body.PageUrl,
		ElementID:  elementID,
		Timestamp:  body.Timestamp,
		ReceivedAt: time.Now(),
		Metadata:   metadata,
	}
}
