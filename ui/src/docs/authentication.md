# Authentication

## Application keys for backend integrations

Create an app in **Applications**, then open **Integration**. The owner can reveal/copy its full key using the authorized action. Masked keys and `dashboard:APP_ID` references are not SDK credentials.

Use either header for app-scoped users, templates, notifications, files and OTP:

```http
Authorization: Bearer YOUR_API_KEY
```

```http
X-API-Key: YOUR_API_KEY
```

The key identifies the app and effective environment. An app ID is a reference, not a credential. Some DTOs, including template creation, still require the matching `app_id`.

## Dashboard JWT for account and app management

Use `Authorization: Bearer DASHBOARD_JWT` for login-protected app, environment and account management. An app key cannot create an application. Team roles restrict writes and key reveal. Middleware errors can have a nested `error` object; OTP verification uses separate flat error strings.

## Environment keys

Use the selected environment's full key when environments are enabled. Existing app keys retain legacy/default-environment behavior. Changing a dashboard environment does not change a deployed backend credential.

## Public browsers and mobile apps

Keep application keys on your backend. Authenticate your user there and request a short-lived [SSE token](/docs/sse), giving the browser only that token. Proxy CRUD and OTP through a backend that authorizes the end user. The existing React provider requires an app key; it is not a token-only browser API.

### Choose websites for one application

An owner or admin can open **Settings → Authentication & Security**. Use the list that matches what your website needs.

- **Websites for live notifications** controls new subscriber connections. Include the public `app_id` when opening the stream. A subscriber token is still required.
- **Websites for API requests (CORS)** restricts requests that carry an `Origin` header and use an application or environment key. Keep keys on your server. If your integration forwards a website origin, derive it from a trusted request and enforce your own user permissions. Requests without an Origin header and signed-in dashboard sessions keep their usual access checks.

Choose websites, enter one origin per line, then select **Save Configuration**. For example, use `https://shop.example.com`. A different port or subdomain needs its own entry. HTTP is available for local testing on localhost or a loopback address. Leave out paths and wildcards.

Each list uses the existing server policy until you save it. Saving an empty list blocks all websites for that list. To restore access, add the exact website and save again. Removing a website applies to the next request or stream connection. An existing stream can stay open until it disconnects or its token expires.

For app-specific API preflight checks, include the public ID in the URL, for example `/v1/notifications?app_id=YOUR_APP_ID`. Without an ID the server cannot identify the app during preflight. It checks the saved list again once the key identifies the app, even if the browser cached a previous approval. A browser may report a blocked origin as a network error. Check the exact scheme, hostname, port and app ID before retrying.

## Failures

401 means missing, invalid or expired credentials; 403 means insufficient access. Honor `Retry-After` on 429. Rotate keys deliberately and update backend secrets. Never put full keys in public docs, logs or support tickets.
