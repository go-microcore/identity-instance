// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package seed

import (
	"strings"

	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

const (
	// DefaultServiceName is the default name of the seed service.
	DefaultServiceName = "microcore.dev/service/identity/instance/seed"

	// DefaultServiceRoleID is the unique identifier for the system service role.
	DefaultServiceRoleID = "identity-instance"

	// DefaultServiceRoleName is the display name for the system service role.
	DefaultServiceRoleName = "Identity service"

	// DefaultServiceRoleDesc provides a detailed description of the system service role.
	DefaultServiceRoleDesc = "A system service role required for the operation of the service.  " +
		"This role includes the minimal set of permissions necessary for the service to function correctly."

	// DefaultServiceTokenName is the unique name for the system service token.
	DefaultServiceTokenName = "identity-instance"

	// DefaultServiceTokenDesc provides a detailed description of the system service token.
	DefaultServiceTokenDesc = "A system token required for the service to operate. This token includes " +
		"the minimal set of permissions necessary for the service to function correctly. It is issued only " +
		"once, cannot be viewed again, and must be kept strictly confidential."

	// Users

	// DefaultUsersRoleID is the unique identifiers for the standard user role.
	DefaultUsersRoleID = "user"

	// DefaultUsersRoleName is the display name for the standard user role.
	DefaultUsersRoleName = "User"

	// DefaultUsersRoleDesc provides a detailed description of the standard user role.
	DefaultUsersRoleDesc = "A role used for registering new users. It is not a privileged role and provides only " +
		"the basic permissions required for user operations. It does not grant access to administrative or system functions."

	// Admin

	// DefaultAdminUsername is the default username for the initial administrator account.
	DefaultAdminUsername = "admin"

	// DefaultAdminEmail is the default email address for the initial administrator account.
	DefaultAdminEmail = "root@microcore.dev"

	// DefaultAdminPassword is the default password for the initial administrator account.
	DefaultAdminPassword = "P@ssw0rd"

	// DefaultAdminRoles defines the default roles assigned to the initial administrator account.
	DefaultAdminRoles = "admin" // Example: admin,other

	// Telemetry

	// DefaultTelemetryEnabled is the default value for enabling telemetry.
	DefaultTelemetryEnabled = false

	// DefaultTelemetryServer is the default telemetry server address.
	DefaultTelemetryServer = "localhost:4317"

	// Messaging

	// DefaultMessagingTransport is the default messaging transport.
	DefaultMessagingTransport = "redis"

	// Kafka

	// DefaultKafkaBrokers is the default Kafka brokers.
	DefaultKafkaBrokers = "localhost:9092"

	// Nats

	// DefaultNatsURL is the default NATS URL.
	DefaultNatsURL = "localhost:4222"

	// Redis

	// DefaultRedisAddr is the default Redis address.
	DefaultRedisAddr = "localhost:6379"

	// DefaultRedisPassword is the default Redis password.
	DefaultRedisPassword = "password"

	// DefaultRedisDB is the default Redis database number.
	DefaultRedisDB = 0

	// Postgres

	// DefaultPostgresHost is the default Postgres host.
	DefaultPostgresHost = "localhost"

	// DefaultPostgresPort is the default Postgres port.
	DefaultPostgresPort = "5432"

	// DefaultPostgresUser is the default Postgres user.
	DefaultPostgresUser = "postgres"

	// DefaultPostgresPassword is the default Postgres password.
	DefaultPostgresPassword = "password"

	// DefaultPostgresDB is the default Postgres database name.
	DefaultPostgresDB = "postgres"

	// DefaultPostgresSSL is the default Postgres SSL mode.
	DefaultPostgresSSL = "disable"

	// Auth

	// DefaultAuthServiceServer is the default auth service server endpoint.
	DefaultAuthServiceServer = "localhost:8080"

	// Notification

	// DefaultNotificationServiceServer is the default notification service server endpoint.
	DefaultNotificationServiceServer = "localhost:8080"

	// DefaultNotificationServiceFolderName is the folder name for identity-related notification templates.
	DefaultNotificationServiceFolderName = "Identity"

	// DefaultNotificationServiceFolderDesc is the description for the notification template folder.
	DefaultNotificationServiceFolderDesc = "System catalog for Identity microservice"

	//

	// DefaultNotificationSigninVerificationTemplateID is the internal name for the signin
	// verification notification template id.
	DefaultNotificationSigninVerificationTemplateID = "identity-signin-verification"

	// DefaultNotificationSigninVerificationTemplateName is the internal name for the signin
	// verification notification template name.
	DefaultNotificationSigninVerificationTemplateName = "Signin verification"

	// DefaultNotificationSigninVerificationTemplateDesc is the description for the signin
	// verification notification template.
	DefaultNotificationSigninVerificationTemplateDesc = "Template for signin verification"

	// DefaultNotificationSigninVerificationTemplateEmailSubject is the email subject for
	// signin verification template.
	DefaultNotificationSigninVerificationTemplateEmailSubject = "Signin Requires Verification"

	// DefaultNotificationSigninVerificationTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationSigninVerificationTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSigninVerificationTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationSigninVerificationTemplateEmailName = "Microcore"

	// DefaultNotificationSigninVerificationTemplateTelegramParseMode is the telegram parse
	// mode for signin verification template.
	DefaultNotificationSigninVerificationTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationSigninCompleteTemplateID is the internal name for the signin complete
	// notification template id.
	DefaultNotificationSigninCompleteTemplateID = "identity-signin-complete"

	// DefaultNotificationSigninCompleteTemplateName is the internal name for the signin complete
	// notification template name.
	DefaultNotificationSigninCompleteTemplateName = "Signin complete"

	// DefaultNotificationSigninCompleteTemplateDesc is the description for the signin complete
	// notification template.
	DefaultNotificationSigninCompleteTemplateDesc = "Template for signin complete"

	// DefaultNotificationSigninCompleteTemplateEmailSubject is the email subject for signin
	// complete template.
	DefaultNotificationSigninCompleteTemplateEmailSubject = "Successful Login from a New Device"

	// DefaultNotificationSigninCompleteTemplateEmailFrom is the sender email address for system
	// notifications.
	DefaultNotificationSigninCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSigninCompleteTemplateEmailName is the sender display name for system
	// \notifications.
	DefaultNotificationSigninCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationSigninCompleteTemplateTelegramParseMode is the telegram parse mode
	// for signin complete template.
	DefaultNotificationSigninCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationSigninEmailChallengeTemplateID is the internal name for the signin
	// email challenge notification template id.
	DefaultNotificationSigninEmailChallengeTemplateID = "identity-signin-email-challenge"

	// DefaultNotificationSigninEmailChallengeTemplateName is the internal name for the signin
	// email challenge notification template name.
	DefaultNotificationSigninEmailChallengeTemplateName = "Signin email challenge"

	// DefaultNotificationSigninEmailChallengeTemplateDesc is the description for the signin
	// email challenge notification template.
	DefaultNotificationSigninEmailChallengeTemplateDesc = "Template for signin email challenge"

	// DefaultNotificationSigninEmailChallengeTemplateEmailSubject is the email subject for
	// signin email challenge template.
	DefaultNotificationSigninEmailChallengeTemplateEmailSubject = "Sign-In Verification Required"

	// DefaultNotificationSigninEmailChallengeTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationSigninEmailChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSigninEmailChallengeTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationSigninEmailChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationSigninEmailChallengeTemplateTelegramParseMode is the telegram parse
	// mode for signin email challenge template.
	DefaultNotificationSigninEmailChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationSigninMFAEmailChallengeTemplateID is the internal name for the signin
	// mfa email challenge notification template id.
	DefaultNotificationSigninMFAEmailChallengeTemplateID = "identity-signin-mfa-email-challenge"

	// DefaultNotificationSigninMFAEmailChallengeTemplateName is the internal name for the signin
	// mfa email challenge notification template name.
	DefaultNotificationSigninMFAEmailChallengeTemplateName = "Signin MFA email challenge"

	// DefaultNotificationSigninMFAEmailChallengeTemplateDesc is the description for the signin mfa
	// email challenge notification template.
	DefaultNotificationSigninMFAEmailChallengeTemplateDesc = "Template for signin MFA email challenge"

	// DefaultNotificationSigninMFAEmailChallengeTemplateEmailSubject is the email subject for
	// signin mfa email challenge template.
	DefaultNotificationSigninMFAEmailChallengeTemplateEmailSubject = "Two-Factor Authentication Verification Required"

	// DefaultNotificationSigninMFAEmailChallengeTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationSigninMFAEmailChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSigninMFAEmailChallengeTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationSigninMFAEmailChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationSigninMFAEmailChallengeTemplateTelegramParseMode is the telegram parse
	// mode for signin mfa email challenge template.
	DefaultNotificationSigninMFAEmailChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationSigninMFATelegramChallengeTemplateID is the internal name for the signin
	// mfa telegram challenge notification template id.
	DefaultNotificationSigninMFATelegramChallengeTemplateID = "identity-signin-mfa-telegram-challenge"

	// DefaultNotificationSigninMFATelegramChallengeTemplateName is the internal name for the signin
	// mfa telegram challenge notification template name.
	DefaultNotificationSigninMFATelegramChallengeTemplateName = "Signin MFA telegram challenge"

	// DefaultNotificationSigninMFATelegramChallengeTemplateDesc is the description for the signin
	// mfa telegram challenge notification template.
	DefaultNotificationSigninMFATelegramChallengeTemplateDesc = "Template for signin MFA telegram challenge"

	// DefaultNotificationSigninMFATelegramChallengeTemplateEmailSubject is the email subject for
	// signin mfa telegram challenge template.
	DefaultNotificationSigninMFATelegramChallengeTemplateEmailSubject = "Two-Factor Authentication Verification Required"

	// DefaultNotificationSigninMFATelegramChallengeTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationSigninMFATelegramChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSigninMFATelegramChallengeTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationSigninMFATelegramChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationSigninMFATelegramChallengeTemplateTelegramParseMode is the telegram parse
	// mode for signin mfa telegram challenge template.
	DefaultNotificationSigninMFATelegramChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationSignupChallengeTemplateID is the internal name for the signup challenge
	// notification template id.
	DefaultNotificationSignupChallengeTemplateID = "identity-signup-challenge"

	// DefaultNotificationSignupChallengeTemplateName is the internal name for the signup challenge
	// notification template name.
	DefaultNotificationSignupChallengeTemplateName = "Signup challenge"

	// DefaultNotificationSignupChallengeTemplateDesc is the description for the signup challenge
	// notification template.
	DefaultNotificationSignupChallengeTemplateDesc = "Template for signup challenge"

	// DefaultNotificationSignupChallengeTemplateEmailSubject is the email subject for signup
	// challenge template.
	DefaultNotificationSignupChallengeTemplateEmailSubject = "Account Registration Verification Required"

	// DefaultNotificationSignupChallengeTemplateEmailFrom is the sender email address for system
	// notifications.
	DefaultNotificationSignupChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSignupChallengeTemplateEmailName is the sender display name for system
	// notifications.
	DefaultNotificationSignupChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationSignupChallengeTemplateTelegramParseMode is the telegram parse mode for
	// signup challenge template.
	DefaultNotificationSignupChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationSignupCompleteTemplateID is the internal name for the signup complete
	// notification template id.
	DefaultNotificationSignupCompleteTemplateID = "identity-signup-complete"

	// DefaultNotificationSignupCompleteTemplateName is the internal name for the signup complete
	// notification template name.
	DefaultNotificationSignupCompleteTemplateName = "Signup complete"

	// DefaultNotificationSignupCompleteTemplateDesc is the description for the signup complete
	// notification template.
	DefaultNotificationSignupCompleteTemplateDesc = "Template for signup complete"

	// DefaultNotificationSignupCompleteTemplateEmailSubject is the email subject for signup complete
	// template.
	DefaultNotificationSignupCompleteTemplateEmailSubject = "Successful create new account"

	// DefaultNotificationSignupCompleteTemplateEmailFrom is the sender email address for system
	// notifications.
	DefaultNotificationSignupCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationSignupCompleteTemplateEmailName is the sender display name for system
	// notifications.
	DefaultNotificationSignupCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationSignupCompleteTemplateTelegramParseMode is the telegram parse mode for signup
	// complete template.
	DefaultNotificationSignupCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationChangePasswordChallengeTemplateID is the internal name for the change password
	// challenge notification template id.
	DefaultNotificationChangePasswordChallengeTemplateID = "identity-change-password-challenge"

	// DefaultNotificationChangePasswordChallengeTemplateName is the internal name for the change
	// password challenge notification template name.
	DefaultNotificationChangePasswordChallengeTemplateName = "Change password challenge"

	// DefaultNotificationChangePasswordChallengeTemplateDesc is the description for the change password
	// challenge notification template.
	DefaultNotificationChangePasswordChallengeTemplateDesc = "Template for change password challenge"

	// DefaultNotificationChangePasswordChallengeTemplateEmailSubject is the email subject for change
	// password challenge template.
	DefaultNotificationChangePasswordChallengeTemplateEmailSubject = "Password Change Verification Required"

	// DefaultNotificationChangePasswordChallengeTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationChangePasswordChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationChangePasswordChallengeTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationChangePasswordChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationChangePasswordChallengeTemplateTelegramParseMode is the telegram parse mode
	// for change password challenge template.
	DefaultNotificationChangePasswordChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationChangePasswordCompleteTemplateID is the internal name for the change password
	// complete notification template id.
	DefaultNotificationChangePasswordCompleteTemplateID = "identity-change-password-complete"

	// DefaultNotificationChangePasswordCompleteTemplateName is the internal name for the change password
	// complete notification template name.
	DefaultNotificationChangePasswordCompleteTemplateName = "Change password complete"

	// DefaultNotificationChangePasswordCompleteTemplateDesc is the description for the change password
	// complete notification template.
	DefaultNotificationChangePasswordCompleteTemplateDesc = "Template for change password complete"

	// DefaultNotificationChangePasswordCompleteTemplateEmailSubject is the email subject for change
	// password complete template.
	DefaultNotificationChangePasswordCompleteTemplateEmailSubject = "Password Successfully Changed"

	// DefaultNotificationChangePasswordCompleteTemplateEmailFrom is the sender email address for system
	// notifications.
	DefaultNotificationChangePasswordCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationChangePasswordCompleteTemplateEmailName is the sender display name for system
	// notifications.
	DefaultNotificationChangePasswordCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationChangePasswordCompleteTemplateTelegramParseMode is the telegram parse mode for
	// change password complete template.
	DefaultNotificationChangePasswordCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateEmailChannelChallengeTemplateID is the internal name for the create email
	// channel challenge notification template id.
	DefaultNotificationCreateEmailChannelChallengeTemplateID = "identity-create-email-channel-challenge"

	// DefaultNotificationCreateEmailChannelChallengeTemplateName is the internal name for the create email
	// channel challenge notification template name.
	DefaultNotificationCreateEmailChannelChallengeTemplateName = "Create email channel challenge"

	// DefaultNotificationCreateEmailChannelChallengeTemplateDesc is the description for the create email
	// channel challenge notification template.
	DefaultNotificationCreateEmailChannelChallengeTemplateDesc = "Template for create email channel challenge"

	// DefaultNotificationCreateEmailChannelChallengeTemplateEmailSubject is the email subject for create
	// email channel challenge template.
	DefaultNotificationCreateEmailChannelChallengeTemplateEmailSubject = "Email Channel Verification Required"

	// DefaultNotificationCreateEmailChannelChallengeTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationCreateEmailChannelChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateEmailChannelChallengeTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationCreateEmailChannelChallengeTemplateEmailName = "Microcore"

	//

	// DefaultNotificationCreateEmailChannelCompleteTemplateID is the internal name for the create email
	// channel complete notification template id.
	DefaultNotificationCreateEmailChannelCompleteTemplateID = "identity-create-email-channel-complete"

	// DefaultNotificationCreateEmailChannelCompleteTemplateName is the internal name for the create email
	// channel complete notification template name.
	DefaultNotificationCreateEmailChannelCompleteTemplateName = "Create email channel complete"

	// DefaultNotificationCreateEmailChannelCompleteTemplateDesc is the description for the create email
	// channel complete notification template.
	DefaultNotificationCreateEmailChannelCompleteTemplateDesc = "Template for create email channel complete"

	// DefaultNotificationCreateEmailChannelCompleteTemplateEmailSubject is the email subject for create
	// email channel complete template.
	DefaultNotificationCreateEmailChannelCompleteTemplateEmailSubject = "Email Channel Successfully Created"

	// DefaultNotificationCreateEmailChannelCompleteTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationCreateEmailChannelCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateEmailChannelCompleteTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationCreateEmailChannelCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationCreateEmailChannelCompleteTemplateTelegramParseMode is the telegram parse mode
	// for create email channel complete template.
	DefaultNotificationCreateEmailChannelCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationUpdateEmailChannelChallengeTemplateID is the internal name for the update email
	// channel challenge notification template id.
	DefaultNotificationUpdateEmailChannelChallengeTemplateID = "identity-update-email-channel-challenge"

	// DefaultNotificationUpdateEmailChannelChallengeTemplateName is the internal name for the update email
	// channel challenge notification template name.
	DefaultNotificationUpdateEmailChannelChallengeTemplateName = "Update email channel challenge"

	// DefaultNotificationUpdateEmailChannelChallengeTemplateDesc is the description for the update email
	// channel challenge notification template.
	DefaultNotificationUpdateEmailChannelChallengeTemplateDesc = "Template for update email channel challenge"

	// DefaultNotificationUpdateEmailChannelChallengeTemplateEmailSubject is the email subject for update
	// email channel challenge template.
	DefaultNotificationUpdateEmailChannelChallengeTemplateEmailSubject = "Email Channel Verification Required"

	// DefaultNotificationUpdateEmailChannelChallengeTemplateEmailFrom is the sender email address for system
	// notifications.
	DefaultNotificationUpdateEmailChannelChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationUpdateEmailChannelChallengeTemplateEmailName is the sender display name for system
	// notifications.
	DefaultNotificationUpdateEmailChannelChallengeTemplateEmailName = "Microcore"

	//

	// DefaultNotificationUpdateEmailChannelCompleteTemplateID is the internal name for the update email
	// channel complete notification template id.
	DefaultNotificationUpdateEmailChannelCompleteTemplateID = "identity-update-email-channel-complete"

	// DefaultNotificationUpdateEmailChannelCompleteTemplateName is the internal name for the update email
	// channel complete notification template name.
	DefaultNotificationUpdateEmailChannelCompleteTemplateName = "Update email channel complete"

	// DefaultNotificationUpdateEmailChannelCompleteTemplateDesc is the description for the update email
	// channel complete notification template.
	DefaultNotificationUpdateEmailChannelCompleteTemplateDesc = "Template for update email channel complete"

	// DefaultNotificationUpdateEmailChannelCompleteTemplateEmailSubject is the email subject for update
	// email channel complete template.
	DefaultNotificationUpdateEmailChannelCompleteTemplateEmailSubject = "Email Channel Successfully Updated"

	// DefaultNotificationUpdateEmailChannelCompleteTemplateEmailFrom is the sender email address for system
	// notifications.
	DefaultNotificationUpdateEmailChannelCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationUpdateEmailChannelCompleteTemplateEmailName is the sender display name for system
	// notifications.
	DefaultNotificationUpdateEmailChannelCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationUpdateEmailChannelCompleteTemplateTelegramParseMode is the telegram parse mode for
	// update email channel complete template.
	DefaultNotificationUpdateEmailChannelCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteEmailChannelChallengeTemplateID is the internal name for the delete email
	// channel challenge notification template id.
	DefaultNotificationDeleteEmailChannelChallengeTemplateID = "identity-delete-email-channel-challenge"

	// DefaultNotificationDeleteEmailChannelChallengeTemplateName is the internal name for the delete email
	// channel challenge notification template name.
	DefaultNotificationDeleteEmailChannelChallengeTemplateName = "Delete email channel challenge"

	// DefaultNotificationDeleteEmailChannelChallengeTemplateDesc is the description for the delete email
	// channel challenge notification template.
	DefaultNotificationDeleteEmailChannelChallengeTemplateDesc = "Template for delete email channel challenge"

	// DefaultNotificationDeleteEmailChannelChallengeTemplateEmailSubject is the email subject for delete
	// email channel challenge template.
	DefaultNotificationDeleteEmailChannelChallengeTemplateEmailSubject = "Email Channel Verification Required"

	// DefaultNotificationDeleteEmailChannelChallengeTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationDeleteEmailChannelChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteEmailChannelChallengeTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationDeleteEmailChannelChallengeTemplateEmailName = "Microcore"

	//

	// DefaultNotificationDeleteEmailChannelCompleteTemplateID is the internal name for the delete
	// email channel complete notification template id.
	DefaultNotificationDeleteEmailChannelCompleteTemplateID = "identity-delete-email-channel-complete"

	// DefaultNotificationDeleteEmailChannelCompleteTemplateName is the internal name for the delete
	// email channel complete notification template name.
	DefaultNotificationDeleteEmailChannelCompleteTemplateName = "Delete email channel complete"

	// DefaultNotificationDeleteEmailChannelCompleteTemplateDesc is the description for the delete
	// email channel complete notification template.
	DefaultNotificationDeleteEmailChannelCompleteTemplateDesc = "Template for delete email channel complete"

	// DefaultNotificationDeleteEmailChannelCompleteTemplateEmailSubject is the email subject for
	// delete email channel complete template.
	DefaultNotificationDeleteEmailChannelCompleteTemplateEmailSubject = "Email Channel Successfully Deleted"

	// DefaultNotificationDeleteEmailChannelCompleteTemplateEmailFrom is the sender email address for
	// system notifications.
	DefaultNotificationDeleteEmailChannelCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteEmailChannelCompleteTemplateEmailName is the sender display name for
	// system notifications.
	DefaultNotificationDeleteEmailChannelCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationDeleteEmailChannelCompleteTemplateTelegramParseMode is the telegram parse
	// mode for delete email channel complete template.
	DefaultNotificationDeleteEmailChannelCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateTelegramChannelChallengeTemplateID is the internal name for the create
	// telegram channel challenge notification template id.
	DefaultNotificationCreateTelegramChannelChallengeTemplateID = "identity-create-telegram-channel-challenge"

	// DefaultNotificationCreateTelegramChannelChallengeTemplateName is the internal name for the
	// create telegram channel challenge notification template name.
	DefaultNotificationCreateTelegramChannelChallengeTemplateName = "Create telegram channel challenge"

	// DefaultNotificationCreateTelegramChannelChallengeTemplateDesc is the description for the create
	// telegram channel challenge notification template.
	DefaultNotificationCreateTelegramChannelChallengeTemplateDesc = "Template for create telegram channel challenge"

	// DefaultNotificationCreateTelegramChannelChallengeTemplateTelegramParseMode is the telegram parse
	// mode for create telegram channel challenge template.
	DefaultNotificationCreateTelegramChannelChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateTelegramChannelCompleteTemplateID is the internal name for the create
	// telegram channel complete notification template id.
	DefaultNotificationCreateTelegramChannelCompleteTemplateID = "identity-create-telegram-channel-complete"

	// DefaultNotificationCreateTelegramChannelCompleteTemplateName is the internal name for the
	// create telegram channel complete notification template name.
	DefaultNotificationCreateTelegramChannelCompleteTemplateName = "Create telegram channel complete"

	// DefaultNotificationCreateTelegramChannelCompleteTemplateDesc is the description for the create
	// telegram channel complete notification template.
	DefaultNotificationCreateTelegramChannelCompleteTemplateDesc = "Template for create telegram channel complete"

	// DefaultNotificationCreateTelegramChannelCompleteTemplateEmailSubject is the telegram subject
	// for create telegram channel complete template.
	DefaultNotificationCreateTelegramChannelCompleteTemplateEmailSubject = "Telegram Channel Successfully Created"

	// DefaultNotificationCreateTelegramChannelCompleteTemplateEmailFrom is the sender telegram
	// address for system notifications.
	DefaultNotificationCreateTelegramChannelCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateTelegramChannelCompleteTemplateEmailName is the sender display name
	// for system notifications.
	DefaultNotificationCreateTelegramChannelCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationCreateTelegramChannelCompleteTemplateTelegramParseMode is the telegram parse
	// mode for create telegram channel complete template.
	DefaultNotificationCreateTelegramChannelCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationUpdateTelegramChannelChallengeTemplateID is the internal name for the
	// update telegram channel challenge notification template id.
	DefaultNotificationUpdateTelegramChannelChallengeTemplateID = "identity-update-telegram-channel-challenge"

	// DefaultNotificationUpdateTelegramChannelChallengeTemplateName is the internal name for the
	// update telegram channel challenge notification template name.
	DefaultNotificationUpdateTelegramChannelChallengeTemplateName = "Update telegram channel challenge"

	// DefaultNotificationUpdateTelegramChannelChallengeTemplateDesc is the description for the
	// update telegram channel challenge notification template.
	DefaultNotificationUpdateTelegramChannelChallengeTemplateDesc = "Template for update telegram channel challenge"

	// DefaultNotificationUpdateTelegramChannelChallengeTemplateTelegramParseMode is the telegram
	// parse mode for update telegram channel challenge template.
	DefaultNotificationUpdateTelegramChannelChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateID is the internal name for the
	// update telegram channel complete notification template id.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateID = "identity-update-telegram-channel-complete"

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateName is the internal name for the
	// update telegram channel complete notification template name.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateName = "Update telegram channel complete"

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateDesc is the description for the
	// update telegram channel complete notification template.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateDesc = "Template for update telegram channel complete"

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailSubject is the telegram subject
	// for update telegram channel complete template.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailSubject = "Telegram Channel Successfully Updated"

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailFrom is the sender telegram
	// address for system notifications.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailName is the sender display
	// name for system notifications.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationUpdateTelegramChannelCompleteTemplateTelegramParseMode is the telegram
	// parse mode for update telegram channel complete template.
	DefaultNotificationUpdateTelegramChannelCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteTelegramChannelChallengeTemplateID is the internal name for the
	// delete telegram channel challenge notification template id.
	DefaultNotificationDeleteTelegramChannelChallengeTemplateID = "identity-delete-telegram-channel-challenge"

	// DefaultNotificationDeleteTelegramChannelChallengeTemplateName is the internal name for the
	// delete telegram channel challenge notification template name.
	DefaultNotificationDeleteTelegramChannelChallengeTemplateName = "Delete telegram channel challenge"

	// DefaultNotificationDeleteTelegramChannelChallengeTemplateDesc is the description for the
	// delete telegram channel challenge notification template.
	DefaultNotificationDeleteTelegramChannelChallengeTemplateDesc = "Template for delete telegram channel challenge"

	// DefaultNotificationDeleteTelegramChannelChallengeTemplateTelegramParseMode is the telegram
	// parse mode for delete telegram channel challenge template.
	DefaultNotificationDeleteTelegramChannelChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateID is the internal name for the
	// delete telegram channel complete notification template id.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateID = "identity-delete-telegram-channel-complete"

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateName is the internal name for the
	// delete telegram channel complete notification template name.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateName = "Delete telegram channel complete"

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateDesc is the description for the
	// delete telegram channel complete notification template.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateDesc = "Template for delete telegram channel complete"

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailSubject is the telegram subject
	// for delete telegram channel complete template.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailSubject = "Telegram Channel Successfully Deleted"

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailFrom is the sender telegram
	// address for system notifications.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailName is the sender display name
	// for system notifications.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailName = "Microcore"

	// DefaultNotificationDeleteTelegramChannelCompleteTemplateTelegramParseMode is the telegram
	// parse mode for delete telegram channel complete template.
	DefaultNotificationDeleteTelegramChannelCompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateID is the internal name for
	// the create authenticator mfa complete notification template id.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateID = "identity-create-authenticator-mfa-complete"

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateName is the internal name for
	// the create authenticator mfa complete notification template name.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateName = "Create authenticator MFA complete"

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateDesc is the description for
	// the create authenticator mfa complete notification template.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateDesc = "Template for create authenticator MFA complete"

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailSubject is the email
	// subject for create authenticator mfa complete template.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailSubject = "Authenticator MFA Successfully Created"

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailFrom is the sender
	// email address for system notifications.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailName is the sender
	// display name for system notifications.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailName = "Microcore"

	// DefaultNotificationCreateAuthenticatorMFACompleteTemplateTelegramParseMode is the
	// telegram parse mode for create authenticator mfa complete template.
	DefaultNotificationCreateAuthenticatorMFACompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateID is the internal name
	// for the delete authenticator mfa complete notification template id.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateID = "identity-delete-authenticator-mfa-complete"

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateName is the internal name
	// for the delete authenticator mfa complete notification template name.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateName = "Delete authenticator MFA complete"

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateDesc is the description for
	// the delete authenticator mfa complete notification template.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateDesc = "Template for delete authenticator MFA complete"

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailSubject is the email
	// subject for delete authenticator mfa complete template.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailSubject = "Authenticator MFA Successfully Deleted"

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailFrom is the sender
	// email address for system notifications.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailName is the sender
	// display name for system notifications.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailName = "Microcore"

	// DefaultNotificationDeleteAuthenticatorMFACompleteTemplateTelegramParseMode is the
	// telegram parse mode for delete authenticator mfa complete template.
	DefaultNotificationDeleteAuthenticatorMFACompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateEmailMFAChallengeTemplateID is the internal name for the
	// create email mfa challenge notification template id.
	DefaultNotificationCreateEmailMFAChallengeTemplateID = "identity-create-email-mfa-challenge"

	// DefaultNotificationCreateEmailMFAChallengeTemplateName is the internal name for the
	// create email mfa challenge notification template name.
	DefaultNotificationCreateEmailMFAChallengeTemplateName = "Create email MFA challenge"

	// DefaultNotificationCreateEmailMFAChallengeTemplateDesc is the description for the
	// create email mfa challenge notification template.
	DefaultNotificationCreateEmailMFAChallengeTemplateDesc = "Template for create email MFA challenge"

	// DefaultNotificationCreateEmailMFAChallengeTemplateEmailSubject is the email subject
	// for create email mfa challenge template.
	DefaultNotificationCreateEmailMFAChallengeTemplateEmailSubject = "Email MFA Verification Required"

	// DefaultNotificationCreateEmailMFAChallengeTemplateEmailFrom is the sender email
	// address for system notifications.
	DefaultNotificationCreateEmailMFAChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateEmailMFAChallengeTemplateEmailName is the sender display name
	// for system notifications.
	DefaultNotificationCreateEmailMFAChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationCreateEmailMFAChallengeTemplateTelegramParseMode is the telegram
	// parse mode for create email mfa challenge template.
	DefaultNotificationCreateEmailMFAChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateEmailMFACompleteTemplateID is the internal name for the
	// create email mfa complete notification template id.
	DefaultNotificationCreateEmailMFACompleteTemplateID = "identity-create-email-mfa-complete"

	// DefaultNotificationCreateEmailMFACompleteTemplateName is the internal name for the
	// create email mfa complete notification template name.
	DefaultNotificationCreateEmailMFACompleteTemplateName = "Create email MFA complete"

	// DefaultNotificationCreateEmailMFACompleteTemplateDesc is the description for the
	// create email mfa complete notification template.
	DefaultNotificationCreateEmailMFACompleteTemplateDesc = "Template for create email MFA complete"

	// DefaultNotificationCreateEmailMFACompleteTemplateEmailSubject is the email subject
	// for create email mfa complete template.
	DefaultNotificationCreateEmailMFACompleteTemplateEmailSubject = "Email MFA Successfully Created"

	// DefaultNotificationCreateEmailMFACompleteTemplateEmailFrom is the sender email
	// address for system notifications.
	DefaultNotificationCreateEmailMFACompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateEmailMFACompleteTemplateEmailName is the sender display name
	// for system notifications.
	DefaultNotificationCreateEmailMFACompleteTemplateEmailName = "Microcore"

	// DefaultNotificationCreateEmailMFACompleteTemplateTelegramParseMode is the telegram
	// parse mode for create email mfa complete template.
	DefaultNotificationCreateEmailMFACompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteEmailMFAChallengeTemplateID is the internal name for the
	// delete email mfa challenge notification template id.
	DefaultNotificationDeleteEmailMFAChallengeTemplateID = "identity-delete-email-mfa-challenge"

	// DefaultNotificationDeleteEmailMFAChallengeTemplateName is the internal name for the
	// delete email mfa challenge notification template name.
	DefaultNotificationDeleteEmailMFAChallengeTemplateName = "Delete email MFA challenge"

	// DefaultNotificationDeleteEmailMFAChallengeTemplateDesc is the description for the
	// delete email mfa challenge notification template.
	DefaultNotificationDeleteEmailMFAChallengeTemplateDesc = "Template for delete email MFA challenge"

	// DefaultNotificationDeleteEmailMFAChallengeTemplateEmailSubject is the email subject
	// for delete email mfa challenge template.
	DefaultNotificationDeleteEmailMFAChallengeTemplateEmailSubject = "Email MFA Verification Required"

	// DefaultNotificationDeleteEmailMFAChallengeTemplateEmailFrom is the sender email
	// address for system notifications.
	DefaultNotificationDeleteEmailMFAChallengeTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteEmailMFAChallengeTemplateEmailName is the sender display
	// name for system notifications.
	DefaultNotificationDeleteEmailMFAChallengeTemplateEmailName = "Microcore"

	// DefaultNotificationDeleteEmailMFAChallengeTemplateTelegramParseMode is the telegram
	// parse mode for delete email mfa challenge template.
	DefaultNotificationDeleteEmailMFAChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteEmailMFACompleteTemplateID is the internal name for the
	// delete email mfa complete notification template id.
	DefaultNotificationDeleteEmailMFACompleteTemplateID = "identity-delete-email-mfa-complete"

	// DefaultNotificationDeleteEmailMFACompleteTemplateName is the internal name for the
	// delete email mfa complete notification template name.
	DefaultNotificationDeleteEmailMFACompleteTemplateName = "Delete email MFA complete"

	// DefaultNotificationDeleteEmailMFACompleteTemplateDesc is the description for the
	// delete email mfa complete notification template.
	DefaultNotificationDeleteEmailMFACompleteTemplateDesc = "Template for delete email MFA complete"

	// DefaultNotificationDeleteEmailMFACompleteTemplateEmailSubject is the email subject
	// for delete email mfa complete template.
	DefaultNotificationDeleteEmailMFACompleteTemplateEmailSubject = "Email MFA Successfully Deleted"

	// DefaultNotificationDeleteEmailMFACompleteTemplateEmailFrom is the sender email
	// address for system notifications.
	DefaultNotificationDeleteEmailMFACompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteEmailMFACompleteTemplateEmailName is the sender display
	// name for system notifications.
	DefaultNotificationDeleteEmailMFACompleteTemplateEmailName = "Microcore"

	// DefaultNotificationDeleteEmailMFACompleteTemplateTelegramParseMode is the telegram
	// parse mode for delete email mfa complete template.
	DefaultNotificationDeleteEmailMFACompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateTelegramMFAChallengeTemplateID is the internal name for the
	// create telegram mfa challenge notification template id.
	DefaultNotificationCreateTelegramMFAChallengeTemplateID = "identity-create-telegram-mfa-challenge"

	// DefaultNotificationCreateTelegramMFAChallengeTemplateName is the internal name for
	// the create telegram mfa challenge notification template name.
	DefaultNotificationCreateTelegramMFAChallengeTemplateName = "Create telegram MFA challenge"

	// DefaultNotificationCreateTelegramMFAChallengeTemplateDesc is the description for the
	// create telegram mfa challenge notification template.
	DefaultNotificationCreateTelegramMFAChallengeTemplateDesc = "Template for create telegram MFA challenge"

	// DefaultNotificationCreateTelegramMFAChallengeTemplateTelegramParseMode is the telegram
	// parse mode for create telegram mfa challenge template.
	DefaultNotificationCreateTelegramMFAChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationCreateTelegramMFACompleteTemplateID is the internal name for the
	// create telegram mfa complete notification template id.
	DefaultNotificationCreateTelegramMFACompleteTemplateID = "identity-create-telegram-mfa-complete"

	// DefaultNotificationCreateTelegramMFACompleteTemplateName is the internal name for the
	// create telegram mfa complete notification template name.
	DefaultNotificationCreateTelegramMFACompleteTemplateName = "Create telegram MFA complete"

	// DefaultNotificationCreateTelegramMFACompleteTemplateDesc is the description for the
	// create emtelegramail mfa complete notification template.
	DefaultNotificationCreateTelegramMFACompleteTemplateDesc = "Template for create telegram MFA complete"

	// DefaultNotificationCreateTelegramMFACompleteTemplateEmailSubject is the email subject
	// for create telegram mfa complete template.
	DefaultNotificationCreateTelegramMFACompleteTemplateEmailSubject = "Telegram MFA Successfully Created"

	// DefaultNotificationCreateTelegramMFACompleteTemplateEmailFrom is the sender email
	// address for system notifications.
	DefaultNotificationCreateTelegramMFACompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationCreateTelegramMFACompleteTemplateEmailName is the sender display
	// name for system notifications.
	DefaultNotificationCreateTelegramMFACompleteTemplateEmailName = "Microcore"

	// DefaultNotificationCreateTelegramMFACompleteTemplateTelegramParseMode is the telegram
	// parse mode for create telegram mfa complete template.
	DefaultNotificationCreateTelegramMFACompleteTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteTelegramMFAChallengeTemplateID is the internal name for the
	// delete telegram mfa challenge notification template id.
	DefaultNotificationDeleteTelegramMFAChallengeTemplateID = "identity-delete-telegram-mfa-challenge"

	// DefaultNotificationDeleteTelegramMFAChallengeTemplateName is the internal name for the
	// delete telegram mfa challenge notification template name.
	DefaultNotificationDeleteTelegramMFAChallengeTemplateName = "Delete telegram MFA challenge"

	// DefaultNotificationDeleteTelegramMFAChallengeTemplateDesc is the description for the
	// delete telegram mfa challenge notification template.
	DefaultNotificationDeleteTelegramMFAChallengeTemplateDesc = "Template for delete telegram MFA challenge"

	// DefaultNotificationDeleteTelegramMFAChallengeTemplateTelegramParseMode is the telegram
	// parse mode for delete telegram mfa challenge template.
	DefaultNotificationDeleteTelegramMFAChallengeTemplateTelegramParseMode = "HTML"

	//

	// DefaultNotificationDeleteTelegramMFACompleteTemplateID is the internal name for the
	// delete telegram mfa complete notification template id.
	DefaultNotificationDeleteTelegramMFACompleteTemplateID = "identity-delete-telegram-mfa-complete"

	// DefaultNotificationDeleteTelegramMFACompleteTemplateName is the internal name for the
	// delete telegram mfa complete notification template name.
	DefaultNotificationDeleteTelegramMFACompleteTemplateName = "Delete telegram MFA complete"

	// DefaultNotificationDeleteTelegramMFACompleteTemplateDesc is the description for the
	// delete telegram mfa complete notification template.
	DefaultNotificationDeleteTelegramMFACompleteTemplateDesc = "Template for delete telegram MFA complete"

	// DefaultNotificationDeleteTelegramMFACompleteTemplateEmailSubject is the email subject for
	// delete telegram mfa complete template.
	DefaultNotificationDeleteTelegramMFACompleteTemplateEmailSubject = "Telegram MFA Successfully Deleted"

	// DefaultNotificationDeleteTelegramMFACompleteTemplateEmailFrom is the sender email address
	// for system notifications.
	DefaultNotificationDeleteTelegramMFACompleteTemplateEmailFrom = "root@microcore.dev"

	// DefaultNotificationDeleteTelegramMFACompleteTemplateEmailName is the sender display
	// name for system notifications.
	DefaultNotificationDeleteTelegramMFACompleteTemplateEmailName = "Microcore"

	// DefaultNotificationDeleteTelegramMFACompleteTemplateTelegramParseMode is the telegram
	// parse mode for delete telegram mfa complete template.
	DefaultNotificationDeleteTelegramMFACompleteTemplateTelegramParseMode = "HTML"
)

type (
	// Config defines the seed configuration.
	Config struct {
		Service      *ConfigService
		Users        *ConfigUsers
		Admin        *ConfigAdmin
		Telemetry    *TelemetryConfig
		Kafka        *KafkaConfig
		Nats         *NatsConfig
		Redis        *RedisConfig
		Messaging    *MessagingConfig
		Postgres     *PostgresConfig
		Auth         *ConfigAuth
		Notification *ConfigNotification
	}

	// ConfigService contains service configuration.
	ConfigService struct {
		Name      string
		RoleID    string
		RoleName  string
		RoleDesc  string
		TokenName string
		TokenDesc string
	}

	// ConfigUsers contains user configuration.
	ConfigUsers struct {
		RoleID   string
		RoleName string
		RoleDesc string
	}

	// ConfigAdmin contains admin configuration.
	ConfigAdmin struct {
		Token    string
		Username string
		Email    string
		Password string
		Roles    []string
	}

	// TelemetryConfig defines the telemetry configuration.
	TelemetryConfig struct {
		Enabled bool
		Server  string
	}

	// RedisConfig defines the Redis configuration.
	RedisConfig struct {
		Addr     string
		Password string
		DB       int
	}

	// MessagingConfig defines the messaging configuration.
	MessagingConfig struct {
		Transport string
	}

	// KafkaConfig defines the Kafka configuration.
	KafkaConfig struct {
		Brokers []string
	}

	// NatsConfig defines the NATS configuration.
	NatsConfig struct {
		URL string
	}

	// PostgresConfig defines the Postgres configuration.
	PostgresConfig struct {
		Host     string
		Port     string
		User     string
		Password string
		DB       string
		SSL      string
	}

	// ConfigAuth contains authentication configuration.
	ConfigAuth struct {
		ServiceServer string
	}

	// ConfigNotification contains files configuration.
	ConfigNotification struct {
		Service                *ConfigNotificationService
		SigninTemplate         *ConfigSigninTemplate
		SignupTemplate         *ConfigSignupTemplate
		ChangePasswordTemplate *ConfigChangePasswordTemplate
		// Channels
		EmailChannelTemplate    *ConfigEmailChannelTemplate
		TelegramChannelTemplate *ConfigTelegramChannelTemplate
		// MFA
		AuthenticatorMFATemplate *ConfigAuthenticatorMFATemplate
		EmailMFATemplate         *ConfigEmailMFATemplate
		TelegramMFATemplate      *ConfigTelegramMFATemplate
	}

	// ConfigNotificationService stores notification service connection details.
	ConfigNotificationService struct {
		Server     string
		FolderName string
		FolderDesc string
	}

	// ConfigSigninTemplate stores notification templates for sign-in flows.
	ConfigSigninTemplate struct {
		Verification *ConfigNotificationTemplate
		Complete     *ConfigNotificationTemplate
		// Challenges
		EmailChallenge       *ConfigNotificationTemplate
		MFAEmailChallenge    *ConfigNotificationTemplate
		MFATelegramChallenge *ConfigNotificationTemplate
	}

	// ConfigSignupTemplate stores signup notification templates.
	ConfigSignupTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigChangePasswordTemplate stores password change notification templates.
	ConfigChangePasswordTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigEmailChannelTemplate stores email channel notification templates.
	ConfigEmailChannelTemplate struct {
		Create *ConfigCreateEmailChannelTemplate
		Update *ConfigUpdateEmailChannelTemplate
		Delete *ConfigDeleteEmailChannelTemplate
	}

	// ConfigCreateEmailChannelTemplate stores challenge and completion
	// templates for creating email channels.
	ConfigCreateEmailChannelTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigUpdateEmailChannelTemplate stores challenge and completion
	// templates for updating email channels.
	ConfigUpdateEmailChannelTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigDeleteEmailChannelTemplate stores challenge and completion
	// templates for deleting email channels.
	ConfigDeleteEmailChannelTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigTelegramChannelTemplate stores Telegram channel notification
	// templates.
	ConfigTelegramChannelTemplate struct {
		Create *ConfigCreateTelegramChannelTemplate
		Update *ConfigUpdateTelegramChannelTemplate
		Delete *ConfigDeleteTelegramChannelTemplate
	}

	// ConfigCreateTelegramChannelTemplate stores challenge and completion
	// templates for creating Telegram channels.
	ConfigCreateTelegramChannelTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigUpdateTelegramChannelTemplate stores challenge and completion
	// templates for updating Telegram channels.
	ConfigUpdateTelegramChannelTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigDeleteTelegramChannelTemplate stores challenge and completion
	// templates for deleting Telegram channels.
	ConfigDeleteTelegramChannelTemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigAuthenticatorMFATemplate stores authenticator MFA notification templates.
	ConfigAuthenticatorMFATemplate struct {
		CompleteCreate *ConfigNotificationTemplate
		CompleteDelete *ConfigNotificationTemplate
	}

	// ConfigEmailMFATemplate stores email MFA notification templates.
	ConfigEmailMFATemplate struct {
		Create *ConfigCreateEmailMFATemplate
		Delete *ConfigDeleteEmailMFATemplate
	}

	// ConfigCreateEmailMFATemplate stores challenge and completion templates for creating email MFA.
	ConfigCreateEmailMFATemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigDeleteEmailMFATemplate stores challenge and completion templates for deleting email MFA.
	ConfigDeleteEmailMFATemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigTelegramMFATemplate stores Telegram MFA notification templates.
	ConfigTelegramMFATemplate struct {
		Create *ConfigCreateTelegramMFATemplate
		Delete *ConfigDeleteTelegramMFATemplate
	}

	// ConfigCreateTelegramMFATemplate stores challenge and completion templates for creating Telegram MFA.
	ConfigCreateTelegramMFATemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigDeleteTelegramMFATemplate stores challenge and completion templates for deleting Telegram MFA.
	ConfigDeleteTelegramMFATemplate struct {
		Challenge *ConfigNotificationTemplate
		Complete  *ConfigNotificationTemplate
	}

	// ConfigNotificationTemplate stores the template metadata and formatting options used for a notification.
	ConfigNotificationTemplate struct {
		ID                string
		Name              string
		Desc              string
		EmailSubject      string
		EmailFrom         string
		EmailName         string
		TelegramParseMode string
	}
)

// NewConfig creates and validates a seed configuration.
func NewConfig() (*Config, error) {
	var err error

	config := &Config{
		Service: &ConfigService{
			Name:      env.StrDefault("SERVICE_NAME", DefaultServiceName),
			RoleID:    env.StrDefault("SERVICE_ROLE_ID", DefaultServiceRoleID),
			RoleName:  env.StrDefault("SERVICE_ROLE_NAME", DefaultServiceRoleName),
			RoleDesc:  env.StrDefault("SERVICE_ROLE_DESC", DefaultServiceRoleDesc),
			TokenName: env.StrDefault("SERVICE_TOKEN_NAME", DefaultServiceTokenName),
			TokenDesc: env.StrDefault("SERVICE_TOKEN_DESC", DefaultServiceTokenDesc),
		},
		Users: &ConfigUsers{
			RoleID:   env.StrDefault("USERS_ROLE_ID", DefaultUsersRoleID),
			RoleName: env.StrDefault("USERS_ROLE_NAME", DefaultUsersRoleName),
			RoleDesc: env.StrDefault("USERS_ROLE_DESC", DefaultUsersRoleDesc),
		},
		Admin: &ConfigAdmin{
			Token:    "",
			Username: env.StrDefault("ADMIN_USERNAME", DefaultAdminUsername),
			Email:    env.StrDefault("ADMIN_EMAIL", DefaultAdminEmail),
			Password: env.StrDefault("ADMIN_PASSWORD", DefaultAdminPassword),
			Roles: strings.Split(
				env.StrDefault("ADMIN_ROLES", DefaultAdminRoles),
				",",
			),
		},
		Telemetry: &TelemetryConfig{
			Enabled: env.BoolDefault("TELEMETRY_ENABLED", DefaultTelemetryEnabled),
			Server:  env.StrDefault("TELEMETRY_SERVER", DefaultTelemetryServer),
		},
		Kafka: &KafkaConfig{
			Brokers: strings.Split(env.StrDefault("KAFKA_BROKERS", DefaultKafkaBrokers), ","),
		},
		Nats: &NatsConfig{
			URL: env.StrDefault("NATS_URL", DefaultNatsURL),
		},
		Redis: &RedisConfig{
			Addr:     env.StrDefault("REDIS_ADDR", DefaultRedisAddr),
			Password: env.StrDefault("REDIS_PASSWORD", DefaultRedisPassword),
			DB:       env.IntDefault("REDIS_DB", DefaultRedisDB),
		},
		Messaging: &MessagingConfig{
			Transport: env.StrDefault("MESSAGING_TRANSPORT", DefaultMessagingTransport),
		},
		Postgres: &PostgresConfig{
			Host:     env.StrDefault("POSTGRES_HOST", DefaultPostgresHost),
			Port:     env.StrDefault("POSTGRES_PORT", DefaultPostgresPort),
			User:     env.StrDefault("POSTGRES_USER", DefaultPostgresUser),
			Password: env.StrDefault("POSTGRES_PASSWORD", DefaultPostgresPassword),
			DB:       env.StrDefault("POSTGRES_DB", DefaultPostgresDB),
			SSL:      env.StrDefault("POSTGRES_SSL", DefaultPostgresSSL),
		},
		Auth: &ConfigAuth{
			ServiceServer: env.StrDefault("AUTH_SERVICE_SERVER", DefaultAuthServiceServer),
		},
		Notification: &ConfigNotification{
			Service: &ConfigNotificationService{
				Server: env.StrDefault(
					"NOTIFICATIONS_SERVICE_SERVER",
					DefaultNotificationServiceServer,
				),
				FolderName: env.StrDefault(
					"NOTIFICATIONS_SERVICE_FOLDER_NAME",
					DefaultNotificationServiceFolderName,
				),
				FolderDesc: env.StrDefault(
					"NOTIFICATIONS_SERVICE_FOLDER_DESC",
					DefaultNotificationServiceFolderDesc,
				),
			},
			SigninTemplate: &ConfigSigninTemplate{
				Verification: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_ID",
						DefaultNotificationSigninVerificationTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_NAME",
						DefaultNotificationSigninVerificationTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_DESC",
						DefaultNotificationSigninVerificationTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSigninVerificationTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSigninVerificationTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSigninVerificationTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_VERIFICATION_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSigninVerificationTemplateTelegramParseMode,
					),
				},
				Complete: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_ID",
						DefaultNotificationSigninCompleteTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_NAME",
						DefaultNotificationSigninCompleteTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_DESC",
						DefaultNotificationSigninCompleteTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSigninCompleteTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSigninCompleteTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSigninCompleteTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSigninCompleteTemplateTelegramParseMode,
					),
				},
				// Challenges
				EmailChallenge: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_ID",
						DefaultNotificationSigninEmailChallengeTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_NAME",
						DefaultNotificationSigninEmailChallengeTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_DESC",
						DefaultNotificationSigninEmailChallengeTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSigninEmailChallengeTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSigninEmailChallengeTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSigninEmailChallengeTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_EMAIL_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSigninEmailChallengeTemplateTelegramParseMode,
					),
				},
				MFAEmailChallenge: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_ID",
						DefaultNotificationSigninMFAEmailChallengeTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_NAME",
						DefaultNotificationSigninMFAEmailChallengeTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_DESC",
						DefaultNotificationSigninMFAEmailChallengeTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSigninMFAEmailChallengeTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSigninMFAEmailChallengeTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSigninMFAEmailChallengeTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_EMAIL_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSigninMFAEmailChallengeTemplateTelegramParseMode,
					),
				},
				MFATelegramChallenge: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_ID",
						DefaultNotificationSigninMFATelegramChallengeTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_NAME",
						DefaultNotificationSigninMFATelegramChallengeTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_DESC",
						DefaultNotificationSigninMFATelegramChallengeTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSigninMFATelegramChallengeTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSigninMFATelegramChallengeTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSigninMFATelegramChallengeTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNIN_MFA_TELEGRAM_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSigninMFATelegramChallengeTemplateTelegramParseMode,
					),
				},
			},
			SignupTemplate: &ConfigSignupTemplate{
				Challenge: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_ID",
						DefaultNotificationSignupChallengeTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_NAME",
						DefaultNotificationSignupChallengeTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_DESC",
						DefaultNotificationSignupChallengeTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSignupChallengeTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSignupChallengeTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSignupChallengeTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSignupChallengeTemplateTelegramParseMode,
					),
				},
				Complete: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_ID",
						DefaultNotificationSignupCompleteTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_NAME",
						DefaultNotificationSignupCompleteTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_DESC",
						DefaultNotificationSignupCompleteTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationSignupCompleteTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationSignupCompleteTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationSignupCompleteTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_SIGNUP_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationSignupCompleteTemplateTelegramParseMode,
					),
				},
			},
			ChangePasswordTemplate: &ConfigChangePasswordTemplate{
				Challenge: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_ID",
						DefaultNotificationChangePasswordChallengeTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_NAME",
						DefaultNotificationChangePasswordChallengeTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_DESC",
						DefaultNotificationChangePasswordChallengeTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationChangePasswordChallengeTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationChangePasswordChallengeTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationChangePasswordChallengeTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationChangePasswordChallengeTemplateTelegramParseMode,
					),
				},
				Complete: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_ID",
						DefaultNotificationChangePasswordCompleteTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_NAME",
						DefaultNotificationChangePasswordCompleteTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_DESC",
						DefaultNotificationChangePasswordCompleteTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationChangePasswordCompleteTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationChangePasswordCompleteTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationChangePasswordCompleteTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_CHANGE_PASSWORD_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationChangePasswordCompleteTemplateTelegramParseMode,
					),
				},
			},
			// Channels
			EmailChannelTemplate: &ConfigEmailChannelTemplate{
				Create: &ConfigCreateEmailChannelTemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationCreateEmailChannelChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationCreateEmailChannelChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationCreateEmailChannelChallengeTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationCreateEmailChannelChallengeTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationCreateEmailChannelChallengeTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationCreateEmailChannelChallengeTemplateEmailName,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_ID",
							DefaultNotificationCreateEmailChannelCompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationCreateEmailChannelCompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationCreateEmailChannelCompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationCreateEmailChannelCompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationCreateEmailChannelCompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationCreateEmailChannelCompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationCreateEmailChannelCompleteTemplateTelegramParseMode,
						),
					},
				},
				Update: &ConfigUpdateEmailChannelTemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationUpdateEmailChannelChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationUpdateEmailChannelChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationUpdateEmailChannelChallengeTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationUpdateEmailChannelChallengeTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationUpdateEmailChannelChallengeTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationUpdateEmailChannelChallengeTemplateEmailName,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_ID",
							DefaultNotificationUpdateEmailChannelCompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationUpdateEmailChannelCompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationUpdateEmailChannelCompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationUpdateEmailChannelCompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationUpdateEmailChannelCompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationUpdateEmailChannelCompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_UPDATE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationUpdateEmailChannelCompleteTemplateTelegramParseMode,
						),
					},
				},
				Delete: &ConfigDeleteEmailChannelTemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationDeleteEmailChannelChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationDeleteEmailChannelChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationDeleteEmailChannelChallengeTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationDeleteEmailChannelChallengeTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationDeleteEmailChannelChallengeTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_CHALLENGE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationDeleteEmailChannelChallengeTemplateEmailName,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_ID",
							DefaultNotificationDeleteEmailChannelCompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationDeleteEmailChannelCompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationDeleteEmailChannelCompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationDeleteEmailChannelCompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationDeleteEmailChannelCompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationDeleteEmailChannelCompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_CHANNEL_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationDeleteEmailChannelCompleteTemplateTelegramParseMode,
						),
					},
				},
			},
			TelegramChannelTemplate: &ConfigTelegramChannelTemplate{
				Create: &ConfigCreateTelegramChannelTemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationCreateTelegramChannelChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationCreateTelegramChannelChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationCreateTelegramChannelChallengeTemplateDesc,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationCreateTelegramChannelChallengeTemplateTelegramParseMode,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_ID",
							DefaultNotificationCreateTelegramChannelCompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationCreateTelegramChannelCompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationCreateTelegramChannelCompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationCreateTelegramChannelCompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationCreateTelegramChannelCompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationCreateTelegramChannelCompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationCreateTelegramChannelCompleteTemplateTelegramParseMode,
						),
					},
				},
				Update: &ConfigUpdateTelegramChannelTemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationUpdateTelegramChannelChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationUpdateTelegramChannelChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationUpdateTelegramChannelChallengeTemplateDesc,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationUpdateTelegramChannelChallengeTemplateTelegramParseMode,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_ID",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_UPDATE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationUpdateTelegramChannelCompleteTemplateTelegramParseMode,
						),
					},
				},
				Delete: &ConfigDeleteTelegramChannelTemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationDeleteTelegramChannelChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationDeleteTelegramChannelChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationDeleteTelegramChannelChallengeTemplateDesc,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationDeleteTelegramChannelChallengeTemplateTelegramParseMode,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_ID",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_CHANNEL_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationDeleteTelegramChannelCompleteTemplateTelegramParseMode,
						),
					},
				},
			},
			// MFA
			AuthenticatorMFATemplate: &ConfigAuthenticatorMFATemplate{
				CompleteCreate: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_ID",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_NAME",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_DESC",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_CREATE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationCreateAuthenticatorMFACompleteTemplateTelegramParseMode,
					),
				},
				CompleteDelete: &ConfigNotificationTemplate{
					ID: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_ID",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateID,
					),
					Name: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_NAME",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateName,
					),
					Desc: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_DESC",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateDesc,
					),
					EmailSubject: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailSubject,
					),
					EmailFrom: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_EMAIL_FROM",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailFrom,
					),
					EmailName: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_EMAIL_NAME",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateEmailName,
					),
					TelegramParseMode: env.StrDefault(
						"NOTIFICATIONS_DELETE_AUTHENTICATOR_MFA_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
						DefaultNotificationDeleteAuthenticatorMFACompleteTemplateTelegramParseMode,
					),
				},
			},
			EmailMFATemplate: &ConfigEmailMFATemplate{
				Create: &ConfigCreateEmailMFATemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationCreateEmailMFAChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationCreateEmailMFAChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationCreateEmailMFAChallengeTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationCreateEmailMFAChallengeTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_CHALLENGE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationCreateEmailMFAChallengeTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_CHALLENGE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationCreateEmailMFAChallengeTemplateEmailName,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_ID",
							DefaultNotificationCreateEmailMFACompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationCreateEmailMFACompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationCreateEmailMFACompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationCreateEmailMFACompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationCreateEmailMFACompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationCreateEmailMFACompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_CREATE_EMAIL_MFA_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationCreateEmailMFACompleteTemplateTelegramParseMode,
						),
					},
				},
				Delete: &ConfigDeleteEmailMFATemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationDeleteEmailMFAChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationDeleteEmailMFAChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationDeleteEmailMFAChallengeTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_CHALLENGE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationDeleteEmailMFAChallengeTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_CHALLENGE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationDeleteEmailMFAChallengeTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_CHALLENGE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationDeleteEmailMFAChallengeTemplateEmailName,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_ID",
							DefaultNotificationDeleteEmailMFACompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationDeleteEmailMFACompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationDeleteEmailMFACompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationDeleteEmailMFACompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationDeleteEmailMFACompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationDeleteEmailMFACompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_DELETE_EMAIL_MFA_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationDeleteEmailMFACompleteTemplateTelegramParseMode,
						),
					},
				},
			},
			TelegramMFATemplate: &ConfigTelegramMFATemplate{
				Create: &ConfigCreateTelegramMFATemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationCreateTelegramMFAChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationCreateTelegramMFAChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationCreateTelegramMFAChallengeTemplateDesc,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationCreateTelegramMFAChallengeTemplateTelegramParseMode,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_ID",
							DefaultNotificationCreateTelegramMFACompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationCreateTelegramMFACompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationCreateTelegramMFACompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationCreateTelegramMFACompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationCreateTelegramMFACompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationCreateTelegramMFACompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_CREATE_TELEGRAM_MFA_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationCreateTelegramMFACompleteTemplateTelegramParseMode,
						),
					},
				},
				Delete: &ConfigDeleteTelegramMFATemplate{
					Challenge: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_ID",
							DefaultNotificationDeleteTelegramMFAChallengeTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_NAME",
							DefaultNotificationDeleteTelegramMFAChallengeTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_DESC",
							DefaultNotificationDeleteTelegramMFAChallengeTemplateDesc,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_CHALLENGE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationDeleteTelegramMFAChallengeTemplateTelegramParseMode,
						),
					},
					Complete: &ConfigNotificationTemplate{
						ID: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_ID",
							DefaultNotificationDeleteTelegramMFACompleteTemplateID,
						),
						Name: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_NAME",
							DefaultNotificationDeleteTelegramMFACompleteTemplateName,
						),
						Desc: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_DESC",
							DefaultNotificationDeleteTelegramMFACompleteTemplateDesc,
						),
						EmailSubject: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_EMAIL_SUBJECT",
							DefaultNotificationDeleteTelegramMFACompleteTemplateEmailSubject,
						),
						EmailFrom: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_EMAIL_FROM",
							DefaultNotificationDeleteTelegramMFACompleteTemplateEmailFrom,
						),
						EmailName: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_EMAIL_NAME",
							DefaultNotificationDeleteTelegramMFACompleteTemplateEmailName,
						),
						TelegramParseMode: env.StrDefault(
							"NOTIFICATIONS_DELETE_TELEGRAM_MFA_COMPLETE_TEMPLATE_TELEGRAM_PARSE_MODE",
							DefaultNotificationDeleteTelegramMFACompleteTemplateTelegramParseMode,
						),
					},
				},
			},
		},
	}

	// Admin token

	if config.Admin.Token, err = env.Str("ADMIN_TOKEN"); err != nil {
		return nil, newConfigError(err)
	}

	return config, nil
}

// newConfigError wraps a configuration error as a shutdown exit reason.
func newConfigError(err error) error {
	return shutdown.NewExitReason(
		shutdown.ExitConfigError,
		err,
	)
}
