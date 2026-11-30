// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package passwords

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	auditclient "go.microcore.dev/audit-sdk/client"
	authcontext "go.microcore.dev/auth-sdk/context"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/passwords"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	// AdapterConfig provides passwords gRPC adapter configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     passwords.Passwords
		AuditClient auditclient.Client
	}

	// Adapter implements the passwords gRPC service.
	Adapter struct {
		identityservicev1.UnimplementedPasswordsServiceServer
		logger      *slog.Logger
		service     passwords.Passwords
		auditClient auditclient.Client
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.PasswordsServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// BeginChangePassword starts the password change flow for an authenticated account.
func (a *Adapter) BeginChangePassword(
	ctx context.Context,
	req *identityservicev1.BeginChangePasswordRequest,
) (*identityservicev1.BeginChangePasswordResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Create actor
	actor := &auditclient.Actor{
		Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
		ID:   strconv.FormatUint(*authCtx.AccountID, 10),
	}

	// Begin change password
	challengeID, err := a.service.BeginChangePassword(
		ctx,
		*authCtx.AccountID,
		req.GetCurrentPassword(),
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     actor,
				Metadata:  nil,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("begin change password: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginChangePasswordResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteChangePassword completes the password change flow using a verified challenge.
func (a *Adapter) CompleteChangePassword(
	ctx context.Context,
	req *identityservicev1.CompleteChangePasswordRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Get new password
	newPassword := ""
	if v := req.GetData(); v != nil {
		newPassword = v.GetNewPassword()
	}

	// Create actor
	var actor *auditclient.Actor

	// Complete change password
	account, err := a.service.CompleteChangePassword(
		ctx,
		req.GetChallengeId(),
		newPassword,
	)

	if account != nil {
		actor = &auditclient.Actor{
			Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			ID:   strconv.FormatUint(account.ID, 10),
		}
	}

	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     actor,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("complete change password: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	return &emptypb.Empty{}, nil
}

// RestoreUsernamePassword starts the password restoration flow using a username.
func (a *Adapter) RestoreUsernamePassword(
	ctx context.Context,
	req *identityservicev1.RestoreUsernamePasswordRequest,
) (*identityservicev1.RestoreUsernamePasswordResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"username": req.GetUsername(),
	}

	// Create actor
	var actor *auditclient.Actor

	// Restore username password
	account, challengeID, err := a.service.RestoreUsernamePassword(
		ctx,
		req.GetUsername(),
	)

	if account != nil {
		actor = &auditclient.Actor{
			Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			ID:   strconv.FormatUint(account.ID, 10),
		}
	}

	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     actor,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("restore username password: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.RestoreUsernamePasswordResponse{
		ChallengeId: challengeID,
	}, nil
}

// RestoreEmailPassword starts the password restoration flow using an email.
func (a *Adapter) RestoreEmailPassword(
	ctx context.Context,
	req *identityservicev1.RestoreEmailPasswordRequest,
) (*identityservicev1.RestoreEmailPasswordResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"email": req.GetEmail(),
	}

	// Create actor
	var actor *auditclient.Actor

	// Restore password by email
	account, challengeID, err := a.service.RestoreEmailPassword(
		ctx,
		req.GetEmail(),
	)

	if account != nil {
		actor = &auditclient.Actor{
			Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			ID:   strconv.FormatUint(account.ID, 10),
		}
	}

	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     actor,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("restore password by email: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.RestoreEmailPasswordResponse{
		ChallengeId: challengeID,
	}, nil
}
