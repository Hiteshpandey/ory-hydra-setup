CPAAS OAUTH WRAPPER:
======================================
Go wrapper for oauth token authentication with ory/hydra and incoming token request wrappper

### Pre-Requisites
1. go library
2. Ory/hydra setup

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
```
curl -X POST http://localhost:4444/oauth2/token
     -H "X-Token-Hook-Key:your-shared-secret" # Required if validation in go token-fetch code
     -u machine-client-01:machine-secret-01
     -d "grant_type=client_credentials&scope=openid"
```

##### 7. Validate/Introspect Token
```
./hydra introspect token --endpoint http://localhost:4445 <ACCESS_TOKEN>
OR
./hydra introspect token --endpoint http://localhost:4445 --format json <YOUR_TOKEN>
```





