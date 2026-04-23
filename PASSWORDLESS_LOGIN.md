# Passwordless Login

## Overview

Login is passwordless and uses a one-time verification code.
Users enter a phone number, receive a code, then exchange it for a JWT.

## API Flow

### 1) Request Login Code

`POST /auth/login`

```json
{
  "phone_number": "+1234567890"
}
```

Example response:

```json
{
  "message": "Login code sent via Telegram. Fallback code: 654321",
  "login_verification_required": true
}
```

### 2) Verify Login Code

`POST /auth/verify-login`

```json
{
  "phone_number": "+1234567890",
  "login_code": "654321"
}
```

Success response:

```json
{
  "access_token": "<jwt>",
  "token_type": "bearer"
}
```

## Behavior and Security

- Login tokens are short-lived.
- Tokens are one-time use.
- Unverified or unknown accounts are rejected.
- Expired tokens are invalid.

## Quick Test

```bash
curl -X POST "http://localhost:8000/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"phone_number":"+1234567890"}'

curl -X POST "http://localhost:8000/auth/verify-login" \
  -H "Content-Type: application/json" \
  -d '{"phone_number":"+1234567890","login_code":"654321"}'
```
