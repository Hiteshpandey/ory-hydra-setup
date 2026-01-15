# CPaaS Gateway - Encryption Design Document

**Version:** 1.0  
**Date:** January 15, 2026  
**Status:** Draft - Pending Review

---

## Table of Contents

1. [Overview](#1-overview)
2. [Encryption Pattern](#2-encryption-pattern)
3. [Key Management](#3-key-management)
4. [Header Specification](#4-header-specification)
5. [Database Schema](#5-database-schema)
6. [API Flow](#6-api-flow)
7. [Example with Dummy Data](#7-example-with-dummy-data)
8. [Security Considerations](#8-security-considerations)

---

## 1. Overview

### Purpose

The CPaaS Gateway implements **Hybrid Encryption** (RSA + AES) to secure SMS API communications between client applications and the gateway. This ensures:

- **Confidentiality**: Data encrypted in transit
- **Integrity**: Only authorized clients can submit requests
- **Compliance**: Meets banking security standards (AES-256)

### Reference

Based on **Velocity-Middleware FSD-Phase 1** requirements:
> "All requests to be Encrypted in AES 256 CBC. Each application will be provided a unique Encryption Key/IV set"

---

## 2. Encryption Pattern

### Pattern Name: **Hybrid Encryption / Envelope Encryption**

This is a standard security pattern used by:
- AWS KMS (Key Management Service)
- PGP/GPG
- TLS/SSL Handshake
- Banking & Financial APIs

### Why Hybrid?

| Algorithm | Strength | Speed | Use Case |
|-----------|----------|-------|----------|
| **RSA** | Asymmetric, secure key exchange | Slow | Encrypt small data (keys) |
| **AES** | Symmetric, fast bulk encryption | Fast | Encrypt large data (payload) |

**Combined**: Use RSA to securely exchange AES key, then use AES for payload.

---

## 3. Key Management

### 3.1 Key Types

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           KEY MANAGEMENT                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────────────┐          ┌─────────────────────┐              │
│  │   GATEWAY (CPaaS)   │          │   CLIENT (Ujjivan)  │              │
│  ├─────────────────────┤          ├─────────────────────┤              │
│  │                     │          │                     │              │
│  │ RSA Private Key ────┼──────────┼─► RSA Public Key    │              │
│  │ (STORED SECURELY)   │  Given   │   (FOR ENCRYPTION)  │              │
│  │                     │  to      │                     │              │
│  │ Client RSA Public ◄─┼──────────┼── RSA Private Key   │              │
│  │ (FOR DLR CALLBACK)  │  Client  │   (CLIENT KEEPS)    │              │
│  │                     │  Provides│                     │              │
│  └─────────────────────┘          └─────────────────────┘              │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

### 3.2 Key Storage Summary

| Key | Stored By | Purpose | Shared With |
|-----|-----------|---------|-------------|
| Gateway RSA Private Key | Gateway DB | Decrypt incoming requests | Never shared |
| Gateway RSA Public Key | Gateway DB | Encrypt AES keys | Given to each client |
| Client RSA Public Key | Gateway DB | Encrypt DLR callbacks | Client provides |
| Client RSA Private Key | Client | Decrypt DLR callbacks | Never shared |

### 3.3 Key Specifications

| Parameter | Value |
|-----------|-------|
| RSA Key Size | 2048 bits (minimum) or 4096 bits (recommended) |
| AES Key Size | 256 bits (32 bytes) |
| AES Mode | CBC (Cipher Block Chaining) |
| IV Size | 128 bits (16 bytes) |
| Padding | PKCS#7 |

---

## 4. Header Specification

### 4.1 What is IV (Initialization Vector)?

**IV** is a random 16-byte value used with AES-CBC to ensure:
- Same plaintext encrypted multiple times produces different ciphertext
- Prevents pattern analysis attacks
- Must be unique per encryption operation

```
Without IV:                              With IV:
┌──────────┐                            ┌──────────┐
│ "Hello"  │ ──AES──► "xyz123"          │ "Hello"  │ + IV1 ──AES──► "xyz123"
│ "Hello"  │ ──AES──► "xyz123" (SAME!)  │ "Hello"  │ + IV2 ──AES──► "abc789" (DIFFERENT!)
└──────────┘                            └──────────┘
```

### 4.2 Header Format

**Header Name:** `X-Key`

**Header Value Format:**
```
X-Key: base64(RSA_encrypt(base64(AES_KEY) + ":" + base64(IV)))
```

**Breakdown:**

```
Step 1: Generate AES Key (32 bytes random)
        AES_KEY = [random 32 bytes]
        
Step 2: Generate IV (16 bytes random)  
        IV = [random 16 bytes]
        
Step 3: Base64 encode both
        AES_KEY_B64 = base64(AES_KEY)  → "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY="
        IV_B64 = base64(IV)            → "MTIzNDU2Nzg5MDEyMzQ1Ng=="
        
Step 4: Concatenate with colon separator
        COMBINED = AES_KEY_B64 + ":" + IV_B64
                 = "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXoxMjM0NTY=:MTIzNDU2Nzg5MDEyMzQ1Ng=="
        
Step 5: RSA encrypt with Gateway's Public Key
        ENCRYPTED = RSA_encrypt(COMBINED, gateway_public_key)
        
Step 6: Base64 encode for HTTP header
        X-Key = base64(ENCRYPTED)
```

### 4.3 Complete Request Headers

```http
POST /sms-send HTTP/1.1
Host: gateway.example.com
Authorization: Bearer eyJhbGciOiJSUzI1NiIs...
Content-Type: application/json
X-Key: MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA2Z3qX2BTLS4e...
```

---

## 5. Database Schema

### 5.1 Table: `app_encryption_config`

**Database:** `psmw`

```sql
CREATE TABLE app_encryption_config (
    -- Primary identifier (same as OAuth client_id)
    client_id           VARCHAR(100) PRIMARY KEY,
    
    -- Human readable name
    app_name            VARCHAR(100) NOT NULL,
    
    -- Gateway's RSA keys for THIS client
    -- Used to decrypt incoming requests from this client
    rsa_public_key      TEXT NOT NULL,      -- Given to client
    rsa_private_key     TEXT NOT NULL,      -- Stored securely (encrypted at rest)
    
    -- Client's RSA public key
    -- Used to encrypt DLR callbacks TO this client
    client_rsa_public   TEXT,               -- Client provides this
    
    -- Status and audit
    is_active           BOOLEAN DEFAULT TRUE,
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW()
);

-- Index for active lookups
CREATE INDEX idx_encryption_active ON app_encryption_config(client_id, is_active);
```

### 5.2 Sample Data

| client_id | app_name | rsa_public_key | rsa_private_key | client_rsa_public |
|-----------|----------|----------------|-----------------|-------------------|
| ujjivan-sfb | Ujjivan Small Finance Bank | MIIBIjAN... | MIIEvgIB... | MIIBIjAN... |
| vendor-airtel | Airtel SMS Vendor | MIIBIjAN... | MIIEvgIB... | NULL |
| machine-client-01 | Test Client | MIIBIjAN... | MIIEvgIB... | NULL |

---

## 6. API Flow

### 6.1 Incoming SMS Request (Client → Gateway)

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                        CLIENT (Ujjivan Application)                          │
├──────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. Prepare SMS Payload (JSON)                                               │
│     {                                                                        │
│       "api": "FLOW_UJJ_001",                                                 │
│       "senderid": "UJJIVN",                                                  │
│       "data": [{"number": "919876543210", "message": "OTP: 123456"}]         │
│     }                                                                        │
│                                                                              │
│  2. Generate random AES-256 key (32 bytes)                                   │
│  3. Generate random IV (16 bytes)                                            │
│  4. Encrypt payload with AES-256-CBC                                         │
│  5. Create header: X-Key = RSA_encrypt(base64(AES_KEY):base64(IV))           │
│  6. Send POST request with Bearer token                                      │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                              GATEWAY (CPaaS)                                 │
├──────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. Validate Bearer token (JWT from Hydra)                                   │
│  2. Extract client_id from JWT claims                                        │
│  3. Lookup RSA private key from DB (by client_id)                            │
│  4. Extract X-Key header                                                     │
│  5. Decrypt X-Key with RSA private key → get AES_KEY + IV                    │
│  6. Decrypt request body with AES_KEY + IV                                   │
│  7. Parse JSON payload                                                       │
│  8. Validate & forward to Bulk SMS service                                   │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 6.2 Outgoing DLR Callback (Gateway → Client)

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                              GATEWAY (CPaaS)                                 │
├──────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. Receive DLR from SMS vendor                                              │
│  2. Lookup client_rsa_public from DB (by client_id)                          │
│  3. Generate random AES-256 key + IV                                         │
│  4. Encrypt DLR payload with AES-256-CBC                                     │
│  5. Create header: X-Key = RSA_encrypt(base64(AES_KEY):base64(IV))           │
│     (Using CLIENT's RSA public key)                                          │
│  6. POST to client's webhook URL                                             │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                        CLIENT (Ujjivan Application)                          │
├──────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  1. Receive DLR callback                                                     │
│  2. Extract X-Key header                                                     │
│  3. Decrypt with their RSA private key → get AES_KEY + IV                    │
│  4. Decrypt body with AES_KEY + IV                                           │
│  5. Process DLR data                                                         │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## 7. Example with Dummy Data

### 7.1 RSA Key Pair (Dummy - For Testing Only)

**Gateway RSA Public Key (Given to Client):**
```
-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA2Z3qX2BTLS4eXWlpWW1k
Nl7QXJZU0VTl+hNBwVhrDWwQGV1jE5Gp9RwtGz6IFT7aE4mMtC+H0QKTh8dPZyMT
1J8F9xNwVB7QoZTdq0aDMj9fT6kN1E2c/TLzgpCQkGjH1xR5xWJ2H3YiVP7iOYVw
xEFvgLdCQm2B5sOi5CXQF9TqtC+W0pD5F0wYhIFzJ0VDJXqOF5tT7kqbDP1nC5Hh
vN5D0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD
0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5yD0M5y
DQIDAQAB
-----END PUBLIC KEY-----
```

**Gateway RSA Private Key (Stored Securely):**
```
-----BEGIN PRIVATE KEY-----
MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDZnepfYFMtLh5d
aWlZbWQ2XtBcllTRVOX6E0HBWGsNbBAZXWMTkan1HC0bPogVPtoTiYy0L4fRApOH
x09nIxPUnwX3E3BUHtChlN2rRoMyP19PqQ3UTZz9MvOCkJCQaMfXFHnFYnYfdiJU
/uI5hXDEQW+At0JCbYHmw6LkJdAX1Oq0L5bSkPkXTBiEgXMnRUMleo4Xm1PuSpsM
/WcLkeG83kPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQzn
IPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQznIPQz
nAgMBAAECggEABZ... (truncated for brevity)
-----END PRIVATE KEY-----
```

### 7.2 Sample SMS Request (Step by Step)

#### Step 1: Original Payload (Plain JSON)
```json
{
  "api": "FLOW_UJJ_001",
  "senderid": "UJJIVN",
  "campaignid": "OTP_CAMPAIGN",
  "channel": "trans",
  "templateid": "1234567890",
  "dcs": 0,
  "feed_id": 12345,
  "data": [
    {
      "transactionid": "TXN123456",
      "international": false,
      "countrycode": "91",
      "number": "9876543210",
      "message": "Your OTP is 654321. Valid for 5 minutes. -Ujjivan",
      "url": ""
    }
  ]
}
```

#### Step 2: Generate AES Key and IV
```
AES_KEY (32 bytes): a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6
AES_KEY_B64:        YTFiMmMzZDRlNWY2ZzdoOGk5ajBrMWwybTNuNG81cDY=

IV (16 bytes):      1234567890123456
IV_B64:             MTIzNDU2Nzg5MDEyMzQ1Ng==
```

#### Step 3: Encrypt Payload with AES-256-CBC
```
ENCRYPTED_BODY (base64): 
U2FsdGVkX1+8mJpLqZ3Kx2hVbN9mTjE5Y2NkZWZnaGlqa2xtbm9wcXJz
dHV2d3h5ejAxMjM0NTY3ODkwYWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4
eXowMTIzNDU2Nzg5MGFiY2RlZmdoaWprbG1ub3BxcnN0dXZ3eHl6...
```

#### Step 4: Create X-Key Header
```
COMBINED = "YTFiMmMzZDRlNWY2ZzdoOGk5ajBrMWwybTNuNG81cDY=:MTIzNDU2Nzg5MDEyMzQ1Ng=="

X-Key = base64(RSA_encrypt(COMBINED))
      = "hQEOA7O9CQAzX5RkEAP/YqJHp3mJzX9nPqL8vD2bN1TgM5K..."
```

#### Step 5: Complete HTTP Request
```http
POST /sms-send HTTP/1.1
Host: localhost:8082
Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJjbGllbnRfaWQiOiJ1ампpdmFuLXNmYiIsInNjb3BlcyI6WyJvcGVuaWQiXSwiY2hhbm5lbCI6InNtcyJ9.signature
Content-Type: application/json
X-Key: hQEOA7O9CQAzX5RkEAP/YqJHp3mJzX9nPqL8vD2bN1TgM5K...

U2FsdGVkX1+8mJpLqZ3Kx2hVbN9mTjE5Y2NkZWZnaGlqa2xtbm9wcXJzdHV2d3h5ejAxMjM0NTY3ODkwYWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXowMTIzNDU2Nzg5MGFiY2RlZmdoaWprbG1ub3BxcnN0dXZ3eHl6...
```

### 7.3 Gateway Decryption Process

```
1. Extract Bearer token → Validate with Hydra → Get client_id: "ujjivan-sfb"

2. Query DB: SELECT rsa_private_key FROM app_encryption_config WHERE client_id = 'ujjivan-sfb'

3. Extract X-Key header: "hQEOA7O9CQAzX5RkEAP/..."

4. base64_decode(X-Key) → encrypted_bytes

5. RSA_decrypt(encrypted_bytes, rsa_private_key) → "YTFiMmMz...:MTIzNDU2..."

6. Split by ":" → AES_KEY_B64, IV_B64

7. base64_decode(AES_KEY_B64) → AES_KEY
   base64_decode(IV_B64) → IV

8. AES_decrypt(body, AES_KEY, IV) → Original JSON payload

9. Process SMS request
```

---

## 8. Security Considerations

### 8.1 Key Rotation

| Recommendation | Frequency |
|----------------|-----------|
| RSA Key Pairs | Rotate every 1-2 years |
| AES Session Keys | Generate new for each request (automatic) |
| Store key history | For decrypting old requests if needed |

### 8.2 Storage Security

- RSA Private Keys should be **encrypted at rest** in database
- Consider using **Hardware Security Module (HSM)** for production
- Use environment variables or secret manager for encryption keys

### 8.3 Transport Security

- Always use **HTTPS/TLS** for API endpoints
- Consider **mutual TLS (mTLS)** for additional security
- IP whitelisting for known client applications

### 8.4 Audit & Logging

- Log all encryption/decryption operations (without sensitive data)
- Track key usage per client
- Alert on decryption failures (potential attack)

---

## Appendix A: Implementation Checklist

- [ ] Create `app_encryption_config` table in `psmw` database
- [ ] Generate RSA key pairs for test clients
- [ ] Implement RSA decryption utility (`pkg/crypto/rsa.go`)
- [ ] Implement AES decryption utility (`pkg/crypto/aes.go`)
- [ ] Create encryption repository (`internal/repository/encryption_repo.go`)
- [ ] Add decryption middleware to gateway
- [ ] Update gateway handler to use decrypted payload
- [ ] Write unit tests for encryption/decryption
- [ ] Document client integration guide

---

## Appendix B: Client Integration Pseudocode

```python
# Python example for client integration

import json
import base64
from Crypto.Cipher import AES, PKCS1_OAEP
from Crypto.PublicKey import RSA
from Crypto.Random import get_random_bytes
import requests

# Gateway's RSA public key (provided by CPaaS team)
GATEWAY_PUBLIC_KEY = """-----BEGIN PUBLIC KEY-----
MIIBIjAN...
-----END PUBLIC KEY-----"""

def encrypt_sms_request(payload: dict, gateway_public_key: str) -> tuple:
    """
    Encrypt SMS payload for CPaaS Gateway
    Returns: (encrypted_body, x_key_header)
    """
    # 1. Generate random AES key and IV
    aes_key = get_random_bytes(32)  # 256 bits
    iv = get_random_bytes(16)       # 128 bits
    
    # 2. Encrypt payload with AES-256-CBC
    cipher_aes = AES.new(aes_key, AES.MODE_CBC, iv)
    payload_json = json.dumps(payload).encode('utf-8')
    # Add PKCS7 padding
    padding_length = 16 - (len(payload_json) % 16)
    payload_padded = payload_json + bytes([padding_length] * padding_length)
    encrypted_body = cipher_aes.encrypt(payload_padded)
    
    # 3. Create combined key string
    aes_key_b64 = base64.b64encode(aes_key).decode('utf-8')
    iv_b64 = base64.b64encode(iv).decode('utf-8')
    combined = f"{aes_key_b64}:{iv_b64}"
    
    # 4. Encrypt combined string with RSA
    rsa_key = RSA.import_key(gateway_public_key)
    cipher_rsa = PKCS1_OAEP.new(rsa_key)
    encrypted_combined = cipher_rsa.encrypt(combined.encode('utf-8'))
    
    # 5. Base64 encode for HTTP
    x_key = base64.b64encode(encrypted_combined).decode('utf-8')
    body = base64.b64encode(encrypted_body).decode('utf-8')
    
    return body, x_key

# Usage
payload = {
    "api": "FLOW_UJJ_001",
    "senderid": "UJJIVN",
    "campaignid": "TEST",
    "channel": "trans",
    "templateid": "123",
    "dcs": 0,
    "feed_id": 12345,
    "data": [{"number": "9876543210", "message": "Test OTP: 123456"}]
}

encrypted_body, x_key = encrypt_sms_request(payload, GATEWAY_PUBLIC_KEY)

response = requests.post(
    "https://gateway.example.com/sms-send",
    headers={
        "Authorization": "Bearer <JWT_TOKEN>",
        "Content-Type": "application/json",
        "X-Key": x_key
    },
    data=encrypted_body
)
```

---

**Document Status:** Draft - Pending Review  
**Next Steps:** Review and approve before implementation
