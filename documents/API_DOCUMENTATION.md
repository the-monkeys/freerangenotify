# API Documentation

FreeRangeNotify provides comprehensive REST API documentation using OpenAPI 3.0 (Swagger) specification.

## Accessing API Documentation

### Interactive Swagger UI

Once the server is running, access the interactive API documentation at:

```
http://localhost:8080/swagger/index.html
```

The Swagger UI provides:
- **Interactive testing** - Try out API endpoints directly from the browser
- **Request/response examples** - See sample payloads for all endpoints
- **Schema documentation** - Detailed models and data structures
- **Authentication setup** - Easy Bearer token configuration

### OpenAPI Specification Files

The raw OpenAPI specification is available in multiple formats:

- **YAML**: `/swagger/doc.yaml` or `docs/openapi/swagger.yaml`
- **JSON**: `/swagger/doc.json` or `docs/swagger.json`

## API Overview

### Base URL
```
http://localhost:8080
```

### Authentication: account sessions and application keys

Choose the credential for the operation. An application API key is not an account sign-in token.

- **Manage applications and your account:** use the account access token returned by `POST /v1/auth/login` in `Authorization: Bearer <access_token>`. This includes `/v1/apps`, `/v1/admin/me`, `/v1/admin/logout` and account `/v1/billing` endpoints. Application ownership and team permissions still apply.
- **Integrate notification delivery:** use the application/environment API key for endpoints such as `/v1/users` and `/v1/notifications`. Keep it on your server. Use the matching environment key for environment-specific operations.
- **Dashboard references** beginning with `dashboard:` are not SDK keys. They require the signed-in dashboard user's access token and retain that user's permissions. Application owners can obtain their integration key in the application's Integration section; do not regenerate an existing key merely to start using the API.

Account session example (Bash with `curl` and `jq`; `FRN_EMAIL` and `FRN_PASSWORD` must already be set securely):

```bash
# BASE_URL includes /v1. Replace the host with your own deployment.
BASE_URL="http://localhost:8080/v1"
SESSION=$(jq -n '{email: env.FRN_EMAIL, password: env.FRN_PASSWORD}' |
  curl --fail-with-body --silent --show-error "$BASE_URL/auth/login" \
    -H 'Content-Type: application/json' --data-binary @-)
ACCESS_TOKEN=$(printf '%s' "$SESSION" | jq -er '.access_token')
REFRESH_TOKEN=$(printf '%s' "$SESSION" | jq -er '.refresh_token')

curl --fail-with-body --silent --show-error "$BASE_URL/apps?page=1&page_size=10" \
  -H "Authorization: Bearer $ACCESS_TOKEN"

curl --fail-with-body --silent --show-error --request POST "$BASE_URL/admin/logout" \
  -H "Authorization: Bearer $ACCESS_TOKEN"
unset SESSION ACCESS_TOKEN REFRESH_TOKEN
```

First-time accounts use `/v1/auth/register` followed by `/v1/auth/verify-otp`; registration alone does not issue a signed-in session. Login returns `user`, `access_token` and `refresh_token` at the top level. To refresh, send `{"refresh_token":"<refresh_token>"}` to `POST /v1/auth/refresh`, then replace both stored tokens with the returned pair.

`POST /v1/admin/logout` requires the access token and returns `200` with `{"message":"Logged out successfully"}`. It revokes the account's stored refresh tokens, including other sessions. Reusing a revoked refresh token returns `401`. Already-issued access tokens are validated separately and can remain usable until expiry; logout does not promise immediate access-token invalidation. Clients should always clear their own tokens, even when the logout request fails, and must not treat a failed request as confirmed server-side revocation.

Locally verified on 2026-11-30: unauthenticated logout `401`, signed-in logout `200`, and refresh after logout `401`. No production verification is implied. This section corrects the credential and logout guidance; the remaining endpoint examples are being reviewed with their respective end-to-end flows.

For application integration endpoints, the following header supplies the SDK key:

```http
Authorization: Bearer ${FRN_API_KEY}
```

**Example with curl:**
```bash
curl -X POST http://localhost:8080/v1/users \
  -H "Authorization: Bearer ${FRN_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "user-123",
    "email": "user@example.com"
  }'
```

**Example with PowerShell:**
```powershell
$headers = @{
    "Authorization" = "Bearer frn_YOUR_API_KEY"
    "Content-Type" = "application/json"
}
$body = @{
    external_id = "user-123"
    email = "user@example.com"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/v1/users" `
    -Method Post -Headers $headers -Body $body
```

## API Endpoints

### System Endpoints

#### Health Check
```http
GET /health
```
Returns service health status and database connectivity.

**Response:**
```json
{
  "service": "FreeRangeNotify",
  "version": "1.0.0",
  "database": "ok"
}
```

---

### Application Management (Account access token required)

#### Create Application
```http
POST /v1/apps
```
Create a new application and receive an API key.

Include `Authorization: Bearer <access_token>` from account login for every application-management request in this section. An application's SDK key does not authorize creating or managing account applications.

Optional header: `Idempotency-Key` (1–256 letters, digits, `.`, `_`, `:` or `-`). Reuse the same key and request details to recover the same application after a timeout; a changed request with that key returns HTTP 409. Keys are scoped to the authenticated creator. Requests without the header retain their existing behavior. Use a new key for every intended new application, including after deleting an earlier application. The dashboard sends this header automatically.

**Request Body:**
```json
{
  "app_name": "My App",
  "webhook_url": "https://example.com/webhook",
  "settings": {
    "rate_limit": 1000,
    "retry_attempts": 3,
    "enable_webhooks": true,
    "enable_analytics": true
  }
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "app_id": "uuid",
    "app_name": "My App",
    "api_key": "frn_FULL_API_KEY_HERE",
    "webhook_url": "https://example.com/webhook"
  }
}
```

#### Get Application
```http
GET /v1/apps/{app_id}
```

#### List Applications
```http
GET /v1/apps?page=1&page_size=10
```

#### Update Application
```http
PUT /v1/apps/{app_id}
```

Requires an account access token and application owner/admin permissions. Read the existing app first, then send only the intended changes:

```json
{
  "app_name": "Customer Notifications",
  "description": "Notifications for our customers"
}
```

An explicitly empty `description` clears it. Omitting `description`, or sending `null`, preserves the saved description for existing clients. Description is limited to 500 characters; a supplied nonempty application name must contain 3–100 characters. Name/description edits do not require organization reassignment or API-key regeneration. Omitted organization, webhook and settings fields retain their existing update semantics.

Success returns `{"success":true,"data":{...}}`. Check the returned `data.description` and reload `GET /v1/apps/{app_id}` to verify persistence. Missing/invalid account credentials are denied; editor/viewer roles and nonmembers cannot update the application. Validation failures must not partly change the saved record.

#### Delete Application
```http
DELETE /v1/apps/{app_id}
```

#### Regenerate API Key
```http
POST /v1/apps/{app_id}/regenerate-key
```

#### Get/Update Settings
```http
GET /v1/apps/{app_id}/settings
PUT /v1/apps/{app_id}/settings
```

---

### User Management (Protected)

All user endpoints require Bearer authentication.

These are application subscribers (your customers), not account administrators. Use the selected application's SDK key, or the signed-in dashboard's scoped reference plus its account token. Store the returned `user_id` for notification delivery. `external_id` is your system's identifier; it is not the account owner's ID.

#### Create User
```http
POST /v1/users
Authorization: Bearer ${FRN_API_KEY}
```

**Request Body:**
```json
{
  "external_id": "user-123",
  "full_name": "Example Customer",
  "email": "user@example.com",
  "phone": "+15550100123",
  "timezone": "America/New_York",
  "language": "en",
  "preferences": {
    "email_enabled": true,
    "push_enabled": false,
    "sms_enabled": false,
    "dnd": false,
    "daily_limit": 0,
    "quiet_hours": {
      "enabled": true,
      "start": "22:00",
      "end": "08:00"
    }
  }
}
```

Prefer the server-generated `user_id` and use `external_id` for your application's customer identifier. Internal user IDs are shared across applications; never reuse another application's ID. Phone is optional: omit it when no number is available. A country dial code alone is not a deliverable phone number. Send timezone and language at the top level, not inside preferences. Unknown legacy example names such as `external_user_id` or `phone_number` are not the request fields implemented by this API.

Creation returns HTTP 201 with `{"success":true,"data":{...}}`; read the created ID from `data.user_id`. Do not assume an arbitrary retry header makes subscriber creation idempotent. After an uncertain outcome, look up the known ID or external ID before creating another intended subscriber.

Creating an existing internal ID returns a conflict instead of replacing the saved subscriber, including when the attempted creation belongs to another application. Bulk creation reports duplicate-ID items as failures while retaining the original records. Use `PUT` to edit an existing subscriber.

#### Get User
```http
GET /v1/users/{user_id}
Authorization: Bearer ${FRN_API_KEY}
```

#### List Users
```http
GET /v1/users?page=1&page_size=10
Authorization: Bearer ${FRN_API_KEY}
```

Use `search` for the dashboard's text filter and retain the application's credential on every page. The list envelope includes `data.users` and `data.total_count`; keep pagination tied to the current filter. Existing default/page-size bounds are enforced by the server.

External-ID lookup and update are application-scoped:

```http
GET /v1/users/by-external-id/{external_id}
PUT /v1/users/by-external-id/{external_id}
```

#### Update User
```http
PUT /v1/users/{user_id}
Authorization: Bearer ${FRN_API_KEY}
```

For a basic name edit, send only the intended fields, for example `{"full_name":"Updated Customer Name"}`. If sending `preferences`, first read and preserve settings outside your editor, including category subscriptions, optional channel preferences and throttles. Do not replace the preference object with a small subset reconstructed from visible switches. Read back the user after saving to confirm the persisted result.

Subscriber IDs, application ownership, external lookup keys, billing metadata and existing notification references are preserved by the dashboard fixes in this testing campaign. API permission and validation checks still apply; a hidden or disabled button is not an authorization boundary.

#### Delete User
```http
DELETE /v1/users/{user_id}
Authorization: Bearer ${FRN_API_KEY}
```

---

### Device Management (Protected)

#### Add Device
```http
POST /v1/users/{user_id}/devices
Authorization: Bearer ${FRN_API_KEY}
```

**Request Body:**
```json
{
  "platform": "ios",
  "token": "device-token-abc123"
}
```

**Supported platforms:** `ios`, `android`, `web`

#### Get User Devices
```http
GET /v1/users/{user_id}/devices
Authorization: Bearer ${FRN_API_KEY}
```

#### Delete Device
```http
DELETE /v1/users/{user_id}/devices/{device_id}
Authorization: Bearer ${FRN_API_KEY}
```

---

### Preference Management (Protected)

#### Get Preferences
```http
GET /v1/users/{user_id}/preferences
Authorization: Bearer ${FRN_API_KEY}
```

#### Update Preferences
```http
PUT /v1/users/{user_id}/preferences
Authorization: Bearer ${FRN_API_KEY}
```

**Request Body:**
```json
{
  "email_enabled": true,
  "push_enabled": false,
  "sms_enabled": false,
  "dnd": false,
  "daily_limit": 12,
  "quiet_hours": {
    "enabled": true,
    "start": "23:00",
    "end": "07:00"
  }
}
```

This endpoint accepts preference fields, not a `channels` array. Update timezone and language through `PUT /v1/users/{user_id}`. Read the current preferences before changing them and preserve fields your editor does not expose.

### Subscriber to email workflow

Use the same application's credential throughout. First create or look up the subscriber using the user endpoints above and retain `data.user_id`. Use `external_id` to associate that subscriber with your customer record.

Create an email template with its declared variables:

```http
POST /v1/templates
Authorization: Bearer ${FRN_API_KEY}
Content-Type: application/json

{
  "app_id": "YOUR_APP_ID",
  "name": "customer_update",
  "channel": "email",
  "subject": "Update for {{.customer_name}}",
  "body": "<html><body><p>Hello {{.customer_name}}</p></body></html>",
  "variables": ["customer_name"]
}
```

Template creation returns HTTP 201 with the template object directly; retain its `id` (not `data.id`). Existing templates can be reused; do not recreate one for every recipient.

#### Template editing and preview: local verification, 2026-12-01

The local owner walkthrough verified source editing with both `{{.customer_name}}` and legacy `{{invoice_number}}` placeholders. `PUT /v1/templates/{id}` edits the current template in place. Retain its ID and existing declared variables/metadata when editing; use the explicit version endpoint when you need a new snapshot. The dashboard's Save Version and History controls use `POST` and `GET /v1/templates/{app_id}/{name}/versions`; the new version has its own ID. Version restore and later edits to historical versions were not exercised in this batch.

For a rendered preview, use the same application credential as creation:

```http
POST /v1/templates/YOUR_TEMPLATE_ID/render
Authorization: Bearer ${FRN_API_KEY}
Content-Type: application/json

{
  "data": {"customer_name": "Local Customer", "invoice_number": "LOCAL-001"},
  "editable": false
}
```

The response includes `rendered_body`. This is template markup, not permission for an API consumer to execute its scripts. The dashboard sanitizes its display copy; email preview remains in a sandbox. Preview sizing changes only the display viewport. Save Defaults updates `metadata.sample_data`; it does not change the literal HTML placeholders. Preserve other metadata keys when making this update.

`GET /v1/templates?limit=20&offset=0&search=invoice&channel=email` returns a direct object with `templates`, `total`, `limit` and `offset`. The existing list limit is at most 100. Library browsing uses `GET /v1/templates/library`; importing uses `POST /v1/templates/library/{name}/clone` with an empty JSON object. Default-scope Library import and save/reload were verified locally. Template creation/import retries, concurrency and unknown outcomes are not certified idempotent by this walkthrough; after a timeout, read back before submitting again.

Dashboard requests retain the account JWT in `Authorization` and send a non-secret `dashboard:{app_id}:{environment_id}` reference in `X-API-Key` for a selected environment. That reference alone returned 401. SDKs continue using their application/environment API credential, not a dashboard reference. The local campaign found unresolved environment failures: a development credential could read a known default template ID; Library import collided with a name in another environment; and a legacy workflow index omitted a stored UUID-scoped draft from its list. These flows are not accepted as isolated; see the campaign results for exact evidence. The source/sizing fixes do not resolve those backend failures.

Send using the saved subscriber and template IDs:

```http
POST /v1/notifications
Authorization: Bearer ${FRN_API_KEY}
Content-Type: application/json

{
  "user_id": "YOUR_USER_ID",
  "channel": "email",
  "template_id": "YOUR_TEMPLATE_ID",
  "priority": "normal",
  "data": {"customer_name": "Example Customer"}
}
```

HTTP 202 means the request was accepted, not that delivery finished. Retain the returned `notification_id` and read `GET /v1/notifications/{notification_id}` with the same application credential, or check its delivery status in Notifications. Delivery also depends on the configured email provider, the subscriber's preferences, quiet hours and rate limits. Use a local mail capture service for smoke tests; an accepted request alone does not verify an email arrived.

---

## Files & Attachments

FreeRangeNotify can attach files to notifications via one of three sources per
attachment: a public `url`, inline `content_base64`, or a managed `file_id`
returned by the Files API. See
[FILE_ATTACHMENTS_GUIDE.md](./FILE_ATTACHMENTS_GUIDE.md) for the full guide,
including the invoice-PDF walk-through, channel matrix, size limits, retention
rules, and SDK examples.

### Files endpoints

| Method   | Endpoint                          | Auth         | Purpose                                  |
|----------|-----------------------------------|--------------|------------------------------------------|
| `POST`   | `/v1/files`                       | API key      | Upload (multipart `file` field).         |
| `GET`    | `/v1/files`                       | API key      | List tenant files (`?limit=&offset=`).   |
| `GET`    | `/v1/files/:id`                   | API key      | File metadata.                           |
| `DELETE` | `/v1/files/:id`                   | API key      | Delete bytes + metadata.                 |
| `GET`    | `/v1/files/:id/content`           | API key      | Stream the bytes.                        |
| `GET`    | `/v1/files/:id/download-url`      | API key      | Mint a short-lived signed URL.           |
| `GET`    | `/v1/files/download/:id`          | Signature    | Public download (signature in querystring). |

---

## Data Models

### Application
```json
{
  "app_id": "uuid",
  "app_name": "string",
  "api_key": "string (masked after creation)",
  "webhook_url": "string (url)",
  "settings": {
    "rate_limit": "integer",
    "retry_attempts": "integer",
    "default_template": "string",
    "enable_webhooks": "boolean",
    "enable_analytics": "boolean"
  },
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### User
```json
{
  "user_id": "uuid",
  "app_id": "uuid",
  "external_id": "string",
  "email": "string (email format)",
  "phone": "string (E.164 format; optional)",
  "preferences": {
    "email_enabled": "boolean",
    "push_enabled": "boolean",
    "sms_enabled": "boolean",
    "quiet_hours": {}
  },
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### Device
```json
{
  "device_id": "uuid",
  "platform": "enum (ios, android, web)",
  "token": "string",
  "active": "boolean",
  "registered_at": "datetime",
  "last_seen": "datetime"
}
```

---

## Error Responses

All error responses follow this format:

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": {
      "field_name": "Specific validation error"
    }
  }
}
```

### Common Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_ERROR` | 400 | Request validation failed |
| `UNAUTHORIZED` | 401 | Missing authorization header |
| `INVALID_API_KEY` | 401 | Invalid or expired API key |
| `NOT_FOUND` | 404 | Resource not found |
| `INTERNAL_ERROR` | 500 | Internal server error |
| `DATABASE_ERROR` | 500 | Database operation failed |

---

## Rate Limiting

Rate limits are configurable per application (default: 1000 requests/minute).

**Headers returned:**
```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 950
X-RateLimit-Reset: 1638360000
```

---

## Pagination

The user list supports pagination with query parameters:

- `page` - Page number (starts at 1, default: 1)
- `page_size` - Items per page (default: 20, max: 100)

**Example:**
```http
GET /v1/users?page=2&page_size=20
```

**Response:**
```json
{
  "success": true,
  "data": {
    "users": [{"user_id":"2c614d4b-8752-41a2-87c8-f987873ca005","email":"customer@example.test"}],
    "total_count": 21,
    "page": 2,
    "page_size": 20
  }
}
```

---

## Filtering

Some endpoints support filtering:

**Applications:**
- `app_name` - Filter by application name

**Users:**
- `external_id` and `email` - Filter by an exact external ID or email address.
- `timezone` and `language` - Filter by saved delivery preferences.
- `search` - Search by name, email, internal ID, external ID or phone.
- `page` and `page_size` - Select a page of matching subscribers.

**Example:**
```http
GET /v1/users?search=john%40example.com&page=1&page_size=20
```

---

## Generating/Updating Documentation

### Generate Swagger Docs

```bash
# Using Makefile
make swagger

# Or directly
swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
```

### Format Swagger Annotations

```bash
make swagger-fmt
```

---

## Using Swagger UI

1. **Start the server:**
   ```bash
   docker-compose up -d
   # or
   go run cmd/server/main.go
   ```

2. **Open Swagger UI:**
   Navigate to `http://localhost:8080/swagger/index.html`

3. **Authorize (for protected endpoints):**
   - Click "Authorize" button at the top
   - Enter your API key: `frn_YOUR_API_KEY`
   - Click "Authorize" then "Close"

4. **Try out endpoints:**
   - Expand any endpoint
   - Click "Try it out"
   - Fill in parameters/body
   - Click "Execute"
   - View response

---

## Postman Collection

You can import the OpenAPI spec into Postman:

1. Open Postman
2. Click "Import"
3. Select "Link" tab
4. Enter: `http://localhost:8080/swagger/doc.json`
5. Click "Continue" and "Import"

---

## Integration Examples

### JavaScript/Node.js
```javascript
const axios = require('axios');

const api = axios.create({
  baseURL: 'http://localhost:8080',
  headers: {
    'Authorization': 'Bearer frn_YOUR_API_KEY',
    'Content-Type': 'application/json'
  }
});

// Create user
const response = await api.post('/v1/users', {
  external_id: 'user-123',
  email: 'user@example.com'
});
```

### Python
```python
import requests

headers = {
    'Authorization': 'Bearer frn_YOUR_API_KEY',
    'Content-Type': 'application/json'
}

response = requests.post(
    'http://localhost:8080/v1/users',
    headers=headers,
    json={
        'external_id': 'user-123',
        'email': 'user@example.com'
    }
)
```

### Go
```go
client := &http.Client{}
body := strings.NewReader(`{"external_id":"user-123","email":"user@example.com"}`)

req, _ := http.NewRequest("POST", "http://localhost:8080/v1/users", body)
req.Header.Set("Authorization", "Bearer frn_YOUR_API_KEY")
req.Header.Set("Content-Type", "application/json")

resp, _ := client.Do(req)
```

---

## Support

For API support or questions:
- Email: support@freerangenotify.com
- Documentation: http://localhost:8080/swagger/
- GitHub: https://github.com/the-monkeys/freerangenotify

---

## Webhook Rich Content (Discord / Slack / Teams)

The `POST /v1/notifications`, `POST /v1/notifications/bulk`, `POST /v1/notifications/broadcast`, and `POST /v1/notifications/quick-send` endpoints accept the following **optional** top-level fields when the resolved channel is `webhook` (or kind-specific aliases `discord`, `slack`, `teams`). Unsupported fields for a given target degrade gracefully — a payload that requests a poll on Slack will render the choices as a numbered list rather than failing.

### Per-provider capability matrix

| Field         | Discord  | Slack       | Teams      | Generic webhook |
| ------------- | -------- | ----------- | ---------- | --------------- |
| `attachments` | yes      | yes         | yes        | passed through  |
| `actions`     | markdown | buttons     | buttons    | passed through  |
| `fields`      | yes      | yes         | FactSet    | passed through  |
| `mentions`    | yes      | yes         | yes        | n/a             |
| `poll`        | native   | numbered    | numbered   | passed through  |
| `style.color` | yes      | sidebar bar | themeColor | n/a             |

Notes:
- Discord incoming webhooks do not accept interactive components, so `actions` render as a markdown link list inside the embed.
- Slack and Microsoft Teams incoming webhooks have no native poll element, so `poll` renders as a numbered list of choices in the message body.
- `style.severity` accepts `info | success | warning | danger` and is mapped to a per-provider color preset. `style.color` (hex) overrides the preset.
- `mentions[].platform` must equal the resolved target (`discord` / `slack` / `teams`); mentions whose platform does not match are silently dropped by the renderer.

### Example: Slack alert with fields, actions, and severity color

```http
POST /v1/notifications
Authorization: Bearer ${FRN_API_KEY}
Content-Type: application/json

{
  "user_id": "u_alice",
  "channel": "webhook",
  "priority": "high",
  "webhook_target": "Slack Alerts",
  "title": "Database CPU > 90%",
  "body": "Sustained high CPU on db-prod-1 for 5m.",
  "fields": [
    { "key": "Host",     "value": "db-prod-1", "inline": true },
    { "key": "Region",   "value": "us-east-1", "inline": true },
    { "key": "Severity", "value": "high",      "inline": true }
  ],
  "actions": [
    { "type": "link", "label": "Acknowledge", "url": "https://oncall.example.com/ack/123", "style": "primary" },
    { "type": "link", "label": "Runbook",     "url": "https://wiki.example.com/runbooks/db-cpu" }
  ],
  "style": { "severity": "danger" }
}
```

### Example: Discord poll with attachment

```http
POST /v1/notifications
Authorization: Bearer ${FRN_API_KEY}
Content-Type: application/json

{
  "user_id": "u_team_lead",
  "channel": "webhook",
  "priority": "normal",
  "webhook_target": "Discord Alerts",
  "title": "Friday lunch order",
  "body": "Vote by 11:30.",
  "poll": {
    "question": "Where to?",
    "choices": [
      { "label": "Tacos" },
      { "label": "Pizza" },
      { "label": "Sushi" }
    ],
    "duration_hours": 2
  },
  "attachments": [
    { "type": "image", "url": "https://picsum.photos/seed/lunch/600/300", "name": "menu.jpg" }
  ]
}
```

### SDK helpers

The Go and JavaScript SDKs ship one-line builders that pre-populate `channel` and `webhook_target`:

```go
// Go
import "github.com/the-monkeys/freerangenotify/sdk/go/freerangenotify"

p := freerangenotify.NewSlackAlert("Slack Alerts", "Database CPU > 90%", "Sustained high CPU on db-prod-1 for 5m.", "danger").
    WithFields(
        freerangenotify.ContentField{Key: "Host", Value: "db-prod-1", Inline: true},
        freerangenotify.ContentField{Key: "Region", Value: "us-east-1", Inline: true},
    ).
    WithActions(
        freerangenotify.ContentAction{Type: "link", Label: "Acknowledge", URL: "https://oncall.example.com/ack/123", Style: "primary"},
    ).
    To("u_alice")
_, _ = client.Notifications.Send(ctx, p)
```

```ts
// TypeScript
import { FreeRangeNotify, webhook } from '@freerangenotify/sdk';

const params = {
    ...webhook.slack('Slack Alerts', 'Database CPU > 90%', 'Sustained high CPU on db-prod-1 for 5m.', 'danger'),
    user_id: 'u_alice',
    fields: [
        { key: 'Host',   value: 'db-prod-1', inline: true },
        { key: 'Region', value: 'us-east-1', inline: true },
    ],
    actions: [
        { type: 'link', label: 'Acknowledge', url: 'https://oncall.example.com/ack/123', style: 'primary' },
    ],
};
await client.notifications.send(params);
```

---

## WhatsApp Rich Templates

See [docs/openapi/whatsapp-rich.yaml](../docs/openapi/whatsapp-rich.yaml) for the full OpenAPI fragment covering authoring, sync, preview, click attribution, and Twilio webhooks.

### Authoring

`POST /v1/whatsapp/rich-templates` validates a typed template, submits it to every configured provider (Meta Cloud API and/or Twilio Content API), and persists the resulting bindings. Meta failures return 400 with the rejection reason; Twilio submission is best-effort and reconciled via the sync endpoint.

Example carousel payload:

```json
{
  "kind": "carousel",
  "name": "diwali_carousel",
  "language": "en_US",
  "body": "Hi {{1}}, check these out:",
  "cards": [
    {
      "header_image_url": "https://cdn.example.com/p1.jpg",
      "body": "Trendy Polo {{1}}",
      "buttons": [
        { "type": "URL", "text": "Shop", "url": "https://shop.example/p/{{1}}", "track_clicks": true }
      ]
    },
    {
      "header_image_url": "https://cdn.example.com/p2.jpg",
      "body": "Classic Shirt {{1}}",
      "buttons": [
        { "type": "URL", "text": "Shop", "url": "https://shop.example/p/{{1}}", "track_clicks": true }
      ]
    }
  ]
}
```

### Listing, sync, preview

- `GET /v1/whatsapp/rich-templates?kind=carousel&status=approved&limit=50` — paginated list.
- `POST /v1/whatsapp/rich-templates/{id}/sync` — re-fetch provider approval state.
- `POST /v1/whatsapp/rich-templates/{id}/preview` — render with a `variables` map, returns Meta wire-format JSON for inspection.

### Sending

Reference an approved rich template from any send path by attaching the typed payload to `data.whatsapp_rich`. When this object carries a `template_id`, `content_sid` is not required on the request:

```json
{
  "channel": "whatsapp",
  "user_id": "user-internal-uuid",
  "data": {
    "whatsapp_rich": {
      "template_id": "rich-tpl-abc123",
      "variables": { "1": "Asha" },
      "cards": [
        { "variables": { "1": "Polo" },  "button_values": ["polo-sku"] },
        { "variables": { "1": "Shirt" }, "button_values": ["shirt-sku"] }
      ]
    }
  }
}
```

The worker resolves `template_id` against the configured provider before dispatch:

- **Meta path**: `whatsapp_rich` is expanded into the provider's interactive/template JSON.
- **Twilio path**: `whatsapp_rich` is flattened into `content_sid` + `content_variables`, with carousel per-card overrides emitted as `<card_index>.<position>` keys (1-indexed).

### Click attribution

Buttons with `track_clicks: true` are wrapped at render-time with a signed `/v1/r/{sig}` redirect so taps land in the analytics index. `server.public_url` must be set for wrapping to take effect — when it is empty, URLs degrade to pass-through and a warning is logged at boot.

### Twilio webhooks

- `POST /v1/webhooks/twilio/content-status` — Twilio Content API approval updates. The handler maps `ContentSid` → FRN-side `TwilioBinding` via the rich-template service. Always returns 200 to prevent retries.
- `POST /v1/webhooks/twilio/whatsapp` — Twilio Programmable Messaging inbound webhook for replies, button taps, and list selections. Resolves the target FRN app by matching `To` against `application.Settings.WhatsApp.FromNumber`, then forwards a normalised `InboundMessage` to the WhatsApp service which emits `whatsapp.button_clicked` / `whatsapp.list_selected` / `whatsapp.text_received` workflow events. Signature is verified against `providers.whatsapp.auth_token` when configured; requests with a bad signature are rejected with `403`.

---

## OTP as a Service

OpenAPI fragment: [docs/openapi/otp.yaml](../docs/openapi/otp.yaml).

A programmatic one-time-passcode API for sign-in, sign-up, step-up auth, and transaction confirmation flows over **SMS**, **WhatsApp**, and **Email**. The send path reuses the standard notification pipeline (templates, providers, credit billing); the verify path adds constant-time comparison, atomic attempt counting, and per-recipient rate limiting that is not safe for customers to reimplement on top of `/v1/notifications` directly.

### Endpoints

| Method | Path             | Purpose                                          |
| ------ | ---------------- | ------------------------------------------------ |
| POST   | `/v1/otp/send`   | Generate a code, hash it, dispatch via channel   |
| POST   | `/v1/otp/verify` | Verify a code against a `request_id`             |
| POST   | `/v1/otp/resend` | Re-issue a fresh code (60 s cooldown per record) |

All three require the `X-API-Key` header. `app_id` is derived from the key server-side — never accepted from the request body.

### Quick start

**1. Send a code (SMS, defaults — 6 digits, 5 minutes, 5 attempts):**

```bash
curl -X POST http://localhost:8080/v1/otp/send \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"channel":"sms","recipient":"+14155551212"}'
```

```json
{
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "notification_id": "abc123",
  "channel": "sms",
  "expires_at": "2026-05-24T12:35:00Z",
  "ttl_seconds": 300,
  "max_attempts": 5
}
```

**2. Verify the code:**

```bash
curl -X POST http://localhost:8080/v1/otp/verify \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"request_id":"550e8400-e29b-41d4-a716-446655440000","code":"482913"}'
```

Success: `200 OK` with `{"verified": true, "verified_at": "..."}`.
Wrong code: `400` with `{"verified": false, "error": "invalid_code", "attempts_remaining": 4}`.

**3. Resend (after the 60 s cooldown):**

```bash
curl -X POST http://localhost:8080/v1/otp/resend \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"request_id":"550e8400-e29b-41d4-a716-446655440000"}'
```

### Channels & recipient formats

The recipient is identified by **exactly one** of three body fields. The `channel` field selects which contact address is used.

| Identifier   | What you pass                            | Resolution                                                                                         |
| ------------ | ---------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `recipient`  | Raw email / E.164 phone                  | Auto-creates a user record (with `EmailEnabled`/`SMSEnabled`/`WhatsAppEnabled` all `true`) on first send. |
| `user_id`    | Internal FRN `user_id` (UUID)            | Loads the user record; uses `email` for `email`-channel sends and `phone` for `sms`/`whatsapp`. Cross-tenant probes return `404`. |
| `external_id`| Caller-owned external identifier         | Looked up via the users index; same channel-address rules as `user_id`.                            |

Raw-recipient address formats:

| Channel    | Format                            |
| ---------- | --------------------------------- |
| `sms`      | E.164, e.g. `+14155551212`        |
| `whatsapp` | E.164, e.g. `+14155551212`        |
| `email`    | RFC 5322 address                  |

When `user_id` / `external_id` is supplied but the resolved user has no value for the field the channel needs, the API returns `400` with `error: "otp: resolved user has no address for the requested channel"`.

Example — send by `external_id`:

```bash
curl -X POST http://localhost:8080/v1/otp/send \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"channel":"email","external_id":"customer_ext_42"}'
```

### Customising the message body

Bring-your-own body via `template_body`. It **must** contain a `{{code}}` placeholder. Supported placeholders:

| Placeholder                          | Value                                |
| ------------------------------------ | ------------------------------------ |
| `{{code}}`, `{{ code }}`, `{{.code}}`| The generated OTP                    |
| `{{ttl}}`, `{{ ttl }}`, `{{.ttl}}`   | TTL **in minutes** (e.g. `5`)        |
| `{{<key>}}` from `template_data`     | Any extra string variable you pass   |

Example:

```json
{
  "channel": "whatsapp",
  "recipient": "+14155551212",
  "template_body": "Your {{app_name}} code is {{code}}. Expires in {{ttl}} minutes.",
  "template_data": { "app_name": "Acme" }
}
```

If `template_body` is omitted, a channel-appropriate default is used (e.g. `Your verification code is 482913. It expires in 5 minutes.`).

### Code generation knobs

| Field          | Default | Range  | Behaviour                                                                                                       |
| -------------- | ------- | ------ | --------------------------------------------------------------------------------------------------------------- |
| `length`       | 6       | 4–10   | Number of characters in the code.                                                                               |
| `alphanumeric` | false   |        | When `true`, codes draw from `ABCDEFGHJKLMNPQRSTUVWXYZ23456789` — lookalikes `0/O`, `1/I/l` are excluded.       |
| `ttl_seconds`  | 300     | 30–900 | Code lifetime (max 15 minutes).                                                                                 |
| `max_attempts` | 5       | 1–10   | Verify attempts allowed before the record is locked out (`attempts_exhausted`).                                  |

### Security model

- **Storage**: Only `SHA-256(code + 16-byte random salt)` is persisted in Redis under `frn:otp:api:<request_id>`. The plaintext code is discarded immediately after dispatch and is never logged.
- **Verification**: `crypto/subtle.ConstantTimeCompare` guards against timing oracles. Attempt counting uses an atomic Redis `WATCH/MULTI` loop so concurrent guesses cannot exceed `max_attempts`.
- **Per-recipient rate limit**: A fixed window of 5 sends per `(app_id, recipient)` per 10 minutes (`frn:otp:rl:...`). Exceeding it returns `429`.
- **Resend cooldown**: 60 seconds per `request_id`, enforced server-side. Resend re-mints a new code and resets the attempt counter; the previous code is invalidated.
- **Tenant isolation**: `app_id` is sourced from `c.Locals("app_id")` set by the API-key middleware. Cross-tenant `request_id` access is impossible because each record is keyed by a v4 UUID issued by FRN.

### Error reference

| HTTP | `error`              | Cause                                                            | Endpoint(s)         |
| ---- | -------------------- | ---------------------------------------------------------------- | ------------------- |
| 400  | _validation message_ | Bad JSON, missing required field, or DTO tag violation           | send / verify / resend |
| 400  | _validation message_ | Invalid channel, recipient, length, TTL, attempts, or template   | send / resend       |
| 400  | `invalid_code`       | Code mismatch (response also carries `attempts_remaining`)       | verify              |
| 400  | `attempts_exhausted` | `max_attempts` reached on this `request_id`                      | verify              |
| 401  | _auth message_       | Missing / invalid `X-API-Key`                                    | all                 |
| 404  | `not_found`          | `request_id` does not exist (or already expired and purged)      | verify / resend     |
| 409  | `already_verified`   | The OTP was already consumed                                     | resend              |
| 409  | `resend_cooldown`    | Within the 60 s cooldown                                         | resend              |
| 410  | `expired`            | OTP TTL elapsed                                                  | verify / resend     |
| 429  | `rate_limited`       | Per-recipient send budget exceeded                               | send / resend       |
| 500  | `internal_error`     | Unhandled server failure                                         | all                 |

### Billing

Each `send` (and each `resend`) dispatches one notification through the standard pipeline, which charges the per-channel credit rate just like `/v1/notifications`. **There is no separate OTP rate card.** The OTP endpoints are a thin policy layer (generate → hash → verify) on top of channels you are already paying for.

### UI integration

The FRN dashboard intentionally does **not** expose OTP authoring/inspection screens in v1. Rationale:

- The OTP API is a programmatic, server-to-server feature consumed by customer applications via curl / SDKs — not by dashboard operators.
- The dashboard already exposes template editors and an ad-hoc "Send SMS" composer for operator-driven messaging; reusing those surfaces for OTP would conflate ephemeral auth state with persisted broadcast templates.
- OTP records are short-lived (≤ 15 minutes) and security-sensitive (plaintext discarded, salt rotated per record), so a "browse recent OTPs" panel would either be useless (only hashes) or actively harmful (if it leaked plaintext into the UI).
- Standard delivery analytics (provider status, latency, cost) for each OTP are already visible via the linked `notification_id` in the existing notifications dashboard.

A future "Auth diagnostics" panel surfacing `request_id`, channel, status, and attempts (without ever exposing the code) can be added if customer demand materialises; it is explicitly out of scope here.

### SDKs

Both first-party SDKs ship typed OTP sub-clients:

- **Go** — `client.OTP.Send / Verify / Resend` with `errors.Is`-matchable sentinels (`ErrOTPInvalidCode`, `ErrOTPAttemptsExhausted`, `ErrOTPExpired`, `ErrOTPNotFound`, `ErrOTPAlreadyVerified`, `ErrOTPResendCooldown`, `ErrOTPRateLimited`). The underlying `*APIError` is reachable via `errors.As`.
- **TypeScript / JavaScript** — `client.otp.send / verify / resend` throwing `OTPError` with a typed `code` discriminator (`invalid_code` · `attempts_exhausted` · `expired` · `not_found` · `already_verified` · `resend_cooldown` · `rate_limited`). On `invalid_code`, `err.attemptsRemaining` is populated.

See the in-product docs (`/docs/otp` in the dashboard) for runnable Go and TypeScript snippets covering the full send → verify → resend flow.
