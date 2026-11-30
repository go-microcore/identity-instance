//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package seed

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/wire"
	authservicev1 "go.microcore.dev/auth-contract/gen/microcore/auth/service/v1"
	authsdkpoliciesp "go.microcore.dev/auth-sdk/policies"
	authservicepoliciesp "go.microcore.dev/auth-service/pkg/port/inbound/policies"
	authservicepoliciess "go.microcore.dev/auth-service/pkg/services/policies"
	accountsnotifymessoa "go.microcore.dev/identity-service/pkg/adapter/outbound/accounts/notifications/messaging"
	accountsrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/accounts/repository/postgres"
	channelsemailrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/email/repository/postgres"
	channelstelegramrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/telegram/repository/postgres"
	credpasshashbcryptoa "go.microcore.dev/identity-service/pkg/adapter/outbound/credentials/passwords/hashing/bcrypt"
	credpassrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/credentials/passwords/repository/postgres"
	mfaauthrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/authenticator/repository/postgres"
	mfaemailrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/email/repository/postgres"
	mfatelegramrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/telegram/repository/postgres"
	accountsip "go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	accountsnotifyop "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepoop "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepoop "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepoop "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credentialspasshashop "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credentialspassrepoop "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthrepoop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/repository"
	mfaemailrepoop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/email/repository"
	mfatelegramrepoop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/telegram/repository"
	accountss "go.microcore.dev/identity-service/pkg/services/accounts"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/runtime/db/postgres"
	postgresclient "go.microcore.dev/runtime/db/postgres/client"
	"go.microcore.dev/runtime/db/redis"
	redisclient "go.microcore.dev/runtime/db/redis/client"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
	kafkapub "go.microcore.dev/runtime/messaging/publisher/kafka"
	natspub "go.microcore.dev/runtime/messaging/publisher/nats"
	redispub "go.microcore.dev/runtime/messaging/publisher/redis"
	"go.microcore.dev/runtime/telemetry"
	grpcclient "go.microcore.dev/runtime/transport/grpc/client"
	grpcclientcore "go.microcore.dev/runtime/transport/grpc/client/core"
	"google.golang.org/grpc/credentials/insecure"
)

type (
	authServiceGRPCClientManager struct {
		grpcclient.Manager
	}

	notificationServiceGRPCClientManager struct {
		grpcclient.Manager
	}
)

func Init(ctx context.Context, opts *Options) (*Seed, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newTelemetryManager,
		newPostgresManager,
		newMessagingManager,
		// Auth
		newAuthServicePolicies,
		newAuthSDKPolicies,
		// GRPC clients
		newAuthServiceGRPCClientManager,
		newNotificationServiceGRPCClientManager,
		// Outbound adapter
		newAccountsRepositoryOutboundAdapter,
		newAccountsNotificationsOutboundAdapter,
		newChannelsEmailRepositoryOutboundAdapter,
		newChannelsTelegramRepositoryOutboundAdapter,
		newCredentialsPasswordsRepositoryOutboundAdapter,
		newCredentialsPasswordsHashingOutboundAdapter,
		newMFAAuthenticatorRepositoryOutboundAdapter,
		newMFAEmailRepositoryOutboundAdapter,
		newMFATelegramRepositoryOutboundAdapter,
		// Service
		newAccountsService,

		newSeed,
	)
	return nil, nil
}

func newLogger(
	cfg *Config,
) *slog.Logger {
	return log.New(cfg.Service.Name)
}

func newTelemetryManager(
	ctx context.Context,
	cfg *Config,
) (telemetry.Manager, error) {
	if cfg.Telemetry.Enabled {
		manager, err := telemetry.NewDefaultInsecureOtlpGrpc(
			ctx,
			cfg.Telemetry.Server,
			cfg.Service.Name,
		)
		if err != nil {
			return nil, fmt.Errorf("init telemetry manager: %w", err)
		}
		return manager, nil
	}
	return nil, nil
}

func newPostgresManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (postgres.Manager, error) {
	manager, err := postgres.New(
		postgres.WithClientOptions(
			postgresclient.WithPostgresDSN(
				fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
					cfg.Postgres.Host,
					cfg.Postgres.Port,
					cfg.Postgres.User,
					cfg.Postgres.Password,
					cfg.Postgres.DB,
					cfg.Postgres.SSL,
				),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("init postgres manager: %w", err)
	}
	if cfg.Telemetry.Enabled {
		if err := manager.SetTelemetryManager(telemetryManager); err != nil {
			return nil, fmt.Errorf("init postgres manager: set telemetry manager: %w", err)
		}
	}
	return manager, nil
}

func newMessagingManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (messaging.Manager, error) {
	var (
		publisher message.Publisher
		err       error
	)

	switch cfg.Messaging.Transport {
	case "kafka":
		publisher, err = kafkapub.New(
			kafkapub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka publisher: %w", err)
		}
	case "nats":
		publisher, err = natspub.New(
			natspub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats publisher: %w", err)
		}
	case "redis":
		manager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)
		if cfg.Telemetry.Enabled {
			if err := manager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging redis manager: set telemetry manager: %w", err)
			}
		}

		publisher, err = redispub.New(
			redispub.WithClient(
				manager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis publisher: %w", err)
		}
	default:
		return nil, fmt.Errorf("messaging transport not implemented: %s", cfg.Messaging.Transport)
	}

	manager, err := messaging.New(
		messaging.WithPublisher(publisher),
	)
	if err != nil {
		return nil, fmt.Errorf("init messaging manager: %w", err)
	}

	return manager, nil
}

// Auth

func newAuthServicePolicies() (authservicepoliciesp.Policies, error) {
	adapter, err := authservicepoliciess.Init(
		&authservicepoliciess.Options{
			Repository:       nil,
			Projection:       nil,
			Sync:             nil,
			MessagingManager: nil,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth service policies service: %w", err)
	}
	return adapter, nil
}

func newAuthSDKPolicies(
	service authservicepoliciesp.Policies,
) (authsdkpoliciesp.Policies, error) {
	policies, err := authsdkpoliciesp.Init(
		&authsdkpoliciesp.Options{
			Service: service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth sdk policies: %w", err)
	}
	return policies, nil
}

func newAuthServiceGRPCClientManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (*authServiceGRPCClientManager, error) {
	manager, err := grpcclient.New(
		cfg.Auth.ServiceServer,
		grpcclient.WithCoreOptions(
			grpcclientcore.WithTransportCredentials(insecure.NewCredentials()),
			grpcclientcore.WithChainUnaryInterceptor(
				grpcclient.UnaryTelemetryInterceptor(telemetryManager),
			),
			grpcclientcore.WithChainStreamInterceptor(
				grpcclient.StreamTelemetryInterceptor(telemetryManager),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("new auth service grpc client manager: %w", err)
	}

	return &authServiceGRPCClientManager{manager}, nil
}

func newNotificationServiceGRPCClientManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (*notificationServiceGRPCClientManager, error) {
	manager, err := grpcclient.New(
		cfg.Notification.Service.Server,
		grpcclient.WithCoreOptions(
			grpcclientcore.WithTransportCredentials(insecure.NewCredentials()),
			grpcclientcore.WithChainUnaryInterceptor(
				grpcclient.UnaryTelemetryInterceptor(telemetryManager),
			),
			grpcclientcore.WithChainStreamInterceptor(
				grpcclient.StreamTelemetryInterceptor(telemetryManager),
			),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("new notification service grpc client manager: %w", err)
	}

	return &notificationServiceGRPCClientManager{manager}, nil
}

// Outbound adapter

func newAccountsRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (accountsrepoop.Repository, error) {
	adapter, err := accountsrepopostgresoa.Init(
		&accountsrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init accounts repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newAccountsNotificationsOutboundAdapter(
	cfg *Config,
	messagingManager messaging.Manager,
) (accountsnotifyop.Notifications, error) {
	adapter, err := accountsnotifymessoa.Init(
		&accountsnotifymessoa.Options{
			Messaging:    messagingManager,
			ServiceToken: cfg.Admin.Token,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init accounts notifications outbound adapter: %w", err)
	}
	return adapter, nil
}

func newChannelsEmailRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (channelsemailrepoop.Repository, error) {
	adapter, err := channelsemailrepopostgresoa.Init(
		&channelsemailrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init channels email repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newChannelsTelegramRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (channelstelegramrepoop.Repository, error) {
	adapter, err := channelstelegramrepopostgresoa.Init(
		&channelstelegramrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init channels telegram repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newCredentialsPasswordsRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (credentialspassrepoop.Repository, error) {
	adapter, err := credpassrepopostgresoa.Init(
		&credpassrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init credentials passwords repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newCredentialsPasswordsHashingOutboundAdapter() (credentialspasshashop.Hashing, error) {
	adapter, err := credpasshashbcryptoa.Init()
	if err != nil {
		return nil, fmt.Errorf("init credentials passwords hashing outbound adapter: %w", err)
	}
	return adapter, nil
}

func newMFAAuthenticatorRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (mfaauthrepoop.Repository, error) {
	adapter, err := mfaauthrepopostgresoa.Init(
		&mfaauthrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init mfa authenticator repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newMFAEmailRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (mfaemailrepoop.Repository, error) {
	adapter, err := mfaemailrepopostgresoa.Init(
		&mfaemailrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init mfa email repository outbound adapter: %w", err)
	}
	return adapter, nil
}

func newMFATelegramRepositoryOutboundAdapter(
	postgresManager postgres.Manager,
) (mfatelegramrepoop.Repository, error) {
	adapter, err := mfatelegramrepopostgresoa.Init(
		&mfatelegramrepopostgresoa.Options{
			PostgresManager: postgresManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init mfa telegram repository outbound adapter: %w", err)
	}
	return adapter, nil
}

// Service

func newAccountsService(
	cfg *Config,
	accountsRepository accountsrepoop.Repository,
	accountsNotifications accountsnotifyop.Notifications,
	credentialPasswordsHashing credentialspasshashop.Hashing,
	credentialPasswordsRepository credentialspassrepoop.Repository,
	channelsEmailRepository channelsemailrepoop.Repository,
	channelsTelegramRepository channelstelegramrepoop.Repository,
	mfaAuthenticatorRepository mfaauthrepoop.Repository,
	mfaEmailRepository mfaemailrepoop.Repository,
	mfaTelegramRepository mfatelegramrepoop.Repository,
) (accountsip.Accounts, error) {
	// Create service
	service, err := accountss.Init(
		&accountss.Options{
			AccountsRepository:            accountsRepository,
			AccountsNotifications:         accountsNotifications,
			CredentialPasswordsHashing:    credentialPasswordsHashing,
			CredentialPasswordsRepository: credentialPasswordsRepository,
			ChannelsEmailRepository:       channelsEmailRepository,
			ChannelsTelegramRepository:    channelsTelegramRepository,
			MFAAuthenticatorRepository:    mfaAuthenticatorRepository,
			MFAEmailRepository:            mfaEmailRepository,
			MFATelegramRepository:         mfaTelegramRepository,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init accounts service: %w", err)
	}

	return service, nil
}

func newSeed(
	options *Options,
	config *Config,
	logger *slog.Logger,
	identityAccountsService accountsip.Accounts,
	authServiceGRPCClientManager *authServiceGRPCClientManager,
	notificationServiceGRPCClientManager *notificationServiceGRPCClientManager,
	authsdkpolicies authsdkpoliciesp.Policies,
) *Seed {
	return &Seed{
		Options: options,
		Config:  config,
		Logger:  logger,
		IdentityService: &IdentityService{
			Accounts: identityAccountsService,
		},
		AuthService: &AuthService{
			Roles:    authservicev1.NewRolesServiceClient(authServiceGRPCClientManager.Core()),
			Tokens:   authservicev1.NewTokensServiceClient(authServiceGRPCClientManager.Core()),
			Policies: authservicev1.NewPoliciesServiceClient(authServiceGRPCClientManager.Core()),
		},
		NotificationService: &NotificationService{
			Templates: notificationservicev1.NewTemplatesServiceClient(notificationServiceGRPCClientManager.Core()),
		},
		AuthSDKPolicies: authsdkpolicies,
	}
}
