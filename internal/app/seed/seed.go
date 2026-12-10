// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package seed

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	authcommonv1 "go.microcore.dev/auth-contract/gen/microcore/auth/common/v1"
	authservicev1 "go.microcore.dev/auth-contract/gen/microcore/auth/service/v1"
	authsdkpolicies "go.microcore.dev/auth-sdk/policies"
	identityservicev1 "go.microcore.dev/identity-contract/gen/microcore/identity/service/v1"
	"go.microcore.dev/identity-service/pkg/domain"
	accountsservice "go.microcore.dev/identity-service/pkg/port/inbound/accounts"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	rerrors "go.microcore.dev/runtime/errors"
	"go.microcore.dev/runtime/shutdown"
	"go.microcore.dev/runtime/transport/grpc"
	"golang.org/x/term"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
)

const (
	outputFileDirPerm = 0o755
	outputFilePerm    = 0o600

	noServiceToken = "(no service token created)"
)

// Signin

//go:embed templates/signin/complete/email/html.gohtml
var templateSigninCompleteEmailHTML string

//go:embed templates/signin/complete/email/text.tmpl
var templateSigninCompleteEmailText string

//go:embed templates/signin/complete/telegram/text.tmpl
var templateSigninCompleteTelegramText string

//

//go:embed templates/signin/verification/email/html.gohtml
var templateSigninVerificationEmailHTML string

//go:embed templates/signin/verification/email/text.tmpl
var templateSigninVerificationEmailText string

//go:embed templates/signin/verification/telegram/text.tmpl
var templateSigninVerificationTelegramText string

//

//go:embed templates/signin/challenges/email/html.gohtml
var templateSigninEmailChallengeHTML string

//go:embed templates/signin/challenges/email/text.tmpl
var templateSigninEmailChallengeText string

//

//go:embed templates/signin/challenges/mfa/email/html.gohtml
var templateSigninMFAEmailChallengeHTML string

//go:embed templates/signin/challenges/mfa/email/text.tmpl
var templateSigninMFAEmailChallengeText string

//

//go:embed templates/signin/challenges/mfa/telegram/text.tmpl
var templateSigninMFATelegramChallengeText string

// Signup

//go:embed templates/signup/challenge/email/html.gohtml
var templateSignupChallengeEmailHTML string

//go:embed templates/signup/challenge/email/text.tmpl
var templateSignupChallengeEmailText string

//go:embed templates/signup/challenge/telegram/text.tmpl
var templateSignupChallengeTelegramText string

//

//go:embed templates/signup/complete/email/html.gohtml
var templateSignupCompleteEmailHTML string

//go:embed templates/signup/complete/email/text.tmpl
var templateSignupCompleteEmailText string

//go:embed templates/signup/complete/telegram/text.tmpl
var templateSignupCompleteTelegramText string

// Passwords

//go:embed templates/passwords/change/challenge/email/html.gohtml
var templatePasswordsChangeChallengeEmailHTML string

//go:embed templates/passwords/change/challenge/email/text.tmpl
var templatePasswordsChangeChallengeEmailText string

//go:embed templates/passwords/change/challenge/telegram/text.tmpl
var templatePasswordsChangeChallengeTelegramText string

//

//go:embed templates/passwords/change/complete/email/html.gohtml
var templatePasswordsChangeCompleteEmailHTML string

//go:embed templates/passwords/change/complete/email/text.tmpl
var templatePasswordsChangeCompleteEmailText string

//go:embed templates/passwords/change/complete/telegram/text.tmpl
var templatePasswordsChangeCompleteTelegramText string

// Channels

//go:embed templates/channels/email/create/challenge/html.gohtml
var templateCreateEmailChannelChallengeHTML string

//go:embed templates/channels/email/create/challenge/text.tmpl
var templateCreateEmailChannelChallengeText string

//

//go:embed templates/channels/email/create/complete/email/html.gohtml
var templateCreateEmailChannelCompleteEmailHTML string

//go:embed templates/channels/email/create/complete/email/text.tmpl
var templateCreateEmailChannelCompleteEmailText string

//go:embed templates/channels/email/create/complete/telegram/text.tmpl
var templateCreateEmailChannelCompleteTelegramText string

//

//go:embed templates/channels/email/update/challenge/html.gohtml
var templateUpdateEmailChannelChallengeHTML string

//go:embed templates/channels/email/update/challenge/text.tmpl
var templateUpdateEmailChannelChallengeText string

//

//go:embed templates/channels/email/update/complete/email/html.gohtml
var templateUpdateEmailChannelCompleteEmailHTML string

//go:embed templates/channels/email/update/complete/email/text.tmpl
var templateUpdateEmailChannelCompleteEmailText string

//go:embed templates/channels/email/update/complete/telegram/text.tmpl
var templateUpdateEmailChannelCompleteTelegramText string

//

//go:embed templates/channels/email/delete/challenge/html.gohtml
var templateDeleteEmailChannelChallengeHTML string

//go:embed templates/channels/email/delete/challenge/text.tmpl
var templateDeleteEmailChannelChallengeText string

//

//go:embed templates/channels/email/delete/complete/email/html.gohtml
var templateDeleteEmailChannelCompleteEmailHTML string

//go:embed templates/channels/email/delete/complete/email/text.tmpl
var templateDeleteEmailChannelCompleteEmailText string

//go:embed templates/channels/email/delete/complete/telegram/text.tmpl
var templateDeleteEmailChannelCompleteTelegramText string

//

//go:embed templates/channels/telegram/create/challenge/text.tmpl
var templateCreateTelegramChannelChallengeText string

//

//go:embed templates/channels/telegram/create/complete/email/html.gohtml
var templateCreateTelegramChannelCompleteEmailHTML string

//go:embed templates/channels/telegram/create/complete/email/text.tmpl
var templateCreateTelegramChannelCompleteEmailText string

//go:embed templates/channels/telegram/create/complete/telegram/text.tmpl
var templateCreateTelegramChannelCompleteTelegramText string

//

//go:embed templates/channels/telegram/update/challenge/text.tmpl
var templateUpdateTelegramChannelChallengeText string

//

//go:embed templates/channels/telegram/update/complete/email/html.gohtml
var templateUpdateTelegramChannelCompleteEmailHTML string

//go:embed templates/channels/telegram/update/complete/email/text.tmpl
var templateUpdateTelegramChannelCompleteEmailText string

//go:embed templates/channels/telegram/update/complete/telegram/text.tmpl
var templateUpdateTelegramChannelCompleteTelegramText string

//

//go:embed templates/channels/telegram/delete/challenge/text.tmpl
var templateDeleteTelegramChannelChallengeText string

//

//go:embed templates/channels/telegram/delete/complete/email/html.gohtml
var templateDeleteTelegramChannelCompleteEmailHTML string

//go:embed templates/channels/telegram/delete/complete/email/text.tmpl
var templateDeleteTelegramChannelCompleteEmailText string

//go:embed templates/channels/telegram/delete/complete/telegram/text.tmpl
var templateDeleteTelegramChannelCompleteTelegramText string

// MFA

//go:embed templates/mfa/authenticator/create/complete/email/html.gohtml
var templateCreateAuthenticatorMFACompleteEmailHTML string

//go:embed templates/mfa/authenticator/create/complete/email/text.tmpl
var templateCreateAuthenticatorMFACompleteEmailText string

//go:embed templates/mfa/authenticator/create/complete/telegram/text.tmpl
var templateCreateAuthenticatorMFACompleteTelegramText string

//

//go:embed templates/mfa/authenticator/delete/complete/email/html.gohtml
var templateDeleteAuthenticatorMFACompleteEmailHTML string

//go:embed templates/mfa/authenticator/delete/complete/email/text.tmpl
var templateDeleteAuthenticatorMFACompleteEmailText string

//go:embed templates/mfa/authenticator/delete/complete/telegram/text.tmpl
var templateDeleteAuthenticatorMFACompleteTelegramText string

//

//go:embed templates/mfa/email/create/challenge/html.gohtml
var templateCreateEmailMFAChallengeHTML string

//go:embed templates/mfa/email/create/challenge/text.tmpl
var templateCreateEmailMFAChallengeText string

//

//go:embed templates/mfa/email/create/complete/email/html.gohtml
var templateCreateEmailMFACompleteEmailHTML string

//go:embed templates/mfa/email/create/complete/email/text.tmpl
var templateCreateEmailMFACompleteEmailText string

//go:embed templates/mfa/email/create/complete/telegram/text.tmpl
var templateCreateEmailMFACompleteTelegramText string

//

//go:embed templates/mfa/email/delete/challenge/html.gohtml
var templateDeleteEmailMFAChallengeHTML string

//go:embed templates/mfa/email/delete/challenge/text.tmpl
var templateDeleteEmailMFAChallengeText string

//

//go:embed templates/mfa/email/delete/complete/email/html.gohtml
var templateDeleteEmailMFACompleteEmailHTML string

//go:embed templates/mfa/email/delete/complete/email/text.tmpl
var templateDeleteEmailMFACompleteEmailText string

//go:embed templates/mfa/email/delete/complete/telegram/text.tmpl
var templateDeleteEmailMFACompleteTelegramText string

//

//go:embed templates/mfa/email/create/challenge/text.tmpl
var templateCreateTelegramMFAChallengeText string

//

//go:embed templates/mfa/telegram/create/complete/email/html.gohtml
var templateCreateTelegramMFACompleteEmailHTML string

//go:embed templates/mfa/telegram/create/complete/email/text.tmpl
var templateCreateTelegramMFACompleteEmailText string

//go:embed templates/mfa/telegram/create/complete/telegram/text.tmpl
var templateCreateTelegramMFACompleteTelegramText string

//

//go:embed templates/mfa/telegram/delete/challenge/text.tmpl
var templateDeleteTelegramMFAChallengeText string

//

//go:embed templates/mfa/telegram/delete/complete/email/html.gohtml
var templateDeleteTelegramMFACompleteEmailHTML string

//go:embed templates/mfa/telegram/delete/complete/email/text.tmpl
var templateDeleteTelegramMFACompleteEmailText string

//go:embed templates/mfa/telegram/delete/complete/telegram/text.tmpl
var templateDeleteTelegramMFACompleteTelegramText string

//

// ErrInvalidServiceTokenOutput signals that the provided service token output option is invalid.
var ErrInvalidServiceTokenOutput = errors.New("invalid service token output value")

type (
	// Seed represents a seed application.
	Seed struct {
		Options             *Options
		Config              *Config
		Logger              *slog.Logger
		IdentityService     *IdentityService
		AuthService         *AuthService
		NotificationService *NotificationService
		AuthSDKPolicies     authsdkpolicies.Policies
		// Templates
		outputTokenTpl *template.Template
	}

	// IdentityService defines identity service options.
	IdentityService struct {
		Accounts accountsservice.Accounts
	}

	// AuthService defines auth service options.
	AuthService struct {
		Roles    authservicev1.RolesServiceClient
		Tokens   authservicev1.TokensServiceClient
		Policies authservicev1.PoliciesServiceClient
	}

	// NotificationService defines notification service options.
	NotificationService struct {
		Templates notificationservicev1.TemplatesServiceClient
	}

	// Options defines seed primary options.
	Options struct {
		Name   string
		Output *OutputOptions
	}

	// OutputOptions configures output behavior for the seed.
	OutputOptions struct {
		JSON         bool
		JSONPretty   bool
		Quiet        bool
		ServiceToken string
		Stdout       io.Writer
	}

	// OutputConfig holds writers for outputting sensitive data.
	OutputConfig struct {
		ServiceTokenWriter io.Writer
	}

	// OutputData contains generated output data.
	OutputData struct {
		ServiceToken string `json:"serviceToken"`
	}

	outputTokenData struct {
		Sep   string
		Token string
	}
)

// Run executes the seed application.
func (s *Seed) Run(ctx context.Context) error {
	// Set output token tpl
	s.SetOutputTokenTpl()

	// Output config
	outputConfig, err := s.OutputConfig(ctx)
	if err != nil {
		return fmt.Errorf("output config: %w", err)
	}

	// Create auth policies
	if err := s.CreateAuthPolicies(ctx); err != nil {
		return fmt.Errorf("create auth policies: %w", err)
	}

	// Create service role
	if err := s.CreateServiceRole(ctx); err != nil {
		return fmt.Errorf("create service role: %w", err)
	}

	// Create users role
	if err := s.CreateUsersRole(ctx); err != nil {
		return fmt.Errorf("create users role: %w", err)
	}

	// Create service role rules
	if err := s.CreateServiceRoleRules(ctx); err != nil {
		return fmt.Errorf("create service role rules: %w", err)
	}

	// Create users role rules
	if err := s.CreateUsersRoleRules(ctx); err != nil {
		return fmt.Errorf("create users role rules: %w", err)
	}

	// Create admin user
	if err := s.CreateAdminUser(ctx); err != nil {
		return fmt.Errorf("create admin user: %w", err)
	}

	// Create identity notification folder
	if err := s.CreateNotificationFolder(ctx); err != nil {
		return fmt.Errorf("create identity notification folder: %w", err)
	}

	// Get identity notification folder
	templateFolder, err := s.GetNotificationFolder(ctx)
	if err != nil {
		return fmt.Errorf("get identity notification folder: %w", err)
	}

	//

	// Create signin verification notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SigninTemplate.Verification.ID,
			Name:        s.Config.Notification.SigninTemplate.Verification.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SigninTemplate.Verification.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signin verification notification template: %w", err)
	}

	// Create signin verification notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.Verification.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.SigninTemplate.Verification.EmailFrom,
				FromName:  s.Config.Notification.SigninTemplate.Verification.EmailName,
				Subject:   s.Config.Notification.SigninTemplate.Verification.EmailSubject,
				HtmlBody:  templateSigninVerificationEmailHTML,
				TextBody:  templateSigninVerificationEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin verification notification email template: %w", err)
	}

	// Create signin verification notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.Verification.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.SigninTemplate.Verification.TelegramParseMode,
				MessageText: templateSigninVerificationTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin verification notification telegram template: %w", err)
	}

	//

	// Create signin email challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SigninTemplate.EmailChallenge.ID,
			Name:        s.Config.Notification.SigninTemplate.EmailChallenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SigninTemplate.EmailChallenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signin email challenge notification template: %w", err)
	}

	// Create signin challenge email notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.EmailChallenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.SigninTemplate.EmailChallenge.EmailFrom,
				FromName:  s.Config.Notification.SigninTemplate.EmailChallenge.EmailName,
				Subject:   s.Config.Notification.SigninTemplate.EmailChallenge.EmailSubject,
				HtmlBody:  templateSigninEmailChallengeHTML,
				TextBody:  templateSigninEmailChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin email challenge notification email template: %w", err)
	}

	//

	// Create signin mfa email challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SigninTemplate.MFAEmailChallenge.ID,
			Name:        s.Config.Notification.SigninTemplate.MFAEmailChallenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SigninTemplate.MFAEmailChallenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signin mfa email challenge notification template: %w", err)
	}

	// Create signin mfa email challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.MFAEmailChallenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.SigninTemplate.MFAEmailChallenge.EmailFrom,
				FromName:  s.Config.Notification.SigninTemplate.MFAEmailChallenge.EmailName,
				Subject:   s.Config.Notification.SigninTemplate.MFAEmailChallenge.EmailSubject,
				HtmlBody:  templateSigninMFAEmailChallengeHTML,
				TextBody:  templateSigninMFAEmailChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin mfa email challenge notification email template: %w", err)
	}

	//

	// Create signin mfa telegram challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SigninTemplate.MFATelegramChallenge.ID,
			Name:        s.Config.Notification.SigninTemplate.MFATelegramChallenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SigninTemplate.MFATelegramChallenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signin mfa telegram challenge notification template: %w", err)
	}

	// Create signin mfa telegram challenge notification email template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.MFATelegramChallenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.SigninTemplate.MFATelegramChallenge.TelegramParseMode,
				MessageText: templateSigninMFATelegramChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin mfa telegram challenge notification email template: %w", err)
	}

	//

	// Create signin complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SigninTemplate.Complete.ID,
			Name:        s.Config.Notification.SigninTemplate.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SigninTemplate.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signin complete notification template: %w", err)
	}

	// Create signin complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.SigninTemplate.Complete.EmailFrom,
				FromName:  s.Config.Notification.SigninTemplate.Complete.EmailName,
				Subject:   s.Config.Notification.SigninTemplate.Complete.EmailSubject,
				HtmlBody:  templateSigninCompleteEmailHTML,
				TextBody:  templateSigninCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin complete notification email template: %w", err)
	}

	// Create signin complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.SigninTemplate.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.SigninTemplate.Complete.TelegramParseMode,
				MessageText: templateSigninCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signin complete notification telegram template: %w", err)
	}

	//

	// Create signup challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SignupTemplate.Challenge.ID,
			Name:        s.Config.Notification.SignupTemplate.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SignupTemplate.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signup challenge notification template: %w", err)
	}

	// Create signup challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.SignupTemplate.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.SignupTemplate.Challenge.EmailFrom,
				FromName:  s.Config.Notification.SignupTemplate.Challenge.EmailName,
				Subject:   s.Config.Notification.SignupTemplate.Challenge.EmailSubject,
				HtmlBody:  templateSignupChallengeEmailHTML,
				TextBody:  templateSignupChallengeEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signup challenge notification email template: %w", err)
	}

	// Create signup challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.SignupTemplate.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.SignupTemplate.Challenge.TelegramParseMode,
				MessageText: templateSignupChallengeTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signup challenge notification telegram template: %w", err)
	}

	//

	// Create signup complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.SignupTemplate.Complete.ID,
			Name:        s.Config.Notification.SignupTemplate.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.SignupTemplate.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create signup complete notification template: %w", err)
	}

	// Create signup complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.SignupTemplate.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.SignupTemplate.Complete.EmailFrom,
				FromName:  s.Config.Notification.SignupTemplate.Complete.EmailName,
				Subject:   s.Config.Notification.SignupTemplate.Complete.EmailSubject,
				HtmlBody:  templateSignupCompleteEmailHTML,
				TextBody:  templateSignupCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signup complete notification email template: %w", err)
	}

	// Create signup complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.SignupTemplate.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.SignupTemplate.Complete.TelegramParseMode,
				MessageText: templateSignupCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create signup complete notification telegram template: %w", err)
	}

	//

	// Create change password challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.ChangePasswordTemplate.Challenge.ID,
			Name:        s.Config.Notification.ChangePasswordTemplate.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.ChangePasswordTemplate.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create change password challenge notification template: %w", err)
	}

	// Create change password challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.ChangePasswordTemplate.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.ChangePasswordTemplate.Challenge.EmailFrom,
				FromName:  s.Config.Notification.ChangePasswordTemplate.Challenge.EmailName,
				Subject:   s.Config.Notification.ChangePasswordTemplate.Challenge.EmailSubject,
				HtmlBody:  templatePasswordsChangeChallengeEmailHTML,
				TextBody:  templatePasswordsChangeChallengeEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create change password challenge notification email template: %w", err)
	}

	// Create change password challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.ChangePasswordTemplate.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.ChangePasswordTemplate.Challenge.TelegramParseMode,
				MessageText: templatePasswordsChangeChallengeTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create change password challenge notification telegram template: %w", err)
	}

	//

	// Create change password complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.ChangePasswordTemplate.Complete.ID,
			Name:        s.Config.Notification.ChangePasswordTemplate.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.ChangePasswordTemplate.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create change password complete notification template: %w", err)
	}

	// Create change password complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.ChangePasswordTemplate.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.ChangePasswordTemplate.Complete.EmailFrom,
				FromName:  s.Config.Notification.ChangePasswordTemplate.Complete.EmailName,
				Subject:   s.Config.Notification.ChangePasswordTemplate.Complete.EmailSubject,
				HtmlBody:  templatePasswordsChangeCompleteEmailHTML,
				TextBody:  templatePasswordsChangeCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create change password complete notification email template: %w", err)
	}

	// Create change password complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.ChangePasswordTemplate.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.ChangePasswordTemplate.Complete.TelegramParseMode,
				MessageText: templatePasswordsChangeCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create change password complete notification telegram template: %w", err)
	}

	//

	// Create email channel challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailChannelTemplate.Create.Challenge.ID,
			Name:        s.Config.Notification.EmailChannelTemplate.Create.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailChannelTemplate.Create.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create email channel challenge notification template: %w", err)
	}

	// Create email channel challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Create.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailChannelTemplate.Create.Challenge.EmailFrom,
				FromName:  s.Config.Notification.EmailChannelTemplate.Create.Challenge.EmailName,
				Subject:   s.Config.Notification.EmailChannelTemplate.Create.Challenge.EmailSubject,
				HtmlBody:  templateCreateEmailChannelChallengeHTML,
				TextBody:  templateCreateEmailChannelChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create email channel challenge notification email template: %w", err)
	}

	//

	// Create email channel complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailChannelTemplate.Create.Complete.ID,
			Name:        s.Config.Notification.EmailChannelTemplate.Create.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailChannelTemplate.Create.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create email channel complete notification template: %w", err)
	}

	// Create email channel complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailChannelTemplate.Create.Complete.EmailFrom,
				FromName:  s.Config.Notification.EmailChannelTemplate.Create.Complete.EmailName,
				Subject:   s.Config.Notification.EmailChannelTemplate.Create.Complete.EmailSubject,
				HtmlBody:  templateCreateEmailChannelCompleteEmailHTML,
				TextBody:  templateCreateEmailChannelCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create email channel complete notification email template: %w", err)
	}

	// Create email channel complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.EmailChannelTemplate.Create.Complete.TelegramParseMode,
				MessageText: templateCreateEmailChannelCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create email channel complete notification telegram template: %w", err)
	}

	//

	// Update email channel challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailChannelTemplate.Update.Challenge.ID,
			Name:        s.Config.Notification.EmailChannelTemplate.Update.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailChannelTemplate.Update.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("update email channel challenge notification template: %w", err)
	}

	// Update email channel challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Update.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailChannelTemplate.Update.Challenge.EmailFrom,
				FromName:  s.Config.Notification.EmailChannelTemplate.Update.Challenge.EmailName,
				Subject:   s.Config.Notification.EmailChannelTemplate.Update.Challenge.EmailSubject,
				HtmlBody:  templateUpdateEmailChannelChallengeHTML,
				TextBody:  templateUpdateEmailChannelChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("update email channel challenge notification email template: %w", err)
	}

	//

	// Update email channel complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailChannelTemplate.Update.Complete.ID,
			Name:        s.Config.Notification.EmailChannelTemplate.Update.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailChannelTemplate.Update.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("update email channel complete notification template: %w", err)
	}

	// Update email channel complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Update.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailChannelTemplate.Update.Complete.EmailFrom,
				FromName:  s.Config.Notification.EmailChannelTemplate.Update.Complete.EmailName,
				Subject:   s.Config.Notification.EmailChannelTemplate.Update.Complete.EmailSubject,
				HtmlBody:  templateUpdateEmailChannelCompleteEmailHTML,
				TextBody:  templateUpdateEmailChannelCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("update email channel complete notification email template: %w", err)
	}

	// Update email channel complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Update.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.EmailChannelTemplate.Update.Complete.TelegramParseMode,
				MessageText: templateUpdateEmailChannelCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("update email channel complete notification telegram template: %w", err)
	}

	//

	// Delete email channel challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailChannelTemplate.Delete.Challenge.ID,
			Name:        s.Config.Notification.EmailChannelTemplate.Delete.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailChannelTemplate.Delete.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete email channel challenge notification template: %w", err)
	}

	// Delete email channel challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Delete.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailChannelTemplate.Delete.Challenge.EmailFrom,
				FromName:  s.Config.Notification.EmailChannelTemplate.Delete.Challenge.EmailName,
				Subject:   s.Config.Notification.EmailChannelTemplate.Delete.Challenge.EmailSubject,
				HtmlBody:  templateDeleteEmailChannelChallengeHTML,
				TextBody:  templateDeleteEmailChannelChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete email channel challenge notification email template: %w", err)
	}

	//

	// Delete email channel complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailChannelTemplate.Delete.Complete.ID,
			Name:        s.Config.Notification.EmailChannelTemplate.Delete.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailChannelTemplate.Delete.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete email channel complete notification template: %w", err)
	}

	// Delete email channel complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailChannelTemplate.Delete.Complete.EmailFrom,
				FromName:  s.Config.Notification.EmailChannelTemplate.Delete.Complete.EmailName,
				Subject:   s.Config.Notification.EmailChannelTemplate.Delete.Complete.EmailSubject,
				HtmlBody:  templateDeleteEmailChannelCompleteEmailHTML,
				TextBody:  templateDeleteEmailChannelCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete email channel complete notification email template: %w", err)
	}

	// Delete email channel complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.EmailChannelTemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.EmailChannelTemplate.Delete.Complete.TelegramParseMode,
				MessageText: templateDeleteEmailChannelCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete email channel complete notification telegram template: %w", err)
	}

	//

	// Create telegram channel challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramChannelTemplate.Create.Challenge.ID,
			Name:        s.Config.Notification.TelegramChannelTemplate.Create.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramChannelTemplate.Create.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create telegram channel challenge notification template: %w", err)
	}

	// Create telegram channel challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Create.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramChannelTemplate.Create.Challenge.TelegramParseMode,
				MessageText: templateCreateTelegramChannelChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create telegram channel challenge notification telegram template: %w", err)
	}

	//

	// Create telegram channel complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramChannelTemplate.Create.Complete.ID,
			Name:        s.Config.Notification.TelegramChannelTemplate.Create.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramChannelTemplate.Create.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create telegram channel complete notification template: %w", err)
	}

	// Create telegram channel complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.TelegramChannelTemplate.Create.Complete.EmailFrom,
				FromName:  s.Config.Notification.TelegramChannelTemplate.Create.Complete.EmailName,
				Subject:   s.Config.Notification.TelegramChannelTemplate.Create.Complete.EmailSubject,
				HtmlBody:  templateCreateTelegramChannelCompleteEmailHTML,
				TextBody:  templateCreateTelegramChannelCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create telegram channel complete notification email template: %w", err)
	}

	// Create telegram channel complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramChannelTemplate.Create.Complete.TelegramParseMode,
				MessageText: templateCreateTelegramChannelCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create telegram channel complete notification telegram template: %w", err)
	}

	//

	// Update telegram channel challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramChannelTemplate.Update.Challenge.ID,
			Name:        s.Config.Notification.TelegramChannelTemplate.Update.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramChannelTemplate.Update.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("update telegram channel challenge notification template: %w", err)
	}

	// Update telegram channel challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Update.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramChannelTemplate.Update.Challenge.TelegramParseMode,
				MessageText: templateUpdateTelegramChannelChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("update telegram channel challenge notification telegram template: %w", err)
	}

	//

	// Update telegram channel complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramChannelTemplate.Update.Complete.ID,
			Name:        s.Config.Notification.TelegramChannelTemplate.Update.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramChannelTemplate.Update.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("update telegram channel complete notification template: %w", err)
	}

	// Update telegram channel complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Update.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.TelegramChannelTemplate.Update.Complete.EmailFrom,
				FromName:  s.Config.Notification.TelegramChannelTemplate.Update.Complete.EmailName,
				Subject:   s.Config.Notification.TelegramChannelTemplate.Update.Complete.EmailSubject,
				HtmlBody:  templateUpdateTelegramChannelCompleteEmailHTML,
				TextBody:  templateUpdateTelegramChannelCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("update telegram channel complete notification email template: %w", err)
	}

	// Update telegram channel complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Update.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramChannelTemplate.Update.Complete.TelegramParseMode,
				MessageText: templateUpdateTelegramChannelCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("update telegram channel complete notification telegram template: %w", err)
	}

	//

	// Delete telegram channel challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramChannelTemplate.Delete.Challenge.ID,
			Name:        s.Config.Notification.TelegramChannelTemplate.Delete.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramChannelTemplate.Delete.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete telegram channel challenge notification template: %w", err)
	}

	// Delete telegram channel challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Delete.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramChannelTemplate.Delete.Challenge.TelegramParseMode,
				MessageText: templateDeleteTelegramChannelChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete telegram channel challenge notification telegram template: %w", err)
	}

	//

	// Delete telegram channel complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramChannelTemplate.Delete.Complete.ID,
			Name:        s.Config.Notification.TelegramChannelTemplate.Delete.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramChannelTemplate.Delete.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete telegram channel complete notification template: %w", err)
	}

	// Delete telegram channel complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.TelegramChannelTemplate.Delete.Complete.EmailFrom,
				FromName:  s.Config.Notification.TelegramChannelTemplate.Delete.Complete.EmailName,
				Subject:   s.Config.Notification.TelegramChannelTemplate.Delete.Complete.EmailSubject,
				HtmlBody:  templateDeleteTelegramChannelCompleteEmailHTML,
				TextBody:  templateDeleteTelegramChannelCompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete telegram channel complete notification email template: %w", err)
	}

	// Delete telegram channel complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramChannelTemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramChannelTemplate.Delete.Complete.TelegramParseMode,
				MessageText: templateDeleteTelegramChannelCompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete telegram channel complete notification telegram template: %w", err)
	}

	//

	// Create authenticator MFA complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.ID,
			Name:        s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create authenticator MFA complete notification template: %w", err)
	}

	// Create authenticator MFA complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.EmailFrom,
				FromName:  s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.EmailName,
				Subject:   s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.EmailSubject,
				HtmlBody:  templateCreateAuthenticatorMFACompleteEmailHTML,
				TextBody:  templateCreateAuthenticatorMFACompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create authenticator MFA complete notification email template: %w", err)
	}

	// Create authenticator MFA complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.AuthenticatorMFATemplate.CompleteCreate.TelegramParseMode,
				MessageText: templateCreateAuthenticatorMFACompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create authenticator MFA complete notification telegram template: %w", err)
	}

	//

	// Delete authenticator MFA complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.ID,
			Name:        s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete authenticator MFA complete notification template: %w", err)
	}

	// Delete authenticator MFA complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.EmailFrom,
				FromName:  s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.EmailName,
				Subject:   s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.EmailSubject,
				HtmlBody:  templateDeleteAuthenticatorMFACompleteEmailHTML,
				TextBody:  templateDeleteAuthenticatorMFACompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete authenticator MFA complete notification email template: %w", err)
	}

	// Delete authenticator MFA complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.AuthenticatorMFATemplate.CompleteDelete.TelegramParseMode,
				MessageText: templateDeleteAuthenticatorMFACompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete authenticator MFA complete notification telegram template: %w", err)
	}

	//

	// Create email MFA challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailMFATemplate.Create.Challenge.ID,
			Name:        s.Config.Notification.EmailMFATemplate.Create.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailMFATemplate.Create.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create email mfa challenge notification template: %w", err)
	}

	// Create email MFA challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailMFATemplate.Create.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailMFATemplate.Create.Challenge.EmailFrom,
				FromName:  s.Config.Notification.EmailMFATemplate.Create.Challenge.EmailName,
				Subject:   s.Config.Notification.EmailMFATemplate.Create.Challenge.EmailSubject,
				HtmlBody:  templateCreateEmailMFAChallengeHTML,
				TextBody:  templateCreateEmailMFAChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create email mfa challenge notification email template: %w", err)
	}

	//

	// Create email MFA complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailMFATemplate.Create.Complete.ID,
			Name:        s.Config.Notification.EmailMFATemplate.Create.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailMFATemplate.Create.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create email MFA complete notification template: %w", err)
	}

	// Create email MFA complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailMFATemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailMFATemplate.Create.Complete.EmailFrom,
				FromName:  s.Config.Notification.EmailMFATemplate.Create.Complete.EmailName,
				Subject:   s.Config.Notification.EmailMFATemplate.Create.Complete.EmailSubject,
				HtmlBody:  templateCreateEmailMFACompleteEmailHTML,
				TextBody:  templateCreateEmailMFACompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create email MFA complete notification email template: %w", err)
	}

	// Create email MFA complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.EmailMFATemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.EmailMFATemplate.Create.Complete.TelegramParseMode,
				MessageText: templateCreateEmailMFACompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create email MFA complete notification telegram template: %w", err)
	}

	//

	// Delete email MFA challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailMFATemplate.Delete.Challenge.ID,
			Name:        s.Config.Notification.EmailMFATemplate.Delete.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailMFATemplate.Delete.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete email mfa challenge notification template: %w", err)
	}

	// Delete email MFA challenge notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailMFATemplate.Delete.Challenge.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailMFATemplate.Delete.Challenge.EmailFrom,
				FromName:  s.Config.Notification.EmailMFATemplate.Delete.Challenge.EmailName,
				Subject:   s.Config.Notification.EmailMFATemplate.Delete.Challenge.EmailSubject,
				HtmlBody:  templateDeleteEmailMFAChallengeHTML,
				TextBody:  templateDeleteEmailMFAChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete email mfa challenge notification email template: %w", err)
	}

	//

	// Delete email MFA complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.EmailMFATemplate.Delete.Complete.ID,
			Name:        s.Config.Notification.EmailMFATemplate.Delete.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.EmailMFATemplate.Delete.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete email MFA complete notification template: %w", err)
	}

	// Delete email MFA complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.EmailMFATemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.EmailMFATemplate.Delete.Complete.EmailFrom,
				FromName:  s.Config.Notification.EmailMFATemplate.Delete.Complete.EmailName,
				Subject:   s.Config.Notification.EmailMFATemplate.Delete.Complete.EmailSubject,
				HtmlBody:  templateDeleteEmailMFACompleteEmailHTML,
				TextBody:  templateDeleteEmailMFACompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete email MFA complete notification email template: %w", err)
	}

	// Delete email MFA complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.EmailMFATemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.EmailMFATemplate.Delete.Complete.TelegramParseMode,
				MessageText: templateDeleteEmailMFACompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete email MFA complete notification telegram template: %w", err)
	}

	//

	// Create telegram MFA challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramMFATemplate.Create.Challenge.ID,
			Name:        s.Config.Notification.TelegramMFATemplate.Create.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramMFATemplate.Create.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create telegram mfa challenge notification template: %w", err)
	}

	// Create telegram MFA challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramMFATemplate.Create.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramMFATemplate.Create.Challenge.TelegramParseMode,
				MessageText: templateCreateTelegramMFAChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("create telegram mfa challenge notification telegram template: %w", err)
	}

	//

	// Create telegram MFA complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramMFATemplate.Create.Complete.ID,
			Name:        s.Config.Notification.TelegramMFATemplate.Create.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramMFATemplate.Create.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("create telegram MFA complete notification template: %w", err)
	}

	// Create telegram MFA complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.TelegramMFATemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.TelegramMFATemplate.Create.Complete.EmailFrom,
				FromName:  s.Config.Notification.TelegramMFATemplate.Create.Complete.EmailName,
				Subject:   s.Config.Notification.TelegramMFATemplate.Create.Complete.EmailSubject,
				HtmlBody:  templateCreateTelegramMFACompleteEmailHTML,
				TextBody:  templateCreateTelegramMFACompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("create telegram MFA complete notification email template: %w", err)
	}

	// Create telegram MFA complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramMFATemplate.Create.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramMFATemplate.Create.Complete.TelegramParseMode,
				MessageText: templateCreateTelegramMFACompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("create telegram MFA complete notification telegram template: %w", err)
	}

	//

	// Delete telegram MFA challenge notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramMFATemplate.Delete.Challenge.ID,
			Name:        s.Config.Notification.TelegramMFATemplate.Delete.Challenge.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramMFATemplate.Delete.Challenge.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete telegram mfa challenge notification template: %w", err)
	}

	// Delete telegram MFA challenge notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramMFATemplate.Delete.Challenge.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramMFATemplate.Delete.Challenge.TelegramParseMode,
				MessageText: templateDeleteTelegramMFAChallengeText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete telegram mfa challenge notification telegram template: %w", err)
	}

	//

	// Delete telegram MFA complete notification template
	if err := s.CreateNotificationTemplate(
		ctx,
		&notificationservicev1.CreateTemplateRequest{
			Id:          s.Config.Notification.TelegramMFATemplate.Delete.Complete.ID,
			Name:        s.Config.Notification.TelegramMFATemplate.Delete.Complete.Name,
			FolderId:    new(templateFolder.GetId()),
			Description: s.Config.Notification.TelegramMFATemplate.Delete.Complete.Desc,
			IsSystem:    true,
		},
	); err != nil {
		return fmt.Errorf("delete telegram MFA complete notification template: %w", err)
	}

	// Delete telegram MFA complete notification email template
	if err := s.CreateNotificationEmailTemplate(
		ctx,
		&notificationservicev1.CreateEmailTemplateRequest{
			TemplateId: s.Config.Notification.TelegramMFATemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateEmailTemplateRequest_Data{
				FromEmail: s.Config.Notification.TelegramMFATemplate.Delete.Complete.EmailFrom,
				FromName:  s.Config.Notification.TelegramMFATemplate.Delete.Complete.EmailName,
				Subject:   s.Config.Notification.TelegramMFATemplate.Delete.Complete.EmailSubject,
				HtmlBody:  templateDeleteTelegramMFACompleteEmailHTML,
				TextBody:  templateDeleteTelegramMFACompleteEmailText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete telegram MFA complete notification email template: %w", err)
	}

	// Delete telegram MFA complete notification telegram template
	if err := s.CreateNotificationTelegramTemplate(
		ctx,
		&notificationservicev1.CreateTelegramTemplateRequest{
			TemplateId: s.Config.Notification.TelegramMFATemplate.Delete.Complete.ID,
			Data: &notificationservicev1.CreateTelegramTemplateRequest_Data{
				ParseMode:   s.Config.Notification.TelegramMFATemplate.Delete.Complete.TelegramParseMode,
				MessageText: templateDeleteTelegramMFACompleteTelegramText,
			},
		},
	); err != nil {
		return fmt.Errorf("delete telegram MFA complete notification telegram template: %w", err)
	}

	//

	// Create service token
	serviceToken, err := s.CreateServiceToken(ctx)
	if err != nil {
		return fmt.Errorf("create service token: %w", err)
	}

	// Output
	if err := s.Output(
		outputConfig,
		&OutputData{
			ServiceToken: serviceToken,
		},
	); err != nil {
		return fmt.Errorf("output exec: %w", err)
	}

	s.Logger.InfoContext(ctx, "seed completed")

	return nil
}

// CreateAuthPolicies creates the auth policies if it does not exist.
func (s *Seed) CreateAuthPolicies(ctx context.Context) error {
	methods, err := s.AuthSDKPolicies.ParsePolicies(
		s.Options.Name,
		[]*descriptorpb.FileDescriptorProto{
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_history_proto),
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_accounts_proto),
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_channels_proto),
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_mfa_proto),
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_passwords_proto),
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_signin_proto),
			protodesc.ToFileDescriptorProto(identityservicev1.File_microcore_identity_service_v1_signup_proto),
		},
	)
	if err != nil {
		return fmt.Errorf("parse proto: %w", err)
	}

	for _, data := range methods {
		var rErr rerrors.Error
		if res, err := s.AuthService.Policies.CreatePolicy(
			s.newOutgoingContext(ctx),
			&authservicev1.CreatePolicyRequest{
				Service:    data.Service,
				Namespace:  data.Namespace,
				Resource:   data.Resource,
				Action:     data.Action,
				Access:     authcommonv1.PolicyAccess(authcommonv1.PolicyAccess_value[string(data.Access)]),
				RequireMfa: authcommonv1.PolicyRequireMfa(authcommonv1.PolicyRequireMfa_value[string(data.RequireMFA)]),
				TokenType:  authcommonv1.PolicyTokenType(authcommonv1.PolicyTokenType_value[string(data.TokenType)]),
			},
		); err == nil {
			s.Logger.InfoContext(
				ctx,
				"policy created",
				slog.String("id", res.GetPolicy().GetId()),
				slog.String("service", res.GetPolicy().GetService()),
				slog.String("namespace", res.GetPolicy().GetNamespace()),
				slog.String("resource", res.GetPolicy().GetResource()),
				slog.String("action", res.GetPolicy().GetAction()),
				slog.String("access", res.GetPolicy().GetAccess().String()),
				slog.String("require_mfa", res.GetPolicy().GetRequireMfa().String()),
				slog.String("token_type", res.GetPolicy().GetTokenType().String()),
			)
		} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
			s.Logger.WarnContext(
				ctx,
				"policy exist",
				slog.String("service", data.Service),
				slog.String("namespace", data.Namespace),
				slog.String("resource", data.Resource),
				slog.String("action", data.Action),
				slog.String("access", string(data.Access)),
				slog.String("require_mfa", string(data.RequireMFA)),
				slog.String("token_type", string(data.TokenType)),
			)
		} else {
			return fmt.Errorf("create: %w", err)
		}
	}

	return nil
}

// CreateServiceRole creates the service role if it does not exist.
func (s *Seed) CreateServiceRole(ctx context.Context) error {
	var rErr rerrors.Error
	if _, err := s.AuthService.Roles.CreateRole(
		s.newOutgoingContext(ctx),
		&authservicev1.CreateRoleRequest{
			Id:          s.Config.Service.RoleID,
			Name:        s.Config.Service.RoleName,
			Description: s.Config.Service.RoleDesc,
			IsSystem:    true,
			IsService:   true,
		},
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"service role created",
			slog.String("id", s.Config.Service.RoleID),
			slog.String("name", s.Config.Service.RoleName),
			slog.String("description", s.Config.Service.RoleDesc),
			slog.Bool("system_flag", true),
			slog.Bool("service_flag", true),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"service role exist",
			slog.String("id", s.Config.Service.RoleID),
			slog.String("name", s.Config.Service.RoleName),
			slog.String("description", s.Config.Service.RoleDesc),
			slog.Bool("system_flag", true),
			slog.Bool("service_flag", true),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// CreateUsersRole creates the users role if it does not exist.
func (s *Seed) CreateUsersRole(ctx context.Context) error {
	var rErr rerrors.Error
	if _, err := s.AuthService.Roles.CreateRole(
		s.newOutgoingContext(ctx),
		&authservicev1.CreateRoleRequest{
			Id:          s.Config.Users.RoleID,
			Name:        s.Config.Users.RoleName,
			Description: s.Config.Users.RoleDesc,
			IsSystem:    true,
			IsService:   true,
		},
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"users role created",
			slog.String("id", s.Config.Users.RoleID),
			slog.String("name", s.Config.Users.RoleName),
			slog.String("description", s.Config.Users.RoleDesc),
			slog.Bool("system_flag", true),
			slog.Bool("service_flag", true),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"users role exist",
			slog.String("id", s.Config.Users.RoleID),
			slog.String("name", s.Config.Users.RoleName),
			slog.String("description", s.Config.Users.RoleDesc),
			slog.Bool("system_flag", true),
			slog.Bool("service_flag", true),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// CreateServiceRoleRules configures access rules for the internal service role.
func (s *Seed) CreateServiceRoleRules(ctx context.Context) error {
	for _, rule := range []*authservicev1.CreateRuleRequest{
		// Auth
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Auth",
			Namespace: "Tokens",
			Resource:  "Token",
			Action:    "Issue",
		},
		// Notification
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Notification",
			Namespace: "Delivery",
			Resource:  "Email",
			Action:    "Send",
		},
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Notification",
			Namespace: "Delivery",
			Resource:  "Telegram",
			Action:    "Send",
		},
		// Challenge
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Challenge",
			Namespace: "Challenges",
			Resource:  "Challenge",
			Action:    "Create",
		},
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Challenge",
			Namespace: "Challenges",
			Resource:  "Challenge",
			Action:    "Consume",
		},
		// Audit
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Audit",
			Namespace: "Logs",
			Resource:  "Log",
			Action:    "Create",
		},
		{
			RoleId:    s.Config.Service.RoleID,
			Service:   "Audit",
			Namespace: "Logs",
			Resource:  "Log",
			Action:    "Search",
		},
	} {
		var rErr rerrors.Error
		if _, err := s.AuthService.Roles.CreateRule(
			s.newOutgoingContext(ctx),
			rule,
		); err == nil {
			s.Logger.InfoContext(
				ctx,
				"role rule created",
				slog.String("role", rule.GetRoleId()),
				slog.String("service", rule.GetService()),
				slog.String("namespace", rule.GetNamespace()),
				slog.String("resource", rule.GetResource()),
				slog.String("action", rule.GetAction()),
			)
		} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
			s.Logger.WarnContext(
				ctx,
				"role rule exist",
				slog.String("role", rule.GetRoleId()),
				slog.String("service", rule.GetService()),
				slog.String("namespace", rule.GetNamespace()),
				slog.String("resource", rule.GetResource()),
				slog.String("action", rule.GetAction()),
			)
		} else {
			return fmt.Errorf("create: %w", err)
		}
	}

	return nil
}

// CreateUsersRoleRules configures access rules for the users service role.
func (s *Seed) CreateUsersRoleRules(ctx context.Context) error {
	for _, rule := range []*authservicev1.CreateRuleRequest{
		// Auth
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Auth",
			Namespace: "Sessions",
			Resource:  "Session",
			Action:    "TerminateCurrent",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Auth",
			Namespace: "Sessions",
			Resource:  "Session",
			Action:    "TerminateTarget",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Auth",
			Namespace: "Sessions",
			Resource:  "Session",
			Action:    "TerminateAccount",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Auth",
			Namespace: "Sessions",
			Resource:  "Session",
			Action:    "List",
		},
		// Identity
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Signin",
			Resource:  "AuthenticatorMFA",
			Action:    "Complete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Signin",
			Resource:  "EmailMFA",
			Action:    "Begin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Signin",
			Resource:  "EmailMFA",
			Action:    "Complete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Signin",
			Resource:  "TelegramMFA",
			Action:    "Begin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Signin",
			Resource:  "TelegramMFA",
			Action:    "Complete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Passwords",
			Resource:  "Password",
			Action:    "ChangeBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Authenticator",
			Action:    "CreateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Authenticator",
			Action:    "CreateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Authenticator",
			Action:    "DeleteBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Email",
			Action:    "CreateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Email",
			Action:    "CreateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Email",
			Action:    "DeleteBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Email",
			Action:    "DeleteComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Telegram",
			Action:    "CreateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Telegram",
			Action:    "CreateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Telegram",
			Action:    "DeleteBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "MFA",
			Resource:  "Telegram",
			Action:    "DeleteComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Email",
			Action:    "CreateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Email",
			Action:    "CreateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Email",
			Action:    "UpdateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Email",
			Action:    "UpdateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Email",
			Action:    "DeleteBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Email",
			Action:    "DeleteComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Telegram",
			Action:    "CreateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Telegram",
			Action:    "CreateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Telegram",
			Action:    "UpdateBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Telegram",
			Action:    "UpdateComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Telegram",
			Action:    "DeleteBegin",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Channels",
			Resource:  "Telegram",
			Action:    "DeleteComplete",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "Accounts",
			Resource:  "Account",
			Action:    "Get",
		},
		{
			RoleId:    s.Config.Users.RoleID,
			Service:   "Identity",
			Namespace: "History",
			Resource:  "History",
			Action:    "Get",
		},
	} {
		var rErr rerrors.Error
		if _, err := s.AuthService.Roles.CreateRule(
			s.newOutgoingContext(ctx),
			rule,
		); err == nil {
			s.Logger.InfoContext(
				ctx,
				"role rule created",
				slog.String("role", rule.GetRoleId()),
				slog.String("service", rule.GetService()),
				slog.String("namespace", rule.GetNamespace()),
				slog.String("resource", rule.GetResource()),
				slog.String("action", rule.GetAction()),
			)
		} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
			s.Logger.WarnContext(
				ctx,
				"role rule exist",
				slog.String("role", rule.GetRoleId()),
				slog.String("service", rule.GetService()),
				slog.String("namespace", rule.GetNamespace()),
				slog.String("resource", rule.GetResource()),
				slog.String("action", rule.GetAction()),
			)
		} else {
			return fmt.Errorf("create: %w", err)
		}
	}

	return nil
}

// CreateAdminUser creates the admin user if it does not exist.
func (s *Seed) CreateAdminUser(ctx context.Context) error {
	var rErr rerrors.Error
	if _, err := s.IdentityService.Accounts.CreateAccount(
		ctx,
		accountsservice.CreateAccountData{
			Username: s.Config.Admin.Username,
			Password: s.Config.Admin.Password,
			Roles:    s.Config.Admin.Roles,
			Status:   domain.AccountStatusActive,
			IsSystem: true,
			Channels: accountsservice.AccountChannels{
				Email: &accountsservice.AccountChannelsEmail{
					Address: s.Config.Admin.Email,
				},
				Telegram: nil,
			},
		},
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"admin user created",
			slog.String("username", s.Config.Admin.Username),
			slog.String("roles", strings.Join(s.Config.Admin.Roles, ",")),
			slog.String("email", s.Config.Admin.Email),
			slog.Bool("system_flag", true),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"admin user exist",
			slog.String("username", s.Config.Admin.Username),
			slog.String("roles", strings.Join(s.Config.Admin.Roles, ",")),
			slog.String("email", s.Config.Admin.Email),
			slog.Bool("system_flag", true),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// CreateNotificationFolder creates the system folder for notification if it does not exist.
func (s *Seed) CreateNotificationFolder(ctx context.Context) error {
	var rErr rerrors.Error
	if _, err := s.NotificationService.Templates.CreateFolder(
		s.newOutgoingContext(ctx),
		&notificationservicev1.CreateFolderRequest{
			ParentId:    nil,
			Name:        s.Config.Notification.Service.FolderName,
			Description: s.Config.Notification.Service.FolderDesc,
			IsSystem:    true,
		},
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"challenge notification folder created",
			slog.String("name", s.Config.Notification.Service.FolderName),
			slog.String("description", s.Config.Notification.Service.FolderDesc),
			slog.Bool("is_system", true),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"users notifications folder exist",
			slog.String("name", s.Config.Notification.Service.FolderName),
			slog.String("description", s.Config.Notification.Service.FolderDesc),
			slog.Bool("is_system", true),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// GetNotificationFolder get the system folder for notification.
func (s *Seed) GetNotificationFolder(ctx context.Context) (*notificationservicev1.Folder, error) {
	folder, err := s.NotificationService.Templates.SearchFolders(
		s.newOutgoingContext(ctx),
		&notificationservicev1.SearchFoldersRequest{
			Id:       []uint32{},
			Name:     []string{s.Config.Notification.Service.FolderName},
			ParentId: nil,
			IsSystem: new(true),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create: %w", err)
	}

	if len(folder.GetFolders()) != 1 {
		return nil, fmt.Errorf("len: %w", err)
	}

	return folder.GetFolders()[0], nil
}

// CreateNotificationTemplate creates a notification template in the notification service.
func (s *Seed) CreateNotificationTemplate(
	ctx context.Context,
	req *notificationservicev1.CreateTemplateRequest,
) error {
	var rErr rerrors.Error
	if _, err := s.NotificationService.Templates.CreateTemplate(
		s.newOutgoingContext(ctx),
		req,
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"notification template created",
			slog.String("id", req.GetId()),
			slog.Uint64("folder_id", uint64(req.GetFolderId())),
			slog.String("name", req.GetName()),
			slog.String("description", req.GetDescription()),
			slog.Bool("is_system", req.GetIsSystem()),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"notification template exist",
			slog.String("id", req.GetId()),
			slog.Uint64("folder_id", uint64(req.GetFolderId())),
			slog.String("name", req.GetName()),
			slog.String("description", req.GetDescription()),
			slog.Bool("is_system", req.GetIsSystem()),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// CreateNotificationEmailTemplate creates an email notification template in the notification service.
func (s *Seed) CreateNotificationEmailTemplate(
	ctx context.Context,
	req *notificationservicev1.CreateEmailTemplateRequest,
) error {
	var rErr rerrors.Error
	if _, err := s.NotificationService.Templates.CreateEmailTemplate(
		s.newOutgoingContext(ctx),
		req,
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"notification email template created",
			slog.String("template_id", req.GetTemplateId()),
			slog.String("from_email", req.GetData().GetFromEmail()),
			slog.String("from_name", req.GetData().GetFromName()),
			slog.String("subject", req.GetData().GetSubject()),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"notification email template exist",
			slog.String("template_id", req.GetTemplateId()),
			slog.String("from_email", req.GetData().GetFromEmail()),
			slog.String("from_name", req.GetData().GetFromName()),
			slog.String("subject", req.GetData().GetSubject()),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// CreateNotificationTelegramTemplate creates a Telegram notification template in the notification service.
func (s *Seed) CreateNotificationTelegramTemplate(
	ctx context.Context,
	req *notificationservicev1.CreateTelegramTemplateRequest,
) error {
	var rErr rerrors.Error
	if _, err := s.NotificationService.Templates.CreateTelegramTemplate(
		s.newOutgoingContext(ctx),
		req,
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"notification telegram template created",
			slog.String("template_id", req.GetTemplateId()),
			slog.String("parse_mode", req.GetData().GetParseMode()),
		)
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"notification telegram template exist",
			slog.String("template_id", req.GetTemplateId()),
			slog.String("parse_mode", req.GetData().GetParseMode()),
		)
	} else {
		return fmt.Errorf("create: %w", err)
	}

	return nil
}

// CreateServiceToken creates or retrieves the service token.
func (s *Seed) CreateServiceToken(ctx context.Context) (string, error) {
	var (
		rErr  rerrors.Error
		token string
	)

	if res, err := s.AuthService.Tokens.IssueServiceToken(
		s.newOutgoingContext(ctx),
		&authservicev1.IssueServiceTokenRequest{
			Name:        s.Config.Service.TokenName,
			Roles:       []string{s.Config.Service.RoleID},
			Description: s.Config.Service.TokenDesc,
		},
	); err == nil {
		s.Logger.InfoContext(
			ctx,
			"service token created",
			slog.String("name", s.Config.Service.TokenName),
			slog.String("role", s.Config.Service.RoleID),
			slog.String("description", s.Config.Service.TokenDesc),
		)

		token = res.GetSecret()
	} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
		s.Logger.WarnContext(
			ctx,
			"service token exist",
			slog.String("name", s.Config.Service.TokenName),
			slog.String("role", s.Config.Service.RoleID),
			slog.String("description", s.Config.Service.TokenDesc),
		)

		token = ""
	} else {
		return "", fmt.Errorf("create: %w", err)
	}

	return token, nil
}

// OutputConfig prepares writers for outputting the service token.
func (s *Seed) OutputConfig(ctx context.Context) (*OutputConfig, error) {
	if s.Options.Output.JSON {
		return s.outputConfigJSON(ctx)
	}

	switch {
	case s.Options.Output.ServiceToken == "" || s.Options.Output.ServiceToken == "stdout":
		return s.outputConfigStdout(ctx), nil
	case strings.HasPrefix(s.Options.Output.ServiceToken, "file:"):
		path := strings.TrimPrefix(
			s.Options.Output.ServiceToken,
			"file:",
		)

		return s.outputConfigFile(ctx, path)

	default:
		return nil, fmt.Errorf(
			"%w: %v",
			ErrInvalidServiceTokenOutput,
			s.Options.Output.ServiceToken,
		)
	}
}

// Output prints or writes the generated admin token based on output options.
func (s *Seed) Output(config *OutputConfig, data *OutputData) error {
	// Output json
	if s.Options.Output.JSON {
		if err := s.outputJSON(data); err != nil {
			return fmt.Errorf("output json: %w", err)
		}

		return nil
	}

	// Output custom
	if err := s.outputCustom(config, data); err != nil {
		return fmt.Errorf("output custom: %w", err)
	}

	return nil
}

// OutputQuietWrite prints a value quietly to the given writer.
func (s *Seed) OutputQuietWrite(w io.Writer, str string) error {
	fn := fmt.Fprintln
	if w != s.Options.Output.Stdout {
		fn = fmt.Fprint
	}

	if _, err := fn(w, str); err != nil {
		return fmt.Errorf("exec: %w", err)
	}

	return nil
}

// SetOutputTokenTpl initializes the template used to render
// a one-time display of a sensitive token with a security warning.
func (s *Seed) SetOutputTokenTpl() {
	s.outputTokenTpl = template.Must(template.New("outputTokenTpl").Parse(
		`{{.Sep}}
SECURITY WARNING!

The following output contains highly sensitive information intended for the operator only.` +
			`This data is displayed ONCE and must be stored securely. Do NOT share it, commit it ` +
			`to version control, or expose it in logs, CI systems, or monitoring tools.

{{.Token}}
{{.Sep}}`,
	))
}

func (s *Seed) outputConfigJSON(
	ctx context.Context,
) (*OutputConfig, error) {
	s.Logger.InfoContext(
		ctx,
		"outputting in JSON format to stdout",
	)

	return &OutputConfig{
		ServiceTokenWriter: nil,
	}, nil
}

func (s *Seed) outputConfigStdout(ctx context.Context) *OutputConfig {
	s.Logger.InfoContext(
		ctx,
		"service token displayed in stdout",
		slog.Bool("quiet", s.Options.Output.Quiet),
	)

	return &OutputConfig{
		ServiceTokenWriter: s.Options.Output.Stdout,
	}
}

func (s *Seed) outputConfigFile(
	ctx context.Context,
	path string,
) (*OutputConfig, error) {
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, outputFileDirPerm); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}

	f, err := os.OpenFile(
		filepath.Clean(path),
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		outputFilePerm,
	)
	if err != nil {
		return nil, fmt.Errorf("create output file: %w", err)
	}

	if err := shutdown.AddHandler(
		func(ctx context.Context, _ int) error {
			errCh := make(chan error, 1)

			go func() {
				errCh <- f.Close()
			}()

			select {
			case <-ctx.Done():
				return ctx.Err()
			case err := <-errCh:
				return err
			}
		},
	); err != nil {
		return nil, fmt.Errorf("add shutdown handler: %w", err)
	}

	s.Logger.InfoContext(
		ctx,
		"service token written to file",
		slog.String("path", path),
		slog.Bool("quiet", s.Options.Output.Quiet),
	)

	return &OutputConfig{ServiceTokenWriter: f}, nil
}

func (s *Seed) outputJSON(data *OutputData) error {
	enc := json.NewEncoder(s.Options.Output.Stdout)
	if s.Options.Output.JSONPretty {
		enc.SetIndent("", "  ")
	}

	if err := enc.Encode(data); err != nil {
		return fmt.Errorf("marshal output data: %w", err)
	}

	return nil
}

func (s *Seed) outputCustom(
	config *OutputConfig,
	data *OutputData,
) error {
	if s.Options.Output.Quiet {
		var token string
		if data.ServiceToken != "" {
			token = data.ServiceToken
		} else {
			token = noServiceToken
		}

		if err := s.OutputQuietWrite(
			config.ServiceTokenWriter,
			token,
		); err != nil {
			return fmt.Errorf("output quiet print: service token: %w", err)
		}

		return nil
	}

	var token string

	if data.ServiceToken != "" {
		token = data.ServiceToken
	} else {
		token = noServiceToken
	}

	if err := s.outputTokenTpl.Execute(
		config.ServiceTokenWriter,
		outputTokenData{
			Sep:   strings.Repeat("-", termWidth()),
			Token: token,
		},
	); err != nil {
		return fmt.Errorf("template execute: %w", err)
	}

	return nil
}

func (s *Seed) newOutgoingContext(ctx context.Context) context.Context {
	return metadata.NewOutgoingContext(
		ctx,
		metadata.MD{
			"authorization": []string{"Bearer " + s.Config.Admin.Token},
		},
	)
}

// termWidth returns the terminal width or defaults to 80 if unavailable.
func termWidth() int {
	defaultWidth := 80

	fd := os.Stderr.Fd()
	if uint64(fd) > uint64(^uint(0)>>1) {
		return defaultWidth
	}

	width, _, err := term.GetSize(int(fd))
	if err != nil || width <= 0 {
		width = defaultWidth
	}

	return width
}
