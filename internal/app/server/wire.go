//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package server

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"github.com/google/wire"
	natsgo "github.com/nats-io/nats.go"
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	auditclient "go.microcore.dev/audit-sdk/client"
	authservicev1 "go.microcore.dev/auth-contract/gen/microcore/auth/service/v1"
	challengeservicev1 "go.microcore.dev/challenge-contract/gen/microcore/challenge/service/v1"
	controllerclientworker "go.microcore.dev/controller-sdk/client/worker"
	controllergrpcinterceptor "go.microcore.dev/controller-sdk/grpc/interceptor"
	controllergrpcinterceptormethods "go.microcore.dev/controller-sdk/grpc/interceptor/methods"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	accountsgrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/accounts"
	channelsgrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/channels"
	historygrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/history"
	mfagrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/mfa"
	passwordsgrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/passwords"
	signingrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/signin"
	signupgrpcv1a "go.microcore.dev/identity-instance/internal/adapter/inbound/grpc/handler/v1/signup"
	accountsnotifymessoa "go.microcore.dev/identity-service/pkg/adapter/outbound/accounts/notifications/messaging"
	accountsrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/accounts/repository/postgres"
	channelsemailrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/email/repository/postgres"
	channelstelegramrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/channels/telegram/repository/postgres"
	credpasshashbcryptoa "go.microcore.dev/identity-service/pkg/adapter/outbound/credentials/passwords/hashing/bcrypt"
	credpassrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/credentials/passwords/repository/postgres"
	mfaauthotptotpoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/authenticator/otp/totp"
	mfaauthrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/authenticator/repository/postgres"
	mfaemailrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/email/repository/postgres"
	mfatelegramrepopostgresoa "go.microcore.dev/identity-service/pkg/adapter/outbound/mfa/telegram/repository/postgres"
	accountsip "go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	channelsip "go.microcore.dev/identity-service/pkg/port/inbound/channels"
	historyip "go.microcore.dev/identity-service/pkg/port/inbound/history"
	mfaip "go.microcore.dev/identity-service/pkg/port/inbound/mfa"
	passwordsip "go.microcore.dev/identity-service/pkg/port/inbound/passwords"
	signinip "go.microcore.dev/identity-service/pkg/port/inbound/signin"
	signupip "go.microcore.dev/identity-service/pkg/port/inbound/signup"
	accountsnotifyop "go.microcore.dev/identity-service/pkg/port/outbound/accounts/notifications"
	accountsrepoop "go.microcore.dev/identity-service/pkg/port/outbound/accounts/repository"
	channelsemailrepoop "go.microcore.dev/identity-service/pkg/port/outbound/channels/email/repository"
	channelstelegramrepoop "go.microcore.dev/identity-service/pkg/port/outbound/channels/telegram/repository"
	credentialspasshashop "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/hashing"
	credentialspassrepoop "go.microcore.dev/identity-service/pkg/port/outbound/credentials/passwords/repository"
	mfaauthotpop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/otp"
	mfaauthrepoop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/authenticator/repository"
	mfaemailrepoop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/email/repository"
	mfatelegramrepoop "go.microcore.dev/identity-service/pkg/port/outbound/mfa/telegram/repository"
	accountss "go.microcore.dev/identity-service/pkg/services/accounts"
	channelss "go.microcore.dev/identity-service/pkg/services/channels"
	historys "go.microcore.dev/identity-service/pkg/services/history"
	mfas "go.microcore.dev/identity-service/pkg/services/mfa"
	passwordss "go.microcore.dev/identity-service/pkg/services/passwords"
	signins "go.microcore.dev/identity-service/pkg/services/signin"
	signups "go.microcore.dev/identity-service/pkg/services/signup"
	"go.microcore.dev/runtime/db/postgres"
	postgresclient "go.microcore.dev/runtime/db/postgres/client"
	"go.microcore.dev/runtime/db/redis"
	redisclient "go.microcore.dev/runtime/db/redis/client"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
	kafkapub "go.microcore.dev/runtime/messaging/publisher/kafka"
	natspub "go.microcore.dev/runtime/messaging/publisher/nats"
	redispub "go.microcore.dev/runtime/messaging/publisher/redis"
	kafkasub "go.microcore.dev/runtime/messaging/subscriber/kafka"
	natssub "go.microcore.dev/runtime/messaging/subscriber/nats"
	redissub "go.microcore.dev/runtime/messaging/subscriber/redis"
	"go.microcore.dev/runtime/telemetry"
	grpcclient "go.microcore.dev/runtime/transport/grpc/client"
	grpcclientcore "go.microcore.dev/runtime/transport/grpc/client/core"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	grpcservercore "go.microcore.dev/runtime/transport/grpc/server/core"
	grpcserverlistener "go.microcore.dev/runtime/transport/grpc/server/listener"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/protobuf/reflect/protoreflect"

	authauthorizer "go.microcore.dev/auth-sdk/authorizer"
	authpolicies "go.microcore.dev/auth-sdk/authorizer/policies"
	authroles "go.microcore.dev/auth-sdk/authorizer/roles"
	authgrpcinterceptor "go.microcore.dev/auth-sdk/grpc/interceptor"
	tokensprojectionoa "go.microcore.dev/auth-sdk/tokens/projection"
	tokenscachedistributedoa "go.microcore.dev/auth-service/pkg/adapter/outbound/tokens/cache/distributed/redis"
	tokenscachelocaloa "go.microcore.dev/auth-service/pkg/adapter/outbound/tokens/cache/local/lru"
	tokensvalidatorjwtoa "go.microcore.dev/auth-service/pkg/adapter/outbound/tokens/validator/jwt"
	tokenscachedistributedop "go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/distributed"
	tokenscachelocalop "go.microcore.dev/auth-service/pkg/port/outbound/tokens/cache/local"
	tokensprojectionop "go.microcore.dev/auth-service/pkg/port/outbound/tokens/projection"
	tokensvalidatorop "go.microcore.dev/auth-service/pkg/port/outbound/tokens/validator"
)

type (
	messmanager struct {
		service    messaging.Manager
		auth       messaging.Manager
		controller messaging.Manager
	}

	authServiceGRPCClientManager struct {
		grpcclient.Manager
	}
)

func Init(ctx context.Context, opts *Options) (*Server, error) {
	wire.Build(
		NewConfig,
		newLogger,
		newTelemetryManager,
		newRedisManager,
		newPostgresManager,
		newMessagingManager,
		newGRPCServerManager,
		newGRPCHealthServer,
		newAuthServiceGRPCClientManager,
		newChallengeServiceGRPCClientManager,
		newAuditLogsServiceGRPCClientManager,
		// Controller
		newControllerClientWorker,
		newControllerInterceptorMethods,
		// Audit
		newAuditClient,
		// Auth
		newAuthTokensLocalCache,
		newAuthTokensDistributedCache,
		newAuthTokensProjection,
		newAuthTokensValidator,
		newAuthAuthorizerRoles,
		newAuthAuthorizerPolicies,
		newAuthAuthorizer,
		// Outbound adapter
		newAccountsRepositoryOutboundAdapter,
		newAccountsNotificationsOutboundAdapter,
		newChannelsEmailRepositoryOutboundAdapter,
		newChannelsTelegramRepositoryOutboundAdapter,
		newCredentialsPasswordsRepositoryOutboundAdapter,
		newCredentialsPasswordsHashingOutboundAdapter,
		newMFAAuthenticatorRepositoryOutboundAdapter,
		newMFAAuthenticatorOTPOutboundAdapter,
		newMFAEmailRepositoryOutboundAdapter,
		newMFATelegramRepositoryOutboundAdapter,
		// Service
		newHistoryService,
		newAccountsService,
		newChannelsService,
		newMFAService,
		newPasswordsService,
		newSigninService,
		newSignupService,
		// GRPC handler
		newHistoryGRPCHandler,
		newAccountsGRPCHandler,
		newChannelsGRPCHandler,
		newMFAGRPCHandler,
		newPasswordsGRPCHandler,
		newSigninGRPCHandler,
		newSignupGRPCHandler,
		// GRPC interceptor
		newAuthGRPCInterceptor,
		newControllerGRPCInterceptor,

		newServer,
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

func newRedisManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (redis.Manager, error) {
	manager := redis.New(
		redis.WithClientOptions(
			redisclient.WithAddr(cfg.Redis.Addr),
			redisclient.WithPassword(cfg.Redis.Password),
			redisclient.WithDB(cfg.Redis.DB),
		),
	)
	if cfg.Telemetry.Enabled {
		if err := manager.SetTelemetryManager(telemetryManager); err != nil {
			return nil, fmt.Errorf("init redis manager: set telemetry manager: %w", err)
		}
	}
	return manager, nil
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
	ctx context.Context,
	opts *Options,
	cfg *Config,
	telemetryManager telemetry.Manager,
) (*messmanager, error) {
	var (
		servicesubscriber    message.Subscriber
		authsubscriber       message.Subscriber
		controllersubscriber message.Subscriber
		servicepublisher     message.Publisher
		authpublisher        message.Publisher
		controllerpublisher  message.Publisher
		err                  error
	)

	switch cfg.Messaging.Transport {
	case "_kafka":
		servicesubscriber, err = kafkasub.New(
			opts.Name,
			kafkasub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka service subscriber: %w", err)
		}

		saramaSubscriberConfig := kafka.DefaultSaramaSubscriberConfig()
		saramaSubscriberConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
		saramaSubscriberConfig.Consumer.Offsets.AutoCommit.Enable = false

		authsubscriber, err = kafkasub.New(
			uuid.NewString(),
			kafkasub.WithBrokers(cfg.Kafka.Brokers),
			kafkasub.WithSaramaConfig(saramaSubscriberConfig),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka auth subscriber: %w", err)
		}

		controllersubscriber, err = kafkasub.New(
			uuid.NewString(),
			kafkasub.WithBrokers(cfg.Kafka.Brokers),
			kafkasub.WithSaramaConfig(saramaSubscriberConfig),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka controller subscriber: %w", err)
		}

		servicepublisher, err = kafkapub.New(
			kafkapub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka service publisher: %w", err)
		}

		authpublisher, err = kafkapub.New(
			kafkapub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka auth publisher: %w", err)
		}

		controllerpublisher, err = kafkapub.New(
			kafkapub.WithBrokers(cfg.Kafka.Brokers),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging kafka controller publisher: %w", err)
		}
	case "_nats":
		servicesubscriber, err = natssub.New(
			opts.Name,
			natssub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats service subscriber: %w", err)
		}

		authgroup := uuid.NewString()
		authsubscriber, err = natssub.New(
			authgroup,
			natssub.WithURL(cfg.Nats.URL),
			natssub.WithJetStream(
				nats.JetStreamConfig{
					Disabled:      false,
					AutoProvision: true,
					SubscribeOptions: []natsgo.SubOpt{
						natsgo.AckExplicit(),
						natsgo.DeliverNew(),
						natsgo.InactiveThreshold(1 * time.Minute),
					},
					AckAsync:      false,
					DurablePrefix: authgroup,
				},
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats auth subscriber: %w", err)
		}

		controllergroup := uuid.NewString()
		controllersubscriber, err = natssub.New(
			controllergroup,
			natssub.WithURL(cfg.Nats.URL),
			natssub.WithJetStream(
				nats.JetStreamConfig{
					Disabled:      false,
					AutoProvision: true,
					SubscribeOptions: []natsgo.SubOpt{
						natsgo.AckExplicit(),
						natsgo.DeliverNew(),
						natsgo.InactiveThreshold(1 * time.Minute),
					},
					AckAsync:      false,
					DurablePrefix: controllergroup,
				},
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats controller subscriber: %w", err)
		}

		servicepublisher, err = natspub.New(
			natspub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats service publisher: %w", err)
		}

		authpublisher, err = natspub.New(
			natspub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats auth publisher: %w", err)
		}

		controllerpublisher, err = natspub.New(
			natspub.WithURL(cfg.Nats.URL),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging nats controller publisher: %w", err)
		}
	case "redis":
		serviceSubscriberManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		authSubscriberManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		controllerSubscriberManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		servicePublisherManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		authPublisherManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		controllerPublisherManager := redis.New(
			redis.WithClientOptions(
				redisclient.WithAddr(cfg.Redis.Addr),
				redisclient.WithPassword(cfg.Redis.Password),
				redisclient.WithDB(cfg.Redis.DB),
			),
			redis.WithoutShutdownHandler(),
		)

		if cfg.Telemetry.Enabled {
			if err := serviceSubscriberManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging service subscriber redis manager: set telemetry manager: %w", err)
			}
			if err := authSubscriberManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging auth subscriber redis manager: set telemetry manager: %w", err)
			}
			if err := controllerSubscriberManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging controller subscriber redis manager: set telemetry manager: %w", err)
			}
			if err := servicePublisherManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging service publisher redis manager: set telemetry manager: %w", err)
			}
			if err := authPublisherManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging auth publisher redis manager: set telemetry manager: %w", err)
			}
			if err := controllerPublisherManager.SetTelemetryManager(telemetryManager); err != nil {
				return nil, fmt.Errorf("init messaging controller publisher redis manager: set telemetry manager: %w", err)
			}
		}

		servicesubscriber, err = redissub.New(
			opts.Name,
			redissub.WithClient(
				serviceSubscriberManager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis service subscriber: %w", err)
		}

		authsubscriber, err = redissub.New(
			uuid.NewString(),
			redissub.WithClient(
				authSubscriberManager.Client(),
			),
			redissub.WithOldestId("$"),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis auth subscriber: %w", err)
		}

		controllersubscriber, err = redissub.New(
			uuid.NewString(),
			redissub.WithClient(
				controllerSubscriberManager.Client(),
			),
			redissub.WithOldestId("$"),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis controller subscriber: %w", err)
		}

		servicepublisher, err = redispub.New(
			redispub.WithClient(
				servicePublisherManager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis service publisher: %w", err)
		}

		authpublisher, err = redispub.New(
			redispub.WithClient(
				authPublisherManager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis auth publisher: %w", err)
		}

		controllerpublisher, err = redispub.New(
			redispub.WithClient(
				controllerPublisherManager.Client(),
			),
		)
		if err != nil {
			return nil, fmt.Errorf("init messaging redis controller publisher: %w", err)
		}
	default:
		return nil, fmt.Errorf("messaging transport not implemented: %s", cfg.Messaging.Transport)
	}

	service, err := messaging.New(
		messaging.WithSubscriber(servicesubscriber),
		messaging.WithPublisher(servicepublisher),
	)
	if err != nil {
		return nil, fmt.Errorf("init messaging service manager: %w", err)
	}

	auth, err := messaging.New(
		messaging.WithSubscriber(authsubscriber),
		messaging.WithPublisher(authpublisher),
	)
	if err != nil {
		return nil, fmt.Errorf("init messaging auth manager: %w", err)
	}

	controller, err := messaging.New(
		messaging.WithSubscriber(controllersubscriber),
		messaging.WithPublisher(controllerpublisher),
	)
	if err != nil {
		return nil, fmt.Errorf("init messaging controller manager: %w", err)
	}

	if cfg.Telemetry.Enabled {
		service.SetTelemetryManager(telemetryManager)
		auth.SetTelemetryManager(telemetryManager)
		controller.SetTelemetryManager(telemetryManager)
	}

	return &messmanager{
		service:    service,
		auth:       auth,
		controller: controller,
	}, nil
}

func newGRPCServerManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
	authInterceptor authgrpcinterceptor.Interceptor,
	controllerInterceptor controllergrpcinterceptor.Interceptor,
) (grpcserver.Manager, error) {
	manager, err := grpcserver.New(
		grpcserver.WithListenerOptions(
			grpcserverlistener.WithHostname(cfg.GRPCServer.Host),
			grpcserverlistener.WithPort(cfg.GRPCServer.Port),
		),
		grpcserver.WithCoreOptions(
			grpcservercore.WithSharedWriteBuffer(cfg.GRPCServer.SharedWriteBuffer),
			grpcservercore.WithWriteBufferSize(cfg.GRPCServer.WriteBufferSize),
			grpcservercore.WithReadBufferSize(cfg.GRPCServer.ReadBufferSize),
			grpcservercore.WithInitialWindowSize(cfg.GRPCServer.InitialWindowSize),
			grpcservercore.WithInitialConnWindowSize(cfg.GRPCServer.InitialConnWindowSize),
			grpcservercore.WithKeepaliveParams(
				keepalive.ServerParameters{
					MaxConnectionIdle:     cfg.GRPCServer.KeepaliveMaxConnectionIdle,
					MaxConnectionAge:      cfg.GRPCServer.KeepaliveMaxConnectionAge,
					MaxConnectionAgeGrace: cfg.GRPCServer.KeepaliveMaxConnectionAgeGrace,
					Time:                  cfg.GRPCServer.KeepaliveTime,
					Timeout:               cfg.GRPCServer.KeepaliveTimeout,
				},
			),
			grpcservercore.WithKeepaliveEnforcementPolicy(
				keepalive.EnforcementPolicy{
					MinTime:             cfg.GRPCServer.KeepaliveEnforcementPolicyMinTime,
					PermitWithoutStream: cfg.GRPCServer.KeepaliveEnforcementPolicyPermitWithoutStream,
				},
			),
			grpcservercore.WithMaxRecvMsgSize(cfg.GRPCServer.MaxRecvMsgSize),
			grpcservercore.WithMaxSendMsgSize(cfg.GRPCServer.MaxSendMsgSize),
			grpcservercore.WithMaxConcurrentStreams(cfg.GRPCServer.MaxConcurrentStreams),
			grpcservercore.WithChainUnaryInterceptor(
				grpcserver.UnaryRecoveryInterceptor,
				grpcserver.UnaryClientInfoInterceptor,
				grpcserver.UnaryDomainInterceptor(cfg.Service.Name),
				grpcserver.UnaryTelemetryInterceptor(telemetryManager),
				grpcserver.UnaryLoggingInterceptor,
				grpcserver.UnaryErrorsInterceptor,
				controllerInterceptor.UnaryHandle,
				authInterceptor.UnaryHandle,
			),
			grpcservercore.WithChainStreamInterceptor(
				grpcserver.StreamRecoveryInterceptor,
				grpcserver.StreamContextInterceptor,
				grpcserver.StreamDomainInterceptor(cfg.Service.Name),
				grpcserver.StreamTelemetryInterceptor(telemetryManager),
				grpcserver.StreamLoggingInterceptor,
				grpcserver.StreamErrorsInterceptor,
				controllerInterceptor.StreamHandle,
				authInterceptor.StreamHandle,
			),
			grpcservercore.WithConnectionTimeout(cfg.GRPCServer.ConnectionTimeout),
			grpcservercore.WithMaxHeaderListSize(DefaultGRPCServerMaxHeaderListSize),
			grpcservercore.WithHeaderTableSize(cfg.GRPCServer.HeaderTableSize),
			grpcservercore.WithNumStreamWorkers(cfg.GRPCServer.NumStreamWorkers),
			grpcservercore.WithWaitForHandlers(DefaultGRPCServerWaitForHandlers),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("init grpc server: %w", err)
	}

	// Enable reflection
	if cfg.GRPCServer.Reflection {
		manager.EnableReflection()
	}

	return manager, nil
}

func newGRPCHealthServer(
	grpcServerManager grpcserver.Manager,
) (*health.Server, error) {
	server := health.NewServer()

	healthpb.RegisterHealthServer(
		grpcServerManager.Core(),
		server,
	)

	server.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_NOT_SERVING,
	)

	return server, nil
}

func newAuthServiceGRPCClientManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (*authServiceGRPCClientManager, error) {
	manager, err := grpcclient.New(
		cfg.AuthServiceServer,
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

func newChallengeServiceGRPCClientManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (challengeservicev1.ChallengesServiceClient, error) {
	manager, err := grpcclient.New(
		cfg.ChallengeServiceServer,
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
		return nil, fmt.Errorf("new challenge service grpc client manager: %w", err)
	}

	return challengeservicev1.NewChallengesServiceClient(manager.Core()), nil
}

func newAuditLogsServiceGRPCClientManager(
	cfg *Config,
	telemetryManager telemetry.Manager,
) (auditservicev1.LogsServiceClient, error) {
	manager, err := grpcclient.New(
		cfg.AuditServiceServer,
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
		return nil, fmt.Errorf("new audit service grpc client manager: %w", err)
	}

	return auditservicev1.NewLogsServiceClient(manager.Core()), nil
}

// Controller

func newControllerClientWorker(
	cfg *Config,
	opts *Options,
	telemetryManager telemetry.Manager,
) (controllerclientworker.Worker, error) {
	// Create client manager
	clientManager, err := grpcclient.New(
		cfg.Controller.Server,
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
		return nil, fmt.Errorf("new controller instances grpc client manager: %w", err)
	}

	// Create client worker
	clientWorker, err := controllerclientworker.Init(
		&controllerclientworker.Options{
			ClientManager: clientManager,
			Token:         cfg.Controller.Token,
			Name:          opts.Name,
			Version:       opts.Version,
			ServiceDescriptors: []protoreflect.FileDescriptor{
				identityservicev1.File_microcore_identity_service_v1_history_proto,
				identityservicev1.File_microcore_identity_service_v1_accounts_proto,
				identityservicev1.File_microcore_identity_service_v1_channels_proto,
				identityservicev1.File_microcore_identity_service_v1_mfa_proto,
				identityservicev1.File_microcore_identity_service_v1_passwords_proto,
				identityservicev1.File_microcore_identity_service_v1_signin_proto,
				identityservicev1.File_microcore_identity_service_v1_signup_proto,
			},
			Host:     cfg.Controller.InstranceAdverise.Host,
			Port:     cfg.Controller.InstranceAdverise.Port,
			System:   false,
			Platform: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init controller client worker: %w", err)
	}

	return clientWorker, nil
}

func newControllerInterceptorMethods(
	ctx context.Context,
	messmanager *messmanager,
) (controllergrpcinterceptormethods.Methods, error) {
	methods, err := controllergrpcinterceptormethods.Init(
		ctx,
		&controllergrpcinterceptormethods.Options{
			MessagingManager: messmanager.controller,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init controller grpc interceptor methods: %w", err)
	}

	return methods, nil
}

// Audit

func newAuditClient(
	cfg *Config,
	messmanager *messmanager,
) (auditclient.Client, error) {
	client, err := auditclient.Init(
		&auditclient.Options{
			MessagingManager: messmanager.service,
			ServiceToken:     cfg.Service.Token,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init audit client %w", err)
	}

	return client, nil
}

// Auth

func newAuthTokensLocalCache(
	redisManager redis.Manager,
) (tokenscachelocalop.Local, error) {
	adapter, err := tokenscachelocaloa.Init(
		&tokenscachelocaloa.Options{},
	)
	if err != nil {
		return nil, fmt.Errorf("init tokens local cache outbound adapter: %w", err)
	}
	return adapter, nil
}

func newAuthTokensDistributedCache(
	redisManager redis.Manager,
) (tokenscachedistributedop.Distributed, error) {
	adapter, err := tokenscachedistributedoa.Init(
		&tokenscachedistributedoa.Options{
			RedisManager: redisManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init tokens distributed cache outbound adapter: %w", err)
	}
	return adapter, nil
}

func newAuthTokensProjection(
	ctx context.Context,
	messmanager *messmanager,
) (tokensprojectionop.Projection, error) {
	repository, err := tokensprojectionoa.Init(
		ctx,
		&tokensprojectionoa.Options{
			MessagingManager: messmanager.auth,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth tokens projection: %w", err)
	}
	return repository, nil
}

func newAuthTokensValidator(
	localCache tokenscachelocalop.Local,
	distrCache tokenscachedistributedop.Distributed,
	projection tokensprojectionop.Projection,
) (tokensvalidatorop.Validator, error) {
	adapter, err := tokensvalidatorjwtoa.Init(
		&tokensvalidatorjwtoa.Options{
			LocalCache: localCache,
			DistrCache: distrCache,
			Projection: projection,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init tokens validator outbound adapter: %w", err)
	}
	return adapter, nil
}

func newAuthAuthorizerRoles(
	ctx context.Context,
	messmanager *messmanager,
) (authroles.Roles, error) {
	roles, err := authroles.Init(
		ctx,
		&authroles.Options{
			MessagingManager: messmanager.auth,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth authorizer roles: %w", err)
	}
	return roles, nil
}

func newAuthAuthorizerPolicies(
	ctx context.Context,
	messmanager *messmanager,
) (authpolicies.Policies, error) {
	policies, err := authpolicies.Init(
		ctx,
		&authpolicies.Options{
			MessagingManager: messmanager.auth,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth authorizer policies: %w", err)
	}
	return policies, nil
}

func newAuthAuthorizer(
	validator tokensvalidatorop.Validator,
	authroles authroles.Roles,
	authpolicies authpolicies.Policies,
	telemetryManager telemetry.Manager,
) (authauthorizer.Authorizer, error) {
	authorizer, err := authauthorizer.Init(
		&authauthorizer.Options{
			Validator: validator,
			Roles:     authroles,
			Policies:  authpolicies,
			Telemetry: telemetryManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth authorizer: %w", err)
	}

	return authorizer, nil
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
	messmanager *messmanager,
) (accountsnotifyop.Notifications, error) {
	adapter, err := accountsnotifymessoa.Init(
		&accountsnotifymessoa.Options{
			Messaging:    messmanager.service,
			ServiceToken: cfg.Service.Token,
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

func newMFAAuthenticatorOTPOutboundAdapter() (mfaauthotpop.Adapter, error) {
	adapter, err := mfaauthotptotpoa.Init()
	if err != nil {
		return nil, fmt.Errorf("init mfa authenticator otp outbound adapter: %w", err)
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

func newHistoryService(
	cfg *Config,
	auditLogsServiceClient auditservicev1.LogsServiceClient,
) (historyip.History, error) {
	// Create service
	service, err := historys.Init(
		&historys.Options{
			AuditLogsServiceClient: auditLogsServiceClient,
			ServiceToken:           cfg.Service.Token,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init history service: %w", err)
	}

	return service, nil
}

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

func newChannelsService(
	cfg *Config,
	accountsRepository accountsrepoop.Repository,
	accountsNotifications accountsnotifyop.Notifications,
	channelsEmailRepository channelsemailrepoop.Repository,
	channelsTelegramRepository channelstelegramrepoop.Repository,
	challengeServiceGRPCClient challengeservicev1.ChallengesServiceClient,
) (channelsip.Channels, error) {
	// Create service
	service, err := channelss.Init(
		&channelss.Options{
			AccountsRepository:         accountsRepository,
			AccountsNotifications:      accountsNotifications,
			ChannelsEmailRepository:    channelsEmailRepository,
			ChannelsTelegramRepository: channelsTelegramRepository,
			ServiceToken:               cfg.Service.Token,
			ChallengesServiceClient:    challengeServiceGRPCClient,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init channels service: %w", err)
	}

	return service, nil
}

func newMFAService(
	cfg *Config,
	accountsRepository accountsrepoop.Repository,
	accountsNotifications accountsnotifyop.Notifications,
	credentialPasswordsHashing credentialspasshashop.Hashing,
	credentialPasswordsRepository credentialspassrepoop.Repository,
	channelsEmailRepository channelsemailrepoop.Repository,
	channelsTelegramRepository channelstelegramrepoop.Repository,
	mfaAuthenticatorRepository mfaauthrepoop.Repository,
	mfaAuthenticatorOTP mfaauthotpop.Adapter,
	mfaEmailRepository mfaemailrepoop.Repository,
	mfaTelegramRepository mfatelegramrepoop.Repository,
	challengeServiceGRPCClient challengeservicev1.ChallengesServiceClient,
) (mfaip.MFA, error) {
	// Create service
	service, err := mfas.Init(
		&mfas.Options{
			AccountsRepository:            accountsRepository,
			AccountsNotifications:         accountsNotifications,
			CredentialPasswordsHashing:    credentialPasswordsHashing,
			CredentialPasswordsRepository: credentialPasswordsRepository,
			ChannelsEmailRepository:       channelsEmailRepository,
			ChannelsTelegramRepository:    channelsTelegramRepository,
			MFAAuthenticatorRepository:    mfaAuthenticatorRepository,
			MFAAuthenticatorOTP:           mfaAuthenticatorOTP,
			MFAEmailRepository:            mfaEmailRepository,
			MFATelegramRepository:         mfaTelegramRepository,
			ServiceToken:                  cfg.Service.Token,
			ChallengesServiceClient:       challengeServiceGRPCClient,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init mfa service: %w", err)
	}

	return service, nil
}

func newPasswordsService(
	cfg *Config,
	accountsRepository accountsrepoop.Repository,
	accountsNotifications accountsnotifyop.Notifications,
	credentialPasswordsHashing credentialspasshashop.Hashing,
	credentialPasswordsRepository credentialspassrepoop.Repository,
	channelsEmailRepository channelsemailrepoop.Repository,
	channelsTelegramRepository channelstelegramrepoop.Repository,
	challengeServiceGRPCClient challengeservicev1.ChallengesServiceClient,
) (passwordsip.Passwords, error) {
	// Create service
	service, err := passwordss.Init(
		&passwordss.Options{
			AccountsRepository:            accountsRepository,
			AccountsNotifications:         accountsNotifications,
			CredentialPasswordsHashing:    credentialPasswordsHashing,
			CredentialPasswordsRepository: credentialPasswordsRepository,
			ChannelsEmailRepository:       channelsEmailRepository,
			ChannelsTelegramRepository:    channelsTelegramRepository,
			ServiceToken:                  cfg.Service.Token,
			ChallengesServiceClient:       challengeServiceGRPCClient,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init passwords service: %w", err)
	}

	return service, nil
}

func newSigninService(
	cfg *Config,
	accountsRepository accountsrepoop.Repository,
	accountsNotifications accountsnotifyop.Notifications,
	channelsEmailRepository channelsemailrepoop.Repository,
	credentialPasswordsHashing credentialspasshashop.Hashing,
	credentialPasswordsRepository credentialspassrepoop.Repository,
	mfaAuthenticatorOTP mfaauthotpop.Adapter,
	challengeServiceGRPCClient challengeservicev1.ChallengesServiceClient,
	authServiceGRPCClientManager *authServiceGRPCClientManager,
) (signinip.Signin, error) {
	// Create service
	service, err := signins.Init(
		&signins.Options{
			AccountsRepository:            accountsRepository,
			AccountsNotifications:         accountsNotifications,
			ChannelsEmailRepository:       channelsEmailRepository,
			CredentialPasswordsHashing:    credentialPasswordsHashing,
			CredentialPasswordsRepository: credentialPasswordsRepository,
			MFAAuthenticatorOTP:           mfaAuthenticatorOTP,
			ServiceToken:                  cfg.Service.Token,
			ChallengesServiceClient:       challengeServiceGRPCClient,
			AuthTokensServiceClient:       authservicev1.NewTokensServiceClient(authServiceGRPCClientManager.Core()),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init signin service: %w", err)
	}

	return service, nil
}

func newSignupService(
	cfg *Config,
	postgresManager postgres.Manager,
	accountsRepository accountsrepoop.Repository,
	accountsNotifications accountsnotifyop.Notifications,
	credentialPasswordsHashing credentialspasshashop.Hashing,
	credentialPasswordsRepository credentialspassrepoop.Repository,
	challengeServiceGRPCClient challengeservicev1.ChallengesServiceClient,
) (signupip.Signup, error) {
	// Create service
	service, err := signups.Init(
		&signups.Options{
			PostgresManager:               postgresManager,
			AccountsRepository:            accountsRepository,
			AccountsNotifications:         accountsNotifications,
			CredentialPasswordsHashing:    credentialPasswordsHashing,
			CredentialPasswordsRepository: credentialPasswordsRepository,
			ServiceToken:                  cfg.Service.Token,
			ChallengesServiceClient:       challengeServiceGRPCClient,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init signup service: %w", err)
	}

	return service, nil
}

// GRPC handler

func newHistoryGRPCHandler(
	auditClient auditclient.Client,
	service historyip.History,
) (identityservicev1.HistoryServiceServer, error) {
	h, err := historygrpcv1a.Init(
		&historygrpcv1a.Options{
			AuditClient: auditClient,
			Service:     service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init history grpc handler: %w", err)
	}
	return h, nil
}

func newAccountsGRPCHandler(
	auditClient auditclient.Client,
	accountsService accountsip.Accounts,
	historyService historyip.History,
) (identityservicev1.AccountsServiceServer, error) {
	h, err := accountsgrpcv1a.Init(
		&accountsgrpcv1a.Options{
			AuditClient:     auditClient,
			AccountsService: accountsService,
			HistoryService:  historyService,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init accounts grpc handler: %w", err)
	}
	return h, nil
}

func newChannelsGRPCHandler(
	auditClient auditclient.Client,
	service channelsip.Channels,
) (identityservicev1.ChannelsServiceServer, error) {
	h, err := channelsgrpcv1a.Init(
		&channelsgrpcv1a.Options{
			AuditClient: auditClient,
			Service:     service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init channels grpc handler: %w", err)
	}
	return h, nil
}

func newMFAGRPCHandler(
	auditClient auditclient.Client,
	service mfaip.MFA,
) (identityservicev1.MFAServiceServer, error) {
	h, err := mfagrpcv1a.Init(
		&mfagrpcv1a.Options{
			AuditClient: auditClient,
			Service:     service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init mfa grpc handler: %w", err)
	}
	return h, nil
}

func newPasswordsGRPCHandler(
	auditClient auditclient.Client,
	service passwordsip.Passwords,
) (identityservicev1.PasswordsServiceServer, error) {
	h, err := passwordsgrpcv1a.Init(
		&passwordsgrpcv1a.Options{
			AuditClient: auditClient,
			Service:     service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init passwords grpc handler: %w", err)
	}
	return h, nil
}

func newSigninGRPCHandler(
	auditClient auditclient.Client,
	service signinip.Signin,
) (identityservicev1.SigninServiceServer, error) {
	h, err := signingrpcv1a.Init(
		&signingrpcv1a.Options{
			AuditClient: auditClient,
			Service:     service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init signin grpc handler: %w", err)
	}
	return h, nil
}

func newSignupGRPCHandler(
	auditClient auditclient.Client,
	service signupip.Signup,
) (identityservicev1.SignupServiceServer, error) {
	h, err := signupgrpcv1a.Init(
		&signupgrpcv1a.Options{
			AuditClient: auditClient,
			Service:     service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init signup grpc handler: %w", err)
	}
	return h, nil
}

// GRPC interceptor

func newAuthGRPCInterceptor(
	authorizer authauthorizer.Authorizer,
) (authgrpcinterceptor.Interceptor, error) {
	interceptor, err := authgrpcinterceptor.Init(
		&authgrpcinterceptor.Options{
			Authorizer: authorizer,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init auth grpc interceptor: %w", err)
	}

	return interceptor, nil
}

func newControllerGRPCInterceptor(
	methods controllergrpcinterceptormethods.Methods,
) (controllergrpcinterceptor.Interceptor, error) {
	interceptor, err := controllergrpcinterceptor.Init(
		&controllergrpcinterceptor.Options{
			Methods: methods,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("init controller grpc interceptor: %w", err)
	}

	return interceptor, nil
}

func newServer(
	config *Config,
	opts *Options,
	logger *slog.Logger,
	grpcServerManager grpcserver.Manager,
	grpcHealthServer *health.Server,
	controllerWorker controllerclientworker.Worker,
	// GRPC handlers
	historyGRPCHandler identityservicev1.HistoryServiceServer,
	accountsGRPCHandler identityservicev1.AccountsServiceServer,
	channelsGRPCHandler identityservicev1.ChannelsServiceServer,
	mfaGRPCHandler identityservicev1.MFAServiceServer,
	passwordsGRPCHandler identityservicev1.PasswordsServiceServer,
	signinGRPCHandler identityservicev1.SigninServiceServer,
	signupGRPCHandler identityservicev1.SignupServiceServer,
) *Server {
	return &Server{
		Config:  config,
		Options: opts,
		Logger:  logger,
		Controller: &Controller{
			Worker: controllerWorker,
		},
		Transport: &Transport{
			GRPC: &GRPCTransport{
				ServerManager: grpcServerManager,
				HealthServer:  grpcHealthServer,
				Handler: &GRPCTransportHandler{
					History:   historyGRPCHandler,
					Accounts:  accountsGRPCHandler,
					Channels:  channelsGRPCHandler,
					MFA:       mfaGRPCHandler,
					Passwords: passwordsGRPCHandler,
					Signin:    signinGRPCHandler,
					Signup:    signupGRPCHandler,
				},
			},
		},
	}
}
