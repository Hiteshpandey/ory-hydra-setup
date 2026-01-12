CPAAS OAUTH WRAPPER:
======================================
Go wrapper for oauth token authentication with ory/hydra and incoming token request wrappper

### Pre-Requisites
1. go library (for local development)
2. Docker and Docker Compose (for containerized setup)
3. Ory/hydra setup

## Quick Start with Docker Compose

The easiest way to run the entire stack is using Docker Compose:

```bash
# Start all services (PostgreSQL, Hydra, and OAuth Wrapper)
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down

# Stop and remove volumes (clears database)
docker-compose down -v
```

After starting, the services will be available at:
- **OAuth Wrapper**: http://localhost:8080
- **Hydra Public API**: http://localhost:4444
- **Hydra Admin API**: http://localhost:4445
- **PostgreSQL**: localhost:5432

### Token Hook Behavior

The OAuth wrapper service implements a token hook that adds custom claims to tokens based on the client ID:

- **machine-client-01**: Adds `flow_id: "FlowID_UJJ"` and `senderid: "UJJIVN"`
- **vendor-airtel**: Adds `flow_id: "FlowID_AIRTEL_PROMO"` and `senderid: "AIRTEL"`
- **Default**: Adds `flow_id: "DEFAULT_FLOW"` and `senderid: "GENERIC"`

All tokens include `channel: "sms"` in the custom claims. These claims appear in the `ext` field when introspecting tokens.

### Generate M2M Client (using Docker)
```bash
docker exec -it hydra-server hydra create client \
    --endpoint http://localhost:4445 \
    --id machine-client-01 \
    --secret machine-secret-01 \
    --grant-type client_credentials \
    --response-type token \
    --scope openid
```

### Generate Token
```bash
curl -X POST http://localhost:4444/oauth2/token \
     -H "X-Token-Hook-Key:your-shared-secret" \
     -u machine-client-01:machine-secret-01 \
     -d "grant_type=client_credentials&scope=openid"
```

### Validate/Introspect Token

**Option 1: Using Hydra CLI**
```bash
docker exec -it hydra-server hydra introspect token \
    --endpoint http://localhost:4445 \
    --format json YOUR_TOKEN_HERE
```

**Option 2: Using curl (Direct API call)**
```bash
curl -X POST http://localhost:4445/admin/oauth2/introspect \
     -H 'Content-Type: application/x-www-form-urlencoded' \
     -d 'token=YOUR_TOKEN_HERE' | jq .
```

**Example Introspection Response:**
```json
{
  "active": true,
  "scope": "openid",
  "client_id": "machine-client-01",
  "sub": "machine-client-01",
  "exp": 1768216676,
  "iat": 1768213076,
  "token_type": "Bearer",
  "token_use": "access_token",
  "ext": {
    "channel": "sms",
    "flow_id": "DEFAULT_FLOW",
    "senderid": "GENERIC",
    "test": "hitesh"
  }
}
```

The `ext` field contains the custom claims added by the token hook based on the client ID.

## Local Development Setup

### Go service SETUP
1. go build -o  oauth_wrapper main.go
2. ./oauth_wrapper

### Ory / Hydra setup

##### Core Hydra Config
```
export DSN=postgres://psmw:psmw@localhost:5432/hydra_db?sslmode=disable
export URLS_SELF_ISSUER=http://localhost:4444/
export SECRETS_SYSTEM='m)ODQm1^sE02G^Z_c9%)$i29%.HOp%x1'
```

##### 1. Enable JWT Strategy (Required for baking claims)
```
export STRATEGIES_ACCESS_TOKEN=jwt
```

##### 2. Configure the Token Hook (Points to your Go Service)
```
export OAUTH2_TOKEN_HOOK_URL=http://localhost:8080/token-hook
export OAUTH2_TOKEN_HOOK_AUTH_TYPE=api_key
export OAUTH2_TOKEN_HOOK_AUTH_CONFIG_IN=header
export OAUTH2_TOKEN_HOOK_AUTH_CONFIG_NAME=X-Token-Hook-Key
export OAUTH2_TOKEN_HOOK_AUTH_CONFIG_VALUE=your-shared-secret
export TOKEN_HOOK_SECRET=token-secret
```

##### 3. Allow your custom claims to appear at the top level of the JWT (Optional)
```export OAUTH2_ALLOWED_TOP_LEVEL_CLAIMS=flow_id,senderid,channel```

##### 4. Start Hydra
```./hydra serve all --dev```

##### 5. Generate M2M Client
```
./hydra create client \
    --endpoint http://localhost:4445 \
    --id machine-client-01 \
    --secret machine-secret-01 \
    --grant-type client_credentials \
    --response-type token \
    --scope openid
```

##### 6. Generate Token
```bash
curl -X POST http://localhost:4444/oauth2/token \
     -H "X-Token-Hook-Key:your-shared-secret" \
     -u machine-client-01:machine-secret-01 \
     -d "grant_type=client_credentials&scope=openid"
```

##### 7. Validate/Introspect Token

**Option 1: Using Hydra CLI**
```bash
./hydra introspect token --endpoint http://localhost:4445 YOUR_TOKEN_HERE
# OR with JSON format
./hydra introspect token --endpoint http://localhost:4445 --format json YOUR_TOKEN_HERE
```

**Option 2: Using curl (Direct API call)**
```bash
curl -X POST http://localhost:4445/admin/oauth2/introspect \
     -H 'Content-Type: application/x-www-form-urlencoded' \
     -d 'token=YOUR_TOKEN_HERE' | jq .
```

**Expected Response:**
The introspection will return token details including custom claims in the `ext` field:
- `flow_id`: Flow ID based on client configuration
- `senderid`: Sender ID based on client configuration  
- `channel`: Channel type (e.g., "sms")
