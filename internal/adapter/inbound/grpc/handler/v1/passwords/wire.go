//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package passwords

import (
	"log/slog"

	"github.com/google/wire"
	auditclient "go.microcore.dev/audit-sdk/client"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/passwords"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	AuditClient auditclient.Client
	Service     passwords.Passwords
}

func Init(opts *Options) (identityservicev1.PasswordsServiceServer, error) {
	wire.Build(
		newLogger,
		newHandler,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/grpc/handler/v1/passwords")
}

func newHandler(
	opts *Options,
	logger *slog.Logger,
) identityservicev1.PasswordsServiceServer {
	return NewAdapter(
		&AdapterConfig{
			Logger:      logger,
			Service:     opts.Service,
			AuditClient: opts.AuditClient,
		},
	)
}
