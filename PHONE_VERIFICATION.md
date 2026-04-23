# Phone Verification

## Overview

Registration is completed only after a verification code check.
Codes are generated server-side and delivered through the bot service.

## API Flow

### 1) Start Registration

`POST /auth/register`

```json
{
  "username": "john_doe",
  "phone_number": "+1234567890"
}
```

Example response:

```json
{
  "message": "Verification code sent via Telegram. Fallback code: 123456",
  "verification_required": true
}
```

### 2) Verify Phone

`POST /auth/verify-phone`

```json
{
  "phone_number": "+1234567890",
  "verification_code": "123456"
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

- Verification tokens expire (short-lived).
- Expired/invalid tokens are rejected.
- Username and phone must be unique.
- Verified users receive JWT access tokens.

## Quick Test

```bash
curl -X POST "http://localhost:8000/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","phone_number":"+1234567890"}'

curl -X POST "http://localhost:8000/auth/verify-phone" \
  -H "Content-Type: application/json" \
  -d '{"phone_number":"+1234567890","verification_code":"123456"}'
```
