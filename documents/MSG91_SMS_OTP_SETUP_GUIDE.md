# MSG91 SMS and OTP setup

Local source implementation, 2026-12-01. Live MSG91 delivery has not been verified. WhatsApp is Upcoming. The former Twilio SMS and WhatsApp integrations are retired; historical records and stored credentials are preserved without automatic replay or migration.

## Before sending

The application's owner must verify their phone in their account profile. This applies to platform and business-owned SMS credentials, including customer OTP. A member's verified phone does not substitute for the owner's verification. Phone verification itself uses a separately configured platform OTP binding and its own limits; it does not require an already verified owner.

Create and obtain approval for the required templates in MSG91. Ordinary SMS uses the [Flow SMS API](https://docs.msg91.com/en/sms/send-sms); OTP uses the separate [SendOTP API](https://docs.msg91.com/otp/sendotp). A FreeRange template does not register a template with MSG91. SMS and OTP template IDs are not interchangeable.

## Business account connection

Open the application's Settings, then **SMS and OTP — MSG91**. Select MSG91 and My business account. Enter your sender header and authkey. The authkey is stored encrypted; subsequent reads expose only whether it is configured. Leaving its field blank retains an existing MSG91 authkey. A retired Twilio token cannot be reused as an authkey.

Add each registered template with its purpose, exact MSG91 ID and approved message text. Enter variable names with their exact case and map them to notification data keys. For example, approved text `Hello ##NAME##` can map MSG91 variable `NAME` to data key `customer_name`. Duplicate variable names are rejected. OTP code placeholder `##OTP##` is supplied internally; do not map the code from public notification data.

Optionally bind an entry to a specific FreeRange template ID. An empty FreeRange ID selects that purpose's default binding for sends without an FRN template ID. It does not match every named FRN template. The rendered message must match the registered binding; changing the notification body does not change MSG91's approved template.

Set message/segment capacity, daily segment/spend limits, maximum segments and the verified vendor cost per segment in minor currency units. Supply currency, a provider rate reference and confirmation date. Use the rate applicable to your own account; there is no supplied live MSG91 price. Estimated provider spend and FreeRange credits are separate, and actual invoices can differ. Shared credential limits apply across applications and senders, alongside sender segment limits.

Save, reload and check configuration. Configuration checks do not send a message or prove template approval or handset delivery. Application owners/admins can manage connections when connection writes are enabled; other members see read-only configuration. A stale revision must be reloaded before editing again.

## Platform account

The operator configures `providers.msg91.enabled`, `authkey`, `sender_id`, `templates_json` and `limits`. The example configuration stays disabled with empty credentials and zero budget values. Populate verified limits and registered bindings before activation. Use raw JSON for `templates_json` so variable case survives configuration loading. Do not place real keys in source control or browser configuration.

Platform credentials, sender, registered templates and budgets belong to the operator. Selecting Platform account does not submit or borrow the customer's old credential or template fields. Dedicated bootstrap OTP requires an OTP binding without a FreeRange template ID.

## Sending and recovery

Choose an existing subscriber with the correct phone and an explicitly mapped template in Notifications. Quick Send, Bulk and Broadcast ordinary SMS use the same admission boundary. Quick Send inline SMS uses the default SMS binding without creating a local template; its variables render before matching approved text. Named templates retain their mapped FreeRange IDs. SMS requires an existing subscriber with a phone; an unknown email address does not create a phone-less subscriber. An undeliverable recipient returns a client error. Customer OTP uses the OTP API, with numeric codes of 4–9 digits; unsupported SMS formats reject before replacing an active proof. Email OTP keeps its existing contract.

Approved content, purpose, recipient, connection revision and provider identity are frozen at admission. Later profile/configuration changes cannot redirect queued messages. A retired Twilio delivery or legacy SMS without an admission requires reconciliation; it is never silently sent through MSG91. Existing stored OTP proofs remain locally verifiable until their original expiry.

An explicitly selected FreeRange template must exist and belong to the sending application, including Bulk/Broadcast requests that also supply inline text. Omit the template selection when sending inline content. Historical queued messages retain their missing-template inline fallback; a resolved template from another application is quarantined without rendering or rewriting the queued record.

A timeout can occur after provider acceptance. Unknown outcomes are not permission to send again; inspect the notification receipt before starting another delivery. Configuration, local transport captures, a provider acceptance receipt and actual handset delivery are distinct checks.

For Quick, Single, Bulk, Batch and Broadcast API retries, supply the same `Idempotency-Key` only for an identical request in the same application, environment and endpoint. Keys contain 1–256 ASCII letters, digits, underscores or hyphens. `X-Idempotency-Key` is an alias; both headers must agree when supplied together. Unsupported keys return 400, conflicting or pending requests return 409, and unavailable idempotency storage returns 503 before a keyed send starts. Requests without a key remain independent sends.

Completed response receipts are retained for 24 hours. Incomplete claims after an interruption, server/serialization failure or receipt-write loss do not expire automatically and require reconciliation. Receipts from before the endpoint-aware fingerprint require reconciliation without overwriting their stored contents. Check the existing outcome before choosing a new key; a new key or an expired completed receipt does not provide duplicate protection for an earlier send. This retry contract applies to these notification endpoints; unrelated application-creation idempotency is unchanged.

## Current acceptance limits

The read-only inspected MSG91 account had no SMS or OTP templates. No key was read, template provisioned or paid message sent. Live acceptance needs designated registered templates, secret configuration, a recipient and paid-send authorization. The source tests use isolated captures; the running local API/worker must match the source before browser save/reload is certified. The full notification matrix remains in progress.
