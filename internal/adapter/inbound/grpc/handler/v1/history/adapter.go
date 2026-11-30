// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package history

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	authcontext "go.microcore.dev/auth-sdk/context"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/history"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// AdapterConfig provides history GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     history.History
		AuditClient auditclient.Client
	}

	// Adapter handles history gRPC requests.
	Adapter struct {
		identityservicev1.UnimplementedHistoryServiceServer
		logger      *slog.Logger
		service     history.History
		auditClient auditclient.Client
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.HistoryServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// GetHistory returns the account history.
func (a *Adapter) GetHistory(
	ctx context.Context,
	req *identityservicev1.GetHistoryRequest,
) (*identityservicev1.GetHistoryResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	const (
		paginationPage  = 1
		paginationLimit = 20
	)

	// Create pagination
	pagination := history.GetAccountHistoryPaginationData{
		Page:       paginationPage,
		Limit:      paginationLimit,
		SortBy:     "created",
		Descending: true,
	}
	if reqpag := req.GetPagination(); reqpag != nil {
		pagination.Page = reqpag.GetPage()
		pagination.Limit = reqpag.GetLimit()
		pagination.SortBy = reqpag.GetSortBy()
		pagination.Descending = reqpag.GetDescending()
	}

	// Get account history
	results, err := a.service.GetAccountHistory(
		ctx,
		*authCtx.AccountID,
		pagination,
	)
	if err != nil {
		return nil, fmt.Errorf("get account history: %w", err)
	}

	// Map res
	items := make([]*identityservicev1.History, len(results.Items))

	for i, log := range results.Items {
		h, err := a.mapHistory(&log)
		if err != nil {
			return nil, fmt.Errorf("map res: %w", err)
		}

		items[i] = h
	}

	return &identityservicev1.GetHistoryResponse{
		Items: items,
		Pagination: &identityservicev1.GetHistoryResponse_Pagination{
			Page:       results.Page,
			Limit:      results.Limit,
			SortBy:     results.SortBy,
			Descending: results.Descending,
			Total:      results.Total,
		},
	}, nil
}

func (a *Adapter) mapHistory(
	historydomain *domain.History,
) (*identityservicev1.History, error) {
	metadata, err := structpb.NewStruct(historydomain.Metadata)
	if err != nil {
		return nil, fmt.Errorf("map audit metadata: %w", err)
	}

	details, err := structpb.NewStruct(historydomain.Details)
	if err != nil {
		return nil, fmt.Errorf("map audit metadata: %w", err)
	}

	client, err := structpb.NewStruct(historydomain.Client)
	if err != nil {
		return nil, fmt.Errorf("map audit metadata: %w", err)
	}

	return &identityservicev1.History{
		Id:        historydomain.ID.String(),
		Created:   timestamppb.New(historydomain.Created),
		Service:   historydomain.Service,
		Namespace: historydomain.Namespace,
		Resource:  historydomain.Resource,
		Action:    historydomain.Action,
		Metadata:  metadata,
		Status:    identityservicev1.History_Status(identityservicev1.History_Status_value[string(historydomain.Status)]),
		Details:   details,
		Client:    client,
	}, nil
}
