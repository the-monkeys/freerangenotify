# Channels

Create an application in the dashboard, then use its API key from your backend. The app ID identifies the application; it is not a credential. See [Authentication](/docs/authentication) and [Notifications](/docs/notifications) for the common send/status contract. HTTP 202 means queued, not delivered. Inspect the returned notification ID with `GET /v1/notifications/{id}`.

## Email and custom SMTP

In your application's Settings, configure Email with the SMTP host, port, username, password and sender required by your mail service. TLS and verified senders must match that service. Credentials belong to that application; another application's SMTP configuration does not configure yours. A provider authentication failure requires correcting credentials; retrying will not repair them. The operator can also configure shared email providers. [Attachments](/docs/file-attachments) describes ordinary files and inline CID images supported by the email adapters.

## SMS and OTP — MSG91

The application's owner must have a verified phone before any customer SMS or SMS OTP send, with either platform or business credentials. A member's verified phone does not substitute. Add the ordinary SMS recipient's E.164 phone to their subscriber record. OTP also accepts a direct E.164 recipient.

In application Settings, open **SMS and OTP — MSG91**. For My business account, enter a fresh MSG91 authkey and approved sender header, and add registered template mappings for each purpose you need. Ordinary SMS uses MSG91 Flow; SMS OTP uses its separate OTP API. A local FreeRange template does not register a template with MSG91. Map the exact registered template ID, approved message body and case-sensitive variable names to notification data keys. Map each named FreeRange template ID explicitly; an entry with no FreeRange ID is only the default for sends without an FRN template ID.

Set verified per-segment cost, currency, rate reference, maximum segments and capacity/daily spend limits. Long or Unicode messages can use multiple billable segments. These limits and estimated vendor spend are separate from FreeRange credits. No universal per-message price is supplied. The platform account's key, sender, templates and limits are configured by the operator, and customer fields cannot override them. Check configuration sends no message and does not prove approval, balance or handset delivery.

See [OTP](/docs/otp) for numeric SMS codes. Phone verification bootstrap uses a dedicated platform OTP template and its own limits so an unverified owner can verify their account. An unconfigured deployment cannot send that proof. Source integration and a local capture are distinct from real MSG91 acceptance and handset delivery.

## WhatsApp — Upcoming

WhatsApp composition is unavailable in this release. Twilio SMS and WhatsApp integrations are retired. Historical messages, template bindings, connection revisions and stored credentials remain preserved; old queued work is not silently rerouted through MSG91 or Meta. Old authenticated Twilio remote-template URLs return HTTP410 without a provider request. The retained Meta backend contract is not a release UI activation path.

## Webhooks, push, inbox and real-time

[Webhooks](/docs/webhooks) covers generic receivers and registered Slack, Teams and Discord renderers. Push requires operator-enabled APNS/FCM credentials and a registered device token for the user. Device permission, token validity and platform payload limits apply.

`in_app` persists inbox notifications; `sse` delivers real-time events to a connected subscriber. Existing routes, event names and token exchange remain supported. See [In-App](/docs/in-app) and [SSE](/docs/sse). Neither channel requires SMTP or WhatsApp credentials. Delivery depends on connected clients and queue/provider capacity; acceptance is not an instant-delivery guarantee.
