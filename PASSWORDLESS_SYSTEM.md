# Passwordless System

## Current Model

The authentication model is fully passwordless:

- Registration: username + phone + verification code
- Login: phone + verification code
- Session/API access: JWT bearer token

No password is required during registration or login.

## Core Endpoints

- `POST /auth/register`
- `POST /auth/verify-phone`
- `POST /auth/login`
- `POST /auth/verify-login`
- `GET /auth/profile`

## Design Notes

- Verification codes are generated and stored server-side.
- Codes expire and are invalidated after use.
- Phone number ownership is validated via code delivery/verification.
- JWT access tokens are issued only after successful verification.

## Operational Benefits

- Removes password reset and password storage complexity.
- Reduces credential theft surface related to reusable passwords.
- Fits mobile-first user journeys.
