//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package signin

import (
	"log/slog"

	"github.com/google/wire"
	auditclient "go.microcore.dev/audit-sdk/client"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/signin"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	AuditClient auditclient.Client
	Service     signin.Signin
}

func Init(opts *Options) (identityservicev1.SigninServiceServer, error) {
	wire.Build(
		newLogger,
		newHandler,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/grpc/handler/v1/signin")
}

func newHandler(
	opts *Options,
	logger *slog.Logger,
) identityservicev1.SigninServiceServer {
	return NewAdapter(
		&AdapterConfig{
			Logger:      logger,
			Service:     opts.Service,
			AuditClient: opts.AuditClient,
		},
	)
}
