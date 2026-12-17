# MSG91 SMS and OTP; retire Twilio integrations

Status: accepted scope. After selecting Revise, the user clarified that no design changes were requested and that the necessary code changes should proceed. Local implementation only, on `codex/business-billing-end-to-end`. No push, CI, PR, paid sends or production changes.

## Intent and selected approach

The user requires MSG91 for ordinary SMS and SMS OTP, phone verification before customer sends, and retirement of Twilio from both SMS and WhatsApp. Existing stored data must be preserved. WhatsApp delivery remains excluded from this release's test campaign.

Replacing SMS alone would leave the explicitly unwanted Twilio WhatsApp integration. Deleting historical Twilio records would violate preservation requirements. The selected approach is to retire Twilio runtime adapters, registration, credentials UI and actionable API routes while retaining compatibility with historical stored representations. Add MSG91 through the existing connection, delivery admission, budget, OTP and receipt paths. Never reinterpret an old Twilio credential or queued delivery as MSG91.

## Delivery behavior

- Ordinary SMS uses MSG91's HTTPS v5 Flow API with an explicit MSG91 SMS template ID and case-sensitive variables. A local FRN template is not automatically a registered MSG91 template. Missing mappings, credentials or destination reject before enqueue/provider dispatch. No fallback to Twilio or another system account.
- SMS OTP uses MSG91's HTTPS v5 OTP endpoint with an explicit OTP template ID. FRN supplies the generated code so its existing hashed proof, expiry, attempt limits, replay protection and atomic verification remain authoritative. No OTP/authkey in public responses or logs. This is distinct from ordinary Flow SMS.
- Account phone verification uses this same OTP transport and existing internal rate/spend limits. This bootstrap operation may send a verification code to the account's requested number before it is verified; it cannot unlock general SMS until proof verification succeeds.
- Customer SMS/OTP admissions require the application's owner to have a verified phone, for system and customer credentials alike. This extends the existing backend system-owner check to the user's stated requirement; UI gating must agree. Merely having a subscriber phone number does not verify the sending account.
- Use the existing encrypted per-application connection model for customer credentials, explicit system configuration for platform credentials, bounded HTTP timeouts, no redirects, redacted failures and definitive-versus-unknown acceptance outcomes. Provider acceptance is not handset delivery. Do not retry an unknown outcome as a new message.

## Twilio retirement and compatibility

- Remove Twilio as an available SMS/WhatsApp provider, OAuth/setup option, template authoring/approval/sync action and outbound/inbound integration. Remove its active configuration and SDK dependency when unused. Keep Meta WhatsApp code outside this change except shared UI needed to retire Twilio; keep WhatsApp visibly unavailable for this release.
- Historical notification/template/connection documents, ownership, IDs, bindings, receipt IDs and secrets remain intact on disk. Old API representations remain readable with masked secrets. Retired send/retry paths return an explicit unavailable/retired result and perform no external call; they must not silently select MSG91 or Meta.
- No stored-record migration, invoice change, automatic cancellation, provider credential transfer or deletion. Existing ambiguous/queued Twilio outcomes remain reviewable and unresolved rather than being re-sent.

## Acceptance and verification

1. Capture owned synthetic fixture state and retain the existing original preservation failure openly. Do not replace the original baseline.
2. Test both MSG91 transports against local HTTP servers: expected headers/body/phone normalization, template variables and OTP code; configuration/validation failures; provider rejection, rate limit, malformed response, timeout and unknown acceptance; secret redaction and concurrent app credential isolation.
3. Test phone verification bootstrap, wrong/expired/replayed code, rate/spend limits and verified/unverified owner policy for ordinary SMS and customer OTP. Missing credentials must cause no partial send.
4. Test successful receipt/history, sequential/concurrent retries and changed-payload idempotency behavior where supported. Test Quick Send, Bulk Send and Broadcast for ordinary SMS; test the existing OTP API journey separately rather than inventing an OTP mode on the notification form.
5. Assert no Twilio runtime requests remain, no new Twilio selection is available, historical records still load and denied legacy actions preserve stored state. Run dependent Meta and email regressions without testing live WhatsApp delivery.
6. Verify changed screens in the inbuilt browser at measured phone/tablet/desktop widths, keyboard and validation states; perform focused independent review for the security and admission changes. One local commit per independently verified change.

Real MSG91 acceptance/handset delivery requires authorized test credentials, registered SMS/OTP templates and a designated recipient. Until supplied, mark live provider delivery BLOCKED and local contract tests separately PASS/FAIL. No paid call is authorized by a successful mock test.

## Authoritative API references

- [MSG91 Send SMS](https://docs.msg91.com/en/sms/send-sms)
- [MSG91 SendOTP](https://docs.msg91.com/otp/sendotp)

## Builder-check decisions

The independent source review found that existing customer OTP dispatch includes plaintext in notification body/data despite hashed customer proof storage. Account phone bootstrap stores a plaintext, expiring internal proof rather than the hashed customer proof. The migration must not claim these are already private or equivalent.

- Add a typed, private MSG91 transport payload containing purpose (`sms` or `otp`), immutable provider template ID, case-sensitive variable values, destination, notification identity and OTP expiry/code when applicable. A connection revision holds explicit registered-template bindings and their canonical bodies; do not infer the provider template from a mutable FRN template at worker time. Quote segment units against that canonical rendered body.
- Seal admitted MSG91 payloads with the existing authenticated connection codec, binding app/environment/connection revision and notification identity. The persisted quote digest includes the sealed envelope and destination; it must change for a changed purpose, template or variable payload. The worker decrypts and validates the admitted payload rather than rebuilding it from current configuration. PreparedDelivery carries only an in-memory decrypted payload. Remove new MSG91 OTP code/body plaintext from notification transport/history representations and redact OTP notification response data. Never expose an OTP in an HTTP transport error containing the query URL.
- New MSG91 admission requires an internal server marker, an immutable delivery snapshot and sealed payload. Old SMS without that admission, stored Twilio snapshots, retries and recovery cannot be reinterpreted as MSG91. Return an explicit retired/reconciliation outcome without provider traffic. Existing stored records and pending proofs are not rewritten.
- Keep existing phone-bootstrap proof storage/atomic-verification compatibility and expiry; changing that internal proof representation is not needed for the provider replacement. Bootstrap sends directly with the platform OTP binding and existing phone verification spend/rate gates. It does not use the customer owner-verification gate.
- SMS OTP supports numeric 4–9 digit codes, matching MSG91. Reject length 10 or alphanumeric SMS before replacing/storing an active proof or enqueueing; email OTP keeps its existing contract. Existing proofs remain verifiable locally until their original expiry. No silent truncation or normal-SMS fallback.
- Add explicit MSG91 sender/account budgets using the existing atomic budget mechanism, rather than assuming its current Exotel-only branch applies. Require a configured policy and use canonical rendered segment units. Platform phone bootstrap retains its separate budget and does not double-charge this customer budget.
- Expose the sending application's owner-verification status to authorized members so the UI and backend apply the same owner policy for system and customer credentials. An unverified member of a verified owner's application must not receive an incorrect personal-phone gate.
- Preserve locally stored Twilio history/bindings offline. Remote-only Twilio List/Get, authoring, approval, callback and send operations become explicitly retired; no new Twilio HTTP requests. Retaining old JSON field representations is compatibility, not an available Twilio integration.

Observed MSG91 account prerequisite: its SendOTP template list was empty during the authorized read-only browser inspection. No authkey was read, template provisioned, account setting changed or paid message sent.

## Existing campaign constraints

The local business-billing module remains disabled to prevent shared-fixture background reminder writes. Its original invoice preservation delta and unavailable original worker image remain unresolved in the smoke results. MSG91 work must not re-enable these jobs or overwrite protected records. Production usage and growth metrics remain unknown; synthetic tests are excluded.
