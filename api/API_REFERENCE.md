# CPaaS OAuth Wrapper API Reference

## Authentication Flow

```
┌──────────┐   POST /oauth/token    ┌─────────────┐    JWT Token     ┌──────────────┐
│  Client  │ ─────────────────────► │ Go Service  │ ───────────────► │   Client     │
│          │  client_id/secret      │   :8080     │                  │              │
└──────────┘                        └─────────────┘                  └──────┬───────┘
                                                                            │
                                    ┌─────────────┐   POST /sms-send       │
                                    │ SMS Gateway │ ◄──────────────────────┘
                                    │             │   Bearer Token + SMS Data
                                    └─────────────┘
```

---

## 1. Token Generation

### `POST /oauth/token`

Generate OAuth2 JWT access token with embedded claims.

#### Request

**Option A: Form Data**
```bash
curl -X POST http://localhost:8080/oauth/token \
  -d "grant_type=client_credentials" \
  -d "scope=send-sms,send-email" \
  -d "client_id=155124" \
  -d "client_secret=your-secret"
```

#### Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `grant_type` | string | ✅ | Must be `client_credentials` |
| `scope` | string | ✅ *| Scopes (default: `openid`) |
| `client_id` | string | ✅*  Client ID |
| `client_secret` | string | ✅* | Client Secret |

*Can be provided via Basic Auth header instead

#### Response (200 OK)

```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "scope": "send-sms,send-email"
}
```

#### JWT Token Claims (Embedded)

The access token contains these embedded claims:
```json
{
  "client_id": "155124",
  "scopes": ["sms-send,openid"],
  "channel": "sms",
  "flow_id": "FLOW_UJJ",
  "senderid": "UJJIVN"
}
```

#### Errors

| Code | Error | Description |
|------|-------|-------------|
| 400 | `invalid_request` | Missing required parameter |
| 401 | `invalid_client` | Invalid credentials |

---

## 2. SMS Send

### `POST /sms-send`

Send SMS messages through Ujjiwan CPaaS Gateway.

#### Request

```bash
curl -X POST http://localhost:8080/sms-send \
  -H "Authorization: Bearer eyJhbGciOiJSUzI1NiIs..." \
  -H "Content-Type: application/json" \
  -d '{
    "api": "FLOW_UJJ_TRANS_001",
    "senderid": "UJJIVN",
    "campaignid": "CAMP_OTP_2024",
    "channel": "trans",
    "shorturl": false,
    "templateid": "<optional>",
    "dcs": 0,
    "data": [
      {
        "transactionid": "TXN123456789",
        "international": false,
        "countrycode": "91",
        "number": "9876543210",
        "message": "Your OTP is 123456. Valid for 5 minutes.",
        "url": ""
      }
    ],
    feed_id: 392090
  }'
```

#### Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | ✅ | `Bearer <access_token>` |
| `Content-Type` | ✅ | `application/json` |

#### Request Body Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `api` | string | ✅ | Flow ID (must match JWT `flow_id` claim) |
| `senderid` | string | ✅ | Sender ID (6 chars, must match JWT) |
| `campaignid` | string | ✅ | Campaign identifier |
| `channel` | string | ❌ | `trans` / `promo` / `otp` |
| `shorturl` | boolean | ❌ | Enable URL shortening (default: false) |
| `templateid` | string | ✅ | DLT Template ID |
| `dcs` | integer | ❌ | `0` = GSM 7-bit, `8` = Unicode (default: 0) |
| `data` | array | ✅ | Array of SMS messages |
| `feed_id` | integer |✅  |  FeedId  Required form tracking & features

#### Data Array Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `transactionid` | string | ❌ | Unique transaction ID |
| `international` | boolean | ❌ | International number flag (default: false) |
| `countrycode` | string | ❌ | Country code without + (default: "91") |
| `number` | string | ✅ | Mobile number |
| `message` | string | ✅ | SMS content |
| `url` | string | ❌ | URL for shortening |

#### Response (200 OK)

```json
{
  "status": "success",
  "message_id": "MSG_123456789",
  "transaction_id": "TXN123456789",
  "credits_used": 1
}
```

#### Errors

| Code | Error | Description |
|------|-------|-------------|
| 400 | `validation_error` | Invalid parameters |
| 401 | `unauthorized` | Invalid/missing token |
| 403 | `forbidden` | Token claims don't match request |
| 429 | `rate_limit_exceeded` | Too many requests |

---

## Channel Types

| Channel | Description | Timing |
|---------|-------------|--------|
| `trans` | Transactional messages | 24x7 |
| `promo` | Promotional messages | 9 AM - 9 PM |
| `otp` | OTP messages | 24x7 (Priority) |

---

## DCS (Data Coding Scheme)

| DCS | Encoding | Max Length (Single) | Max Length (Concatenated) |
|-----|----------|---------------------|---------------------------|
| `0` | GSM 7-bit (English) | 160 chars | 153 chars/part |
| `8` | UCS-2 (Unicode/Hindi) | 70 chars | 67 chars/part |

---

## Examples

###  SMS Send

```bash
curl -X POST http://localhost:8080/sms-send \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "api": "FLOW_UJJ_OTP",
    "senderid": "UJJIVN",
    "campaignid": "OTP_LOGIN",
    "templateid": "1234567890",
    "dcs": 0,
    "data": [{
      "number": "9876543210",
      "message": "Your OTP is 456789. Valid for 5 min. -Ujjiwan"
    }]
  }'
```


```bash
curl -X POST http://localhost:8080/sms-send \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "api": "FLOW_UJJ_TRANS",
    "senderid": "UJJIVN",
    "campaignid": "HINDI_NOTIFY",
    "channel": "trans",
    "templateid": "1111111111",
    "dcs": 8,
    "data": [{
      "number": "9876543210",
      "message": "प्रिय ग्राहक, आपका OTP 123456 है। -उज्जीवन"
    }]
  }'
```

### Batch SMS (Multiple Recipients)

```bash
curl -X POST http://localhost:8080/sms-send \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "api": "FLOW_UJJ_BULK",
    "senderid": "UJJIVN",
    "campaignid": "BATCH_NOTIFY",
    "channel": "trans",
    "templateid": "2222222222",
    "dcs": 0,
    "data": [
      {"transactionid": "TXN001", "number": "9876543210", "message": "Hello User 1"},
      {"transactionid": "TXN002", "number": "9876543211", "message": "Hello User 2"},
      {"transactionid": "TXN003", "number": "9876543212", "message": "Hello User 3"}
    ]
  }'
```

---

## Token Validation Flow

```
                    JWT Token Claims                    Request Parameters
                    ┌──────────────┐                    ┌──────────────────┐
                    │ flow_id      │ ◄─── must match ──►│ api              │
                    │ senderid     │ ◄─── must match ──►│ senderid         │
                    │ channel      │ ◄─── must match ──►│ channel          │
                    └──────────────┘                    └──────────────────┘
```

If any claim doesn't match, the request is rejected with `403 Forbidden`.

