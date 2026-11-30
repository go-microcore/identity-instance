// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package accounts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	authcontext "go.microcore.dev/auth-sdk/context"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	"go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	"go.microcore.dev/identity-service/pkg/port/inbound/history"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// AdapterConfig provides accounts GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		AccountsService accounts.Accounts
		HistoryService  history.History
		AuditClient     auditclient.Client
	}

	// Adapter handles accounts gRPC requests.
	Adapter struct {
		identityservicev1.UnimplementedAccountsServiceServer
		logger          *slog.Logger
		accountsService accounts.Accounts
		historyService  history.History
		auditClient     auditclient.Client
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) identityservicev1.AccountsServiceServer {
	return &Adapter{
		logger:          config.Logger,
		accountsService: config.AccountsService,
		historyService:  config.HistoryService,
		auditClient:     config.AuditClient,
	}
}

// GetAccount returns the authenticated account profile.
func (a *Adapter) GetAccount(
	ctx context.Context,
	req *emptypb.Empty,
) (*identityservicev1.GetAccountResponse, error) {
	// Get auth ctx
	authCtx, ok := authcontext.GetContext(ctx)
	if !ok {
		return nil, errors.New("get auth context")
	}

	// Get account
	account, err := a.accountsService.GetAccount(
		ctx,
		*authCtx.AccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// Replace secrets on verified status
	if account.MFA.Authenticator != nil &&
		account.MFA.Authenticator.Status == domain.AccountAuthenticatorMFAStatusVerified {
		account.MFA.Authenticator.Secret = ""
		account.MFA.Authenticator.URL = ""
	}

	return &identityservicev1.GetAccountResponse{
		Account: a.mapAccount(account),
	}, nil
}

// GetAccountHistory returns the account history.
func (a *Adapter) GetAccountHistory(
	ctx context.Context,
	req *identityservicev1.GetAccountHistoryRequest,
) (*identityservicev1.GetAccountHistoryResponse, error) {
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
	results, err := a.historyService.GetAccountHistory(
		ctx,
		req.GetId(),
		pagination,
	)
	if err != nil {
		return nil, fmt.Errorf("get account history: %w", err)
	}

	// Map res
	items := make([]*identityservicev1.AccountHistory, len(results.Items))

	for i, log := range results.Items {
		h, err := a.mapHistory(&log)
		if err != nil {
			return nil, fmt.Errorf("map res: %w", err)
		}

		items[i] = h
	}

	return &identityservicev1.GetAccountHistoryResponse{
		Items: items,
		Pagination: &identityservicev1.GetAccountHistoryResponse_Pagination{
			Page:       results.Page,
			Limit:      results.Limit,
			SortBy:     results.SortBy,
			Descending: results.Descending,
			Total:      results.Total,
		},
	}, nil
}

// CreateAccount creates a new account from the request data.
func (a *Adapter) CreateAccount(
	ctx context.Context,
	req *identityservicev1.CreateAccountRequest,
) (*identityservicev1.CreateAccountResponse, error) {
	status := domain.AccountStatus(identityservicev1.AccountStatus_name[int32(req.GetStatus())])

	// Create audit metadata
	auditmd := map[string]any{
		"username": req.GetUsername(),
		"roles": func() []any {
			v := req.GetRoles()

			r := make([]any, len(v))
			for i, value := range v {
				r[i] = value
			}

			return r
		}(),
		"status":    string(status),
		"is_system": req.GetIsSystem(),
	}

	// Get channels
	channels := accounts.AccountChannels{}
	if email := req.GetEmail(); email != "" {
		channels.Email = &accounts.AccountChannelsEmail{
			Address: email,
		}

		auditmd["channel_email_address"] = email
	}

	// Create account
	account, err := a.accountsService.CreateAccount(
		ctx,
		accounts.CreateAccountData{
			Username: req.GetUsername(),
			Password: req.GetPassword(),
			Roles:    req.GetRoles(),
			Status:   status,
			IsSystem: req.GetIsSystem(),
			Channels: channels,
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

		return nil, fmt.Errorf("create account: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"id": account.ID,
			},
		},
	)

	return &identityservicev1.CreateAccountResponse{
		Account: a.mapAccount(account),
	}, nil
}

// UpdateAccount updates an account by ID.
func (a *Adapter) UpdateAccount(
	ctx context.Context,
	req *identityservicev1.UpdateAccountRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	var data accounts.UpdateAccountData
	if reqdata := req.GetData(); reqdata != nil {
		data.Username = reqdata.Username

		data.Roles = reqdata.GetRoles()
		if reqdata.Status != nil {
			data.Status = new(domain.AccountStatus(identityservicev1.AccountStatus_name[int32(reqdata.GetStatus())]))
		}

		data.IsSystem = reqdata.IsSystem
	}

	if data.Username != nil {
		auditmd["username"] = *data.Username
	}

	if len(data.Roles) > 0 {
		auditmd["roles"] = func() []any {
			v := data.Roles

			r := make([]any, len(v))
			for i, value := range v {
				r[i] = value
			}

			return r
		}()
	}

	if data.Status != nil {
		auditmd["status"] = string(*data.Status)
	}

	if data.IsSystem != nil {
		auditmd["is_system"] = *data.IsSystem
	}

	// Update account
	if err := a.accountsService.UpdateAccount(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("update account: %w", err)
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

// SearchAccounts returns accounts matching the provided filters.
func (a *Adapter) SearchAccounts(
	ctx context.Context,
	req *identityservicev1.SearchAccountsRequest,
) (*identityservicev1.SearchAccountsResponse, error) {
	// Get status
	status := req.GetStatus()

	accountStatus := make([]domain.AccountStatus, len(status))
	for i := range status {
		accountStatus[i] = domain.AccountStatus(identityservicev1.AccountStatus_name[int32(status[i])])
	}

	const (
		paginationPage  = 1
		paginationLimit = 20
	)

	// Create pagination
	pagination := accounts.SearchAccountsPaginationData{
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

	// Serach accounts
	results, err := a.accountsService.SearchAccounts(
		ctx,
		accounts.SearchAccountsData{
			Filter: accounts.SearchAccountsFilterData{
				ID:       req.GetId(),
				Username: req.GetUsername(),
				Roles:    req.GetRoles(),
				Status:   accountStatus,
				IsSystem: req.IsSystem,
			},
			Pagination: pagination,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search accounts: %w", err)
	}

	// Make res
	items := make([]*identityservicev1.Account, len(results.Items))
	for i, item := range results.Items {
		items[i] = a.mapAccount(&item)
	}

	return &identityservicev1.SearchAccountsResponse{
		Items: items,
		Pagination: &identityservicev1.SearchAccountsResponse_Pagination{
			Page:       results.Page,
			Limit:      results.Limit,
			SortBy:     results.SortBy,
			Descending: results.Descending,
			Total:      results.Total,
		},
	}, nil
}

// DeleteAccount deletes an account by ID.
func (a *Adapter) DeleteAccount(
	ctx context.Context,
	req *identityservicev1.DeleteAccountRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete account
	if err := a.accountsService.DeleteAccount(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete account: %w", err)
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

// SetAccountPassword updates the password for an account.
func (a *Adapter) SetAccountPassword(
	ctx context.Context,
	req *identityservicev1.SetAccountPasswordRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get password
	password := ""
	if v := req.GetData(); v != nil {
		password = v.GetPassword()
	}

	// Set account password
	if err := a.accountsService.SetAccountPassword(
		ctx,
		req.GetId(),
		password,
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

		return nil, fmt.Errorf("set account password: %w", err)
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

// NotifyAccount sends a notification to an account.
func (a *Adapter) NotifyAccount(
	ctx context.Context,
	req *identityservicev1.NotifyAccountRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	data := accounts.NotifyAccountData{}
	if v := req.GetData(); v != nil {
		data = accounts.NotifyAccountData{
			TemplateID: v.GetTemplateId(),
			Variables:  v.GetVariables().AsMap(),
			Scheduled:  v.GetScheduled().AsTime(),
		}

		auditmd["template_id"] = data.TemplateID
		auditmd["scheduled"] = data.Scheduled.String()
	}

	// Notify account
	if err := a.accountsService.NotifyAccount(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("notify account: %w", err)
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

// CreateEmailChannel creates an email channel for the authenticated account.
func (a *Adapter) CreateEmailChannel(
	ctx context.Context,
	req *identityservicev1.CreateEmailChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	data := accounts.CreateEmailChannelData{}
	if v := req.GetData(); v != nil {
		data = accounts.CreateEmailChannelData{
			Address: v.GetAddress(),
		}

		auditmd["address"] = data.Address
	}

	// Create account email channel
	if err := a.accountsService.CreateEmailChannel(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("create account email channel: %w", err)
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

// UpdateEmailChannel updates an email channel for the authenticated account.
func (a *Adapter) UpdateEmailChannel(
	ctx context.Context,
	req *identityservicev1.UpdateEmailChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	var data accounts.UpdateEmailChannelData
	if req.GetData() != nil {
		data.Address = req.GetData().Address
	}

	if data.Address != nil {
		auditmd["address"] = *data.Address
	}

	// Update account email channel
	if err := a.accountsService.UpdateEmailChannel(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("update account email channel: %w", err)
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

// DeleteEmailChannel deletes an email channel for the authenticated account.
func (a *Adapter) DeleteEmailChannel(
	ctx context.Context,
	req *identityservicev1.DeleteEmailChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete account email channel
	if err := a.accountsService.DeleteEmailChannel(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete account email channel: %w", err)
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

// CreateTelegramChannel creates a Telegram channel for the authenticated account.
func (a *Adapter) CreateTelegramChannel(
	ctx context.Context,
	req *identityservicev1.CreateTelegramChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	data := accounts.CreateTelegramChannelData{}
	if v := req.GetData(); v != nil {
		data = accounts.CreateTelegramChannelData{
			ChatID: v.GetChatId(),
		}

		auditmd["срфе_шв"] = data.ChatID
	}

	// Create account telegram channel
	if err := a.accountsService.CreateTelegramChannel(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("create account telegram channel: %w", err)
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

// UpdateTelegramChannel updates a Telegram channel for the authenticated account.
func (a *Adapter) UpdateTelegramChannel(
	ctx context.Context,
	req *identityservicev1.UpdateTelegramChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	var data accounts.UpdateTelegramChannelData
	if req.GetData() != nil {
		data.ChatID = req.GetData().ChatId
	}

	if data.ChatID != nil {
		auditmd["chat_id"] = *data.ChatID
	}

	// Update account telegram channel
	if err := a.accountsService.UpdateTelegramChannel(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("update account telegram channel: %w", err)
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

// DeleteTelegramChannel deletes a Telegram channel for the authenticated account.
func (a *Adapter) DeleteTelegramChannel(
	ctx context.Context,
	req *identityservicev1.DeleteTelegramChannelRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete account telegram channel
	if err := a.accountsService.DeleteTelegramChannel(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete account telegram channel: %w", err)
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

// CreateMFAAuthenticator creates an authenticator MFA configuration.
func (a *Adapter) CreateMFAAuthenticator(
	ctx context.Context,
	req *identityservicev1.CreateMFAAuthenticatorRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	data := accounts.CreateMFAAuthenticatorData{}
	if v := req.GetData(); v != nil {
		data = accounts.CreateMFAAuthenticatorData{
			Secret: v.GetSecret(),
			Status: domain.AccountMFAAuthenticatorStatus(
				identityservicev1.AccountMFAAuthenticatorStatus_name[int32(v.GetStatus())],
			),
		}
	}

	auditmd["status"] = string(data.Status)

	// Create account authenticator mfa
	if err := a.accountsService.CreateMFAAuthenticator(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("create account authenticator mfa: %w", err)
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

// UpdateMFAAuthenticator updates an authenticator MFA configuration.
func (a *Adapter) UpdateMFAAuthenticator(
	ctx context.Context,
	req *identityservicev1.UpdateMFAAuthenticatorRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Get data
	var data accounts.UpdateMFAAuthenticatorData
	if reqdata := req.GetData(); reqdata != nil {
		data.Secret = req.GetData().Secret
		if reqdata.Status != nil {
			data.Status = new(domain.AccountMFAAuthenticatorStatus(
				identityservicev1.AccountMFAAuthenticatorStatus_name[int32(req.GetData().GetStatus())],
			))
		}
	}

	auditmd["status"] = string(*data.Status)

	// Update account authenticator mfa
	if err := a.accountsService.UpdateMFAAuthenticator(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("update account authenticator mfa: %w", err)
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

// DeleteMFAAuthenticator deletes an authenticator MFA configuration.
func (a *Adapter) DeleteMFAAuthenticator(
	ctx context.Context,
	req *identityservicev1.DeleteMFAAuthenticatorRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete account authenticator mfa
	if err := a.accountsService.DeleteMFAAuthenticator(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete account authenticator mfa: %w", err)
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

// CreateMFAEmail creates an email MFA configuration.
func (a *Adapter) CreateMFAEmail(
	ctx context.Context,
	req *identityservicev1.CreateMFAEmailRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Create account email mfa
	if err := a.accountsService.CreateMFAEmail(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("create account email mfa: %w", err)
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

// DeleteMFAEmail deletes an email MFA configuration.
func (a *Adapter) DeleteMFAEmail(
	ctx context.Context,
	req *identityservicev1.DeleteMFAEmailRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete account email mfa
	if err := a.accountsService.DeleteMFAEmail(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete account email mfa: %w", err)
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

// CreateMFATelegram creates a Telegram MFA configuration.
func (a *Adapter) CreateMFATelegram(
	ctx context.Context,
	req *identityservicev1.CreateMFATelegramRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Create account telegram mfa
	if err := a.accountsService.CreateMFATelegram(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("create account telegram mfa: %w", err)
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

// DeleteMFATelegram deletes a Telegram MFA configuration.
func (a *Adapter) DeleteMFATelegram(
	ctx context.Context,
	req *identityservicev1.DeleteMFATelegramRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete account telegram mfa
	if err := a.accountsService.DeleteMFATelegram(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete account telegram mfa: %w", err)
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

func (a *Adapter) mapAccount(
	account *domain.Account,
) *identityservicev1.Account {
	// Set account channels
	accountChannels := &identityservicev1.Account_Channels{}

	if account.Channels.Email != nil {
		accountChannels.Email = &identityservicev1.Account_Channels_Email{
			Address: account.Channels.Email.Address,
		}
	}

	if account.Channels.Telegram != nil {
		accountChannels.Telegram = &identityservicev1.Account_Channels_Telegram{
			ChatId: account.Channels.Telegram.ChatID,
		}
	}

	// Set account MFA
	accountMFA := &identityservicev1.Account_MFA{}

	if account.MFA.Authenticator != nil {
		accountMFA.Authenticator = &identityservicev1.Account_MFA_Authenticator{
			Secret: account.MFA.Authenticator.Secret,
			Url:    account.MFA.Authenticator.URL,
			Status: identityservicev1.AccountMFAAuthenticatorStatus(
				identityservicev1.AccountMFAAuthenticatorStatus_value[string(account.MFA.Authenticator.Status)],
			),
		}
	}

	if account.MFA.Email != nil {
		accountMFA.Email = &identityservicev1.Account_MFA_Email{
			Address: account.MFA.Email.Address,
		}
	}

	if account.MFA.Telegram != nil {
		accountMFA.Telegram = &identityservicev1.Account_MFA_Telegram{
			ChatId: account.MFA.Telegram.ChatID,
		}
	}

	res := &identityservicev1.Account{
		Id:       account.ID,
		Username: account.Username,
		Roles:    account.Roles,
		Status:   identityservicev1.AccountStatus(identityservicev1.AccountStatus_value[string(account.Status)]),
		IsSystem: account.IsSystem,
		Channels: accountChannels,
		Mfa:      accountMFA,
		Updated:  timestamppb.New(account.Updated),
		Created:  timestamppb.New(account.Created),
	}

	return res
}

func (a *Adapter) mapHistory(
	historydomain *domain.History,
) (*identityservicev1.AccountHistory, error) {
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

	return &identityservicev1.AccountHistory{
		Id:        historydomain.ID.String(),
		Created:   timestamppb.New(historydomain.Created),
		Service:   historydomain.Service,
		Namespace: historydomain.Namespace,
		Resource:  historydomain.Resource,
		Action:    historydomain.Action,
		Metadata:  metadata,
		Status: identityservicev1.AccountHistory_Status(
			identityservicev1.AccountHistory_Status_value[string(historydomain.Status)],
		),
		Details: details,
		Client:  client,
	}, nil
}
