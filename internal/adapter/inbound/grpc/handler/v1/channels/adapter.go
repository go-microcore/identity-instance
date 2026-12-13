// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package channels

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	authcontext "go.microcore.dev/auth-sdk/context"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/channels"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	// AdapterConfig provides accounts GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     channels.Channels
		AuditClient auditclient.Client
	}

	// Adapter handles channels gRPC requests.
	Adapter struct {
		identityservicev1.UnimplementedChannelsServiceServer
		logger      *slog.Logger
		service     channels.Channels
		auditClient auditclient.Client
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.ChannelsServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// BeginCreateEmailChannel starts the email channel creation flow.
func (a *Adapter) BeginCreateEmailChannel(
	ctx context.Context,
	req *identityservicev1.BeginCreateEmailChannelRequest,
) (*identityservicev1.BeginCreateEmailChannelResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"address": req.GetAddress(),
	}

	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin create email channel
	challengeID, err := a.service.BeginCreateEmailChannel(
		ctx,
		channels.CreateEmailChannelData{
			AccountID: *authCtx.AccountID,
			Address:   req.GetAddress(),
		},
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin create email channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginCreateEmailChannelResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteCreateEmailChannel completes the email channel creation flow.
func (a *Adapter) CompleteCreateEmailChannel(
	ctx context.Context,
	req *identityservicev1.CompleteCreateEmailChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete create email channel
	if err := a.service.CompleteCreateEmailChannel(
		ctx,
		req.GetChallengeId(),
	); err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete create email channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// BeginUpdateEmailChannel starts the email channel update flow.
func (a *Adapter) BeginUpdateEmailChannel(
	ctx context.Context,
	req *identityservicev1.BeginUpdateEmailChannelRequest,
) (*identityservicev1.BeginUpdateEmailChannelResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"address": req.GetAddress(),
	}

	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin update email channel
	challengeID, err := a.service.BeginUpdateEmailChannel(
		ctx,
		channels.UpdateEmailChannelData{
			AccountID: *authCtx.AccountID,
			Address:   req.GetAddress(),
		},
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin update email channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginUpdateEmailChannelResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteUpdateEmailChannel completes the email channel update flow.
func (a *Adapter) CompleteUpdateEmailChannel(
	ctx context.Context,
	req *identityservicev1.CompleteUpdateEmailChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete update email channel
	if err := a.service.CompleteUpdateEmailChannel(
		ctx,
		req.GetChallengeId(),
	); err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete update email channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// BeginDeleteEmailChannel starts the email channel deletion flow.
func (a *Adapter) BeginDeleteEmailChannel(
	ctx context.Context,
	req *emptypb.Empty,
) (*identityservicev1.BeginDeleteEmailChannelResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin delete email channel
	challengeID, err := a.service.BeginDeleteEmailChannel(
		ctx,
		*authCtx.AccountID,
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  nil,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin delete email channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginDeleteEmailChannelResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteDeleteEmailChannel completes the email channel deletion flow.
func (a *Adapter) CompleteDeleteEmailChannel(
	ctx context.Context,
	req *identityservicev1.CompleteDeleteEmailChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete delete email channel
	if err := a.service.CompleteDeleteEmailChannel(
		ctx,
		req.GetChallengeId(),
	); err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete delete email channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// BeginCreateTelegramChannel starts the Telegram channel creation flow.
func (a *Adapter) BeginCreateTelegramChannel(
	ctx context.Context,
	req *identityservicev1.BeginCreateTelegramChannelRequest,
) (*identityservicev1.BeginCreateTelegramChannelResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"chat_id": req.GetChatId(),
	}

	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin create telegram channel
	challengeID, err := a.service.BeginCreateTelegramChannel(
		ctx,
		channels.CreateTelegramChannelData{
			AccountID: *authCtx.AccountID,
			ChatID:    req.GetChatId(),
		},
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin create telegram channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginCreateTelegramChannelResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteCreateTelegramChannel completes the Telegram channel creation flow.
func (a *Adapter) CompleteCreateTelegramChannel(
	ctx context.Context,
	req *identityservicev1.CompleteCreateTelegramChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete create telegram channel
	if err := a.service.CompleteCreateTelegramChannel(
		ctx,
		req.GetChallengeId(),
	); err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete create telegram channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// BeginUpdateTelegramChannel starts the Telegram channel update flow.
func (a *Adapter) BeginUpdateTelegramChannel(
	ctx context.Context,
	req *identityservicev1.BeginUpdateTelegramChannelRequest,
) (*identityservicev1.BeginUpdateTelegramChannelResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"chat_id": req.GetChatId(),
	}

	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin update telegram channel
	challengeID, err := a.service.BeginUpdateTelegramChannel(
		ctx,
		channels.UpdateTelegramChannelData{
			AccountID: *authCtx.AccountID,
			ChatID:    req.GetChatId(),
		},
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin update telegram channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginUpdateTelegramChannelResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteUpdateTelegramChannel completes the Telegram channel update flow.
func (a *Adapter) CompleteUpdateTelegramChannel(
	ctx context.Context,
	req *identityservicev1.CompleteUpdateTelegramChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete update telegram channel
	if err := a.service.CompleteUpdateTelegramChannel(
		ctx,
		req.GetChallengeId(),
	); err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete update telegram channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// BeginDeleteTelegramChannel starts the Telegram channel deletion flow.
func (a *Adapter) BeginDeleteTelegramChannel(
	ctx context.Context,
	req *emptypb.Empty,
) (*identityservicev1.BeginDeleteTelegramChannelResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin delete telegram channel
	challengeID, err := a.service.BeginDeleteTelegramChannel(
		ctx,
		*authCtx.AccountID,
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  nil,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin delete telegram channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginDeleteTelegramChannelResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteDeleteTelegramChannel completes the Telegram channel deletion flow.
func (a *Adapter) CompleteDeleteTelegramChannel(
	ctx context.Context,
	req *identityservicev1.CompleteDeleteTelegramChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete delete telegram channel
	if err := a.service.CompleteDeleteTelegramChannel(
		ctx,
		req.GetChallengeId(),
	); err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete delete telegram channel: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}
