// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package server

import (
	"context"
	"log/slog"

	controllerclientworker "go.microcore.dev/controller-sdk/client/worker"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/runtime/shutdown"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type (
	// Server represents a server application.
	Server struct {
		Config     *Config
		Options    *Options
		Logger     *slog.Logger
		Controller *Controller
		Transport  *Transport
	}

	// Controller wraps controller.
	Controller struct {
		Worker controllerclientworker.Worker
	}

	// Transport wraps transport.
	Transport struct {
		GRPC *GRPCTransport
	}

	// GRPCTransport wraps GRPC transport.
	GRPCTransport struct {
		ServerManager grpcserver.Manager
		HealthServer  *health.Server
		Handler       *GRPCTransportHandler
	}

	// GRPCTransportHandler wraps GRPC handlers.
	GRPCTransportHandler struct {
		History   identityservicev1.HistoryServiceServer
		Accounts  identityservicev1.AccountsServiceServer
		Channels  identityservicev1.ChannelsServiceServer
		MFA       identityservicev1.MFAServiceServer
		Passwords identityservicev1.PasswordsServiceServer
		Signin    identityservicev1.SigninServiceServer
		Signup    identityservicev1.SignupServiceServer
	}

	// Options defines server primary options.
	Options struct {
		Name    string
		Version string
	}
)

// Run executes the server application.
func (s *Server) Run(ctx context.Context) error {
	// Run the controller instance worker.
	// It registers the service instance with the Controller Service, maintains its heartbeat,
	// and automatically re-registers the instance if the Controller Service no longer has it.
	s.Controller.Worker.Run(ctx)

	// Setup grpc routing
	s.SetupGRPCRouting()

	// Up grpc server
	go s.Transport.GRPC.ServerManager.Up()

	// Set serving health status
	s.Transport.GRPC.HealthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_SERVING,
	)

	// Wait graceful shutdown
	code := shutdown.Wait()

	// Set not serving health status
	s.Transport.GRPC.HealthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_NOT_SERVING,
	)

	return shutdown.NewExitReason(code)
}

// SetupGRPCRouting registers all GRPC handlers for the server.
func (s *Server) SetupGRPCRouting() {
	// History service
	identityservicev1.RegisterHistoryServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.History,
	)

	// Accounts service
	identityservicev1.RegisterAccountsServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Accounts,
	)

	// Channels service
	identityservicev1.RegisterChannelsServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Channels,
	)

	// MFA service
	identityservicev1.RegisterMFAServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.MFA,
	)

	// Passwords service
	identityservicev1.RegisterPasswordsServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Passwords,
	)

	// Signin service
	identityservicev1.RegisterSigninServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Signin,
	)

	// Signup service
	identityservicev1.RegisterSignupServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Signup,
	)
}
