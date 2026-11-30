# Microcore Identity Instance

[![Build](https://github.com/go-microcore/identity-instance/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/identity-instance/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/identity-instance.svg)](https://hub.docker.com/r/microcorelab/identity-instance)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Identity instance is the account control plane for Microcore: it handles onboarding, signin, password management, MFA setup, channel verification, and the lifecycle of digital identities across a distributed platform. Rather than exposing isolated login flows, it treats identity as a first-class system concern with clean separation between account state, verification, and token issuance. It supports password-based signin, email-based challenge flows, MFA enrollment, verification channels, and account/channel management in a way designed for real product usage rather than simplistic authentication demos. For engineering teams building SaaS, internal platforms, or user-centric systems, this is what a modern identity layer looks like when it is designed as infrastructure rather than as scattered business logic. It is the system that turns user identity into a secure, governed platform capability.

## Features

- Account lifecycle
  - Account creation and management
  - Account status handling and identity state tracking
  - Role assignment and account-level security metadata
- Signup and signin
  - Email/password signup
  - Password-based signin
  - Email-based signin that begins with a challenge and completes after verification
  - Token issuance as part of the authenticated session flow
- Password management
  - Set, change, and restore passwords
  - Password reset flows tied to verification channels
  - Account-level security controls
- Channel management
  - Email channel setup and lifecycle
  - Telegram channel configuration
  - Account channel records for contact and verification routing
- MFA support
  - Authenticator-based MFA setup and validation
  - Email-based MFA challenge flow
  - Telegram-based MFA challenge flow
  - MFA deletion and reconfiguration
- Challenge-based verification
  - Verification flows are decoupled from the action itself
  - The system validates the challenge before completion
  - Helps reduce fraud and improve secure account actions
- Notification integration
  - Uses the notification platform for delivery of verification and account events
  - Connects identity outcomes to communication channels
- Security-first auth orchestration
  - Calls challenge-service for verification
  - Calls auth-service for token generation and policy enforcement
  - Behaves like a platform identity coordinator rather than a standalone app auth module

## Documentation
[https://microcore.dev/services/identity/instance](https://microcore.dev/services/identity/instance)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore
