// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signup

import (
	"context"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/signup"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	// AdapterConfig provides the signup gRPC adapter configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     signup.Signup
		AuditClient auditclient.Client
	}

	// Adapter handles signup gRPC requests.
	Adapter struct {
		identityservicev1.UnimplementedSignupServiceServer
		logger      *slog.Logger
		service     signup.Signup
		auditClient auditclient.Client
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.SignupServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// BeginSignup starts the signup challenge flow.
func (a *Adapter) BeginSignup(
	ctx context.Context,
	req *identityservicev1.BeginSignupRequest,
) (*identityservicev1.BeginSignupResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"username": req.GetUsername(),
	}

	// Get channel
	channel := signup.SignupChannel{}
	if email := req.GetEmail(); email != nil {
		channel.Email = &signup.SignupChannelEmail{
			Address: email.GetAddress(),
		}

		auditmd["channel_email_address"] = email.GetAddress()
	}

	// Begin signup
	challengeID, err := a.service.BeginSignup(
		ctx,
		signup.BeginSignupData{
			Username: req.GetUsername(),
			Password: req.GetPassword(),
			Channel:  channel,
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

		return nil, fmt.Errorf("begin signup: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginSignupResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteSignup completes a signup challenge.
func (a *Adapter) CompleteSignup(
	ctx context.Context,
	req *identityservicev1.CompleteSignupRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete signup
	if err := a.service.CompleteSignup(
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

		return nil, fmt.Errorf("complete signup: %w", err)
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
