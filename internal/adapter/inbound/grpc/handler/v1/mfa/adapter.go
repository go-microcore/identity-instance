// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package mfa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	authcontext "go.microcore.dev/auth-sdk/context"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/mfa"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	// AdapterConfig provides MFA gRPC adapter configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     mfa.MFA
		AuditClient auditclient.Client
	}

	// Adapter handles MFA gRPC requests.
	Adapter struct {
		identityservicev1.UnimplementedMFAServiceServer
		logger      *slog.Logger
		service     mfa.MFA
		auditClient auditclient.Client
	}
)

// NewAdapter creates a new MFA gRPC adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.MFAServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// BeginCreateAuthenticator starts the authenticator creation flow.
func (a *Adapter) BeginCreateAuthenticator(
	ctx context.Context,
	req *identityservicev1.BeginCreateAuthenticatorRequest,
) (*identityservicev1.BeginCreateAuthenticatorResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin create authenticator
	data, err := a.service.BeginCreateAuthenticator(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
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

		return nil, fmt.Errorf("begin create authenticator: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &identityservicev1.BeginCreateAuthenticatorResponse{
		Secret: data.Secret,
		Url:    data.URL,
	}, nil
}

// CompleteCreateAuthenticator completes the authenticator creation flow.
// CompleteCreateAuthenticator completes the authenticator creation flow.
func (a *Adapter) CompleteCreateAuthenticator(
	ctx context.Context,
	req *identityservicev1.CompleteCreateAuthenticatorRequest,
) (*emptypb.Empty, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Complete create authenticator
	if err := a.service.CompleteCreateAuthenticator(
		ctx,
		*authCtx.AccountID,
		req.GetCode(),
	); err != nil {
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

		return nil, fmt.Errorf("complete create authenticator: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// DeleteAuthenticator deletes the authenticator after verifying the account credentials.
// DeleteAuthenticator deletes the authenticator after verification.
func (a *Adapter) DeleteAuthenticator(
	ctx context.Context,
	req *identityservicev1.DeleteAuthenticatorRequest,
) (*emptypb.Empty, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Complete delete authenticator
	if err := a.service.DeleteAuthenticator(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
		req.GetCode(),
	); err != nil {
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

		return nil, fmt.Errorf("complete delete authenticator: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// BeginCreateEmail starts the email MFA creation flow.
func (a *Adapter) BeginCreateEmail(
	ctx context.Context,
	req *identityservicev1.BeginCreateEmailRequest,
) (*identityservicev1.BeginCreateEmailResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin create email
	challengeID, err := a.service.BeginCreateEmail(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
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

		return nil, fmt.Errorf("begin create email: %w", err)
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

	return &identityservicev1.BeginCreateEmailResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteCreateEmail completes the email MFA creation flow.
func (a *Adapter) CompleteCreateEmail(
	ctx context.Context,
	req *identityservicev1.CompleteCreateEmailRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete create email
	if err := a.service.CompleteCreateEmail(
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

		return nil, fmt.Errorf("complete create email: %w", err)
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

// BeginDeleteEmail starts the email MFA deletion flow.
func (a *Adapter) BeginDeleteEmail(
	ctx context.Context,
	req *identityservicev1.BeginDeleteEmailRequest,
) (*identityservicev1.BeginDeleteEmailResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin delete email
	challengeID, err := a.service.BeginDeleteEmail(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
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

		return nil, fmt.Errorf("begin delete email: %w", err)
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

	return &identityservicev1.BeginDeleteEmailResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteDeleteEmail completes the email MFA deletion flow.
func (a *Adapter) CompleteDeleteEmail(
	ctx context.Context,
	req *identityservicev1.CompleteDeleteEmailRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete delete email
	if err := a.service.CompleteDeleteEmail(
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

		return nil, fmt.Errorf("complete delete email: %w", err)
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

// BeginCreateTelegram starts the Telegram MFA creation flow.
func (a *Adapter) BeginCreateTelegram(
	ctx context.Context,
	req *identityservicev1.BeginCreateTelegramRequest,
) (*identityservicev1.BeginCreateTelegramResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin create telegram
	challengeID, err := a.service.BeginCreateTelegram(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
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

		return nil, fmt.Errorf("begin create telegram: %w", err)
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

	return &identityservicev1.BeginCreateTelegramResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteCreateTelegram completes the Telegram MFA creation flow.
func (a *Adapter) CompleteCreateTelegram(
	ctx context.Context,
	req *identityservicev1.CompleteCreateTelegramRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete create telegram
	if err := a.service.CompleteCreateTelegram(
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

		return nil, fmt.Errorf("complete create telegram: %w", err)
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

// BeginDeleteTelegram starts the Telegram MFA deletion flow.
func (a *Adapter) BeginDeleteTelegram(
	ctx context.Context,
	req *identityservicev1.BeginDeleteTelegramRequest,
) (*identityservicev1.BeginDeleteTelegramResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin delete telegram
	challengeID, err := a.service.BeginDeleteTelegram(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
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

		return nil, fmt.Errorf("begin delete telegram: %w", err)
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

	return &identityservicev1.BeginDeleteTelegramResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteDeleteTelegram completes the Telegram MFA deletion flow.
func (a *Adapter) CompleteDeleteTelegram(
	ctx context.Context,
	req *identityservicev1.CompleteDeleteTelegramRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete delete telegram
	if err := a.service.CompleteDeleteTelegram(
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

		return nil, fmt.Errorf("complete delete telegram: %w", err)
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
