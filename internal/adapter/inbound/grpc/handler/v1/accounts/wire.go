//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"log/slog"

	"github.com/google/wire"
	auditclient "go.microcore.dev/audit-sdk/client"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	"go.microcore.dev/identity-service/pkg/port/inbound/history"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	AuditClient     auditclient.Client
	AccountsService accounts.Accounts
	HistoryService  history.History
}

func Init(opts *Options) (identityservicev1.AccountsServiceServer, error) {
	wire.Build(
		newLogger,
		newHandler,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/grpc/handler/v1/accounts")
}

func newHandler(
	opts *Options,
	logger *slog.Logger,
) identityservicev1.AccountsServiceServer {
	return NewAdapter(
		&AdapterConfig{
			Logger:          logger,
			AccountsService: opts.AccountsService,
			HistoryService:  opts.HistoryService,
			AuditClient:     opts.AuditClient,
		},
	)
}
