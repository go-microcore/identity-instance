// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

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
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/signin"
	"go.microcore.dev/runtime/transport/grpc/server"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	// AdapterConfig provides sign-in gRPC adapter configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     signin.Signin
		AuditClient auditclient.Client
	}

	// Adapter handles sign-in gRPC requests.
	Adapter struct {
		identityservicev1.UnimplementedSigninServiceServer
		logger      *slog.Logger
		service     signin.Signin
		auditClient auditclient.Client
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.SigninServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// PasswordSignin authenticates an account with a password.
func (a *Adapter) PasswordSignin(
	ctx context.Context,
	req *identityservicev1.PasswordSigninRequest,
) (*identityservicev1.SigninResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"username": req.GetUsername(),
		"device":   req.GetDevice(),
	}

	// Password signin
	res, account, err := a.service.PasswordSignin(
		ctx,
		signin.PasswordSigninData{
			Username: req.GetUsername(),
			Password: req.GetPassword(),
			Device:   req.GetDevice(),
			Metadata: a.getMetadata(ctx),
		},
	)

	var actor *auditclient.Actor

	if account != 0 {
		actor = &auditclient.Actor{
			Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			ID:   strconv.FormatUint(account, 10),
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

		return nil, fmt.Errorf("password signin: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"mfa_required": res.MFA.Required,
			},
		},
	)

	return a.mapSigninResult(res), nil
}

// BeginEmailSignin starts an email sign-in challenge.
func (a *Adapter) BeginEmailSignin(
	ctx context.Context,
	req *identityservicev1.BeginEmailSigninRequest,
) (*identityservicev1.BeginEmailSigninResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"email":  req.GetEmail(),
		"device": req.GetDevice(),
	}

	// Begin email signin
	challengeID, account, err := a.service.BeginEmailSignin(
		ctx,
		signin.EmailSigninData{
			Email:    req.GetEmail(),
			Device:   req.GetDevice(),
			Metadata: a.getMetadata(ctx),
		},
	)

	var actor *auditclient.Actor

	if account != 0 {
		actor = &auditclient.Actor{
			Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			ID:   strconv.FormatUint(account, 10),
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

		return nil, fmt.Errorf("begin email signin: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"challenge_id": challengeID,
			},
		},
	)

	return &identityservicev1.BeginEmailSigninResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteEmailSignin completes an email sign-in challenge.
func (a *Adapter) CompleteEmailSignin(
	ctx context.Context,
	req *identityservicev1.CompleteEmailSigninRequest,
) (*identityservicev1.SigninResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete email signin
	res, account, err := a.service.CompleteEmailSignin(
		ctx,
		req.GetChallengeId(),
	)

	var actor *auditclient.Actor

	if account != 0 {
		actor = &auditclient.Actor{
			Type: auditservicev1.Log_Actor_LOG_ACTOR_TYPE_ACCOUNT,
			ID:   strconv.FormatUint(account, 10),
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

		return nil, fmt.Errorf("complete email signin: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     actor,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"mfa_required": res.MFA.Required,
			},
		},
	)

	return a.mapSigninResult(res), nil
}

// CompleteAuthenticatorMFA completes authenticator MFA sign-in.
func (a *Adapter) CompleteAuthenticatorMFA(
	ctx context.Context,
	req *identityservicev1.CompleteAuthenticatorMFARequest,
) (*identityservicev1.SigninResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Complete authenticator mfa
	res, err := a.service.CompleteAuthenticatorMFA(
		ctx,
		signin.AuthenticatorMFAData{
			AccountID: *authCtx.AccountID,
			Device:    *authCtx.Device,
			Code:      req.GetCode(),
			Metadata:  a.getMetadata(ctx),
		},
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

		return nil, fmt.Errorf("complete authenticator mfa: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  nil,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"mfa_required": res.MFA.Required,
			},
		},
	)

	return a.mapSigninResult(res), nil
}

// BeginEmailMFA starts email MFA sign-in.
func (a *Adapter) BeginEmailMFA(
	ctx context.Context,
	req *emptypb.Empty,
) (*identityservicev1.BeginEmailMFAResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin email mfa
	challengeID, err := a.service.BeginEmailMFA(
		ctx,
		signin.EmailMFAData{
			AccountID: *authCtx.AccountID,
			Device:    *authCtx.Device,
			Metadata:  a.getMetadata(ctx),
		},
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

		return nil, fmt.Errorf("begin email mfa: %w", err)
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

	return &identityservicev1.BeginEmailMFAResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteEmailMFA completes email MFA sign-in.
func (a *Adapter) CompleteEmailMFA(
	ctx context.Context,
	req *identityservicev1.CompleteEmailMFARequest,
) (*identityservicev1.SigninResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete email mfa
	res, err := a.service.CompleteEmailMFA(
		ctx,
		req.GetChallengeId(),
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

		return nil, fmt.Errorf("complete email mfa: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"mfa_required": res.MFA.Required,
			},
		},
	)

	return a.mapSigninResult(res), nil
}

// BeginTelegramMFA starts Telegram MFA sign-in.
func (a *Adapter) BeginTelegramMFA(
	ctx context.Context,
	req *emptypb.Empty,
) (*identityservicev1.BeginTelegramMFAResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Begin telegram mfa
	challengeID, err := a.service.BeginTelegramMFA(
		ctx,
		signin.TelegramMFAData{
			AccountID: *authCtx.AccountID,
			Device:    *authCtx.Device,
			Metadata:  a.getMetadata(ctx),
		},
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

		return nil, fmt.Errorf("begin telegram mfa: %w", err)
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

	return &identityservicev1.BeginTelegramMFAResponse{
		ChallengeId: challengeID,
	}, nil
}

// CompleteTelegramMFA completes Telegram MFA sign-in.
func (a *Adapter) CompleteTelegramMFA(
	ctx context.Context,
	req *identityservicev1.CompleteTelegramMFARequest,
) (*identityservicev1.SigninResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"challenge_id": req.GetChallengeId(),
	}

	// Complete telegram mfa
	res, err := a.service.CompleteTelegramMFA(
		ctx,
		req.GetChallengeId(),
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

		return nil, fmt.Errorf("complete telegram mfa: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"mfa_required": res.MFA.Required,
			},
		},
	)

	return a.mapSigninResult(res), nil
}

func (a *Adapter) mapSigninResult(
	result *signin.SigninResult,
) *identityservicev1.SigninResponse {
	// Set mfa methods
	methods := make([]identityservicev1.AccountMFAMethod, len(result.MFA.Methods))
	for i := range result.MFA.Methods {
		methods[i] = identityservicev1.AccountMFAMethod(
			identityservicev1.AccountMFAMethod_value[string(result.MFA.Methods[i])],
		)
	}

	return &identityservicev1.SigninResponse{
		Tokens: &identityservicev1.SigninResponse_Tokens{
			Access:  result.Tokens.Access,
			Refresh: result.Tokens.Refresh,
		},
		Mfa: &identityservicev1.SigninResponse_MFA{
			Required: result.MFA.Required,
			Methods:  methods,
		},
	}
}

func (a *Adapter) getMetadata(
	ctx context.Context,
) domain.AccountAuthMetadata {
	md := domain.AccountAuthMetadata{}
	if v, ok := server.GetClientInfo(ctx); ok {
		md = domain.AccountAuthMetadata(*v)
	}

	return md
}
