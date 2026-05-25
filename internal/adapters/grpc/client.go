package grpc

import (
	"context"
	"fmt"
	"time"

	eventv1 "github.com/vladen41k/click-stream-protos/gen/go/event/v1"
	"github.com/vladen41k/event-collector/config"
	"github.com/vladen41k/event-collector/internal/entity"
	grpcpkg "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Client struct {
	conn    *grpcpkg.ClientConn
	client  eventv1.EventServiceClient
	timeout time.Duration
}

func NewClient(cfg *config.GRPCClient) (*Client, error) {
	if cfg == nil || cfg.Address == "" {
		return nil, fmt.Errorf("grpc.NewClient: address must not be blank")
	}

	conn, err := grpcpkg.NewClient(
		cfg.Address,
		grpcpkg.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc.NewClient: %w", err)
	}

	return &Client{
		conn:    conn,
		client:  eventv1.NewEventServiceClient(conn),
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Send(ctx context.Context, event *entity.Event) error {
	request, err := toProtoEvent(event)
	if err != nil {
		return fmt.Errorf("toProtoEvent: %w", err)
	}

	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	if _, err := c.client.CreateEvent(callCtx, request); err != nil {
		return fmt.Errorf("c.client.CreateEvent: %w", err)
	}

	return nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func toProtoEvent(event *entity.Event) (*eventv1.EventRequest, error) {
	var elementID *string
	if event.ElementID != "" {
		elementID = &event.ElementID
	}

	var metadata *structpb.Struct
	var err error
	if event.Metadata != nil {
		metadata, err = structpb.NewStruct(event.Metadata)
		if err != nil {
			return nil, fmt.Errorf("structpb.NewStruct: %w", err)
		}
	}

	return &eventv1.EventRequest{
		EventId:    event.EventID,
		EventType:  event.EventType,
		SessionId:  event.SessionID,
		PageUrl:    event.PageURL,
		ElementId:  elementID,
		Timestamp:  timestamppb.New(event.Timestamp),
		ReceivedAt: timestamppb.New(event.ReceivedAt),
		Metadata:   metadata,
	}, nil
}
