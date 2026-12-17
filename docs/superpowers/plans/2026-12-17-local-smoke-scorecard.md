# FreeRange Notify local release checks, 17 December 2026 IST

**63/76 passed (82.9%). 64/76 executed (84.2%).** 1 failed, 10 unverified and 2 awaiting external access. Release sign-off remains open.

The 5 December count of 3/16 measured checkpointed areas. It predates the return of Environments to scope. This new fixed sample tracks four named checkpoints per area plus eight release checks. Each has equal weight regardless of effort. The percentages apply only to these checkpoints. Full case inventory across controls, roles, states and viewports is unfinished. Earlier passes still belong to their original builds. Recheck affected paths on the final candidate.

See the [running record](2026-12-02-local-smoke-resume-context.md) for dates, fixtures, builds, outcomes and evidence paths. Numbers refer to its lines on 17 December. The [completion plan](2026-12-05-local-smoke-completion-plan.md) defines the wider scope. P means passed, F means failed, N means unverified or inconclusive, B means blocked. Count P and F as executed. Use area ID plus column to track each result. L means the main page had no document overflow at 390, 768 and 1440 CSS pixels in the inbuilt browser (line 414). It says nothing about individual popovers or devices.

| Area | Core | L | Access | Additional outcome | Record |
| --- | --- | --- | --- | --- | --- |
| A01 Overview | P Edit description and reload | P | P Viewer cannot save | P Switch apps and retain correct identity | 391, 502–527, 556 |
| A02 Subscribers | P Edit and preserve ID | P | P Viewer can search without write actions | P Invalid CSV rejected and repeat import skips duplicates | 392, 502–527, 556 |
| A03 Templates and Library | P Save two versions then roll back to v3 | P | P Viewer can preview without editing | P 85 reference templates retain IDs and versions | 393, 502–527, 556, legacy hash 9319d799a295 |
| A04 Notifications | P Mailpit attachment matches sent content | P | P Viewer has read-only history | P Show intended recipient before sending from a template | 495–558, 17 December preview retest |
| A05 Files | P Upload then download matching bytes | P | P Viewer can read without uploading | N Physical cleanup of expired files beyond the 410 response | 395, 502–527, 556 |
| A06 Digest Rules | P Batch per recipient | P | P Viewer history and Editor edit | P Disable queued In-App digest and confirm suppression | 598–660 |
| A07 Workflows | P Trigger once per reader for 16 topic members | P | P Viewer cannot cancel, Editor can | P Waiting Digest survives worker restart | 665–710, 869, 953 |
| A08 Schedules | P Observe live scheduled execution | P | P Viewer has read-only history | N Daylight-saving gap and repeat behavior on live worker | 398, 873, 886–887 |
| A09 Topics | P Add, reload, remove member | P | P Viewer can only read audience | P Search and clear selection across 15 + 1 entries | 399, 874, 941 |
| A10 Team | P Join with fresh invitation code | P | P Revoked viewer loses access | P Accept first code during invitation without resend | 870–872, 878, 17 December Amelia verification |
| A11 Providers | P Register and select configured provider | P | P Viewer has no register or remove action | P Discord readback through relay with PNG, file, link and poll text | 550–558, 595–596 |
| A12 Import | P Link templates and verify after reload | P | P Restricted roles cannot change resource links | P Unlink and recheck source and target | 875, 961–975 |
| A13 Settings | P Save retry configuration and reload | P | P Restrict changes to Owner and Admin | P Keyboard operate SMS and OTP sections independently | 281, 405, 875, 1008–1012 |
| A14 Integration | P Owner key rotation invalidates earlier key | P | P Viewer cannot reveal key | P Per-app browser origin control and proxy consistency | 294–297, 364, 875–876, 17 December SSE and API website retests |
| A15 Billing Setup | P Mock INR 147.50 checkout | P | N Restricted role in enabled billing fixture | P Partial and full refund with replay protection | 490–494 |
| A16 Billing & Licensing | P Filter by app and return to All | P | N Restricted role on enabled account | N End-to-end usage metering and balance reconciliation | 403, 494 |
| ENV Environments | P Promote resources with linked references | P | P Only Owner sees management | P Partial promotion under contention across separate processes | 860–865, 954, 17 December two-process verification |

## Shared release checks

- G01 N Final candidate compatibility and rollback with legacy template, workflow and digest data
- G02 N Final candidate cross-application access regression across all affected routes
- G03 N All remaining dialogs, dropdowns, long labels and error states across planned breakpoints
- G04 N Keyboard and focus order, contrast, zoom, landscape and reduced motion across critical paths
- G05 F Built assets and concurrency 1/5/10. Duplicate streams and retries fixed. The 52e80576 empty app repeat had 40/40 compiled entries below one second and 120/120 warm transitions below one second. Earlier results include a 3844 ms homepage render, a separate 7966 ms delay before navigation and a 3776 ms warm transition with 3754 ms in key activation. A 724 ms Elasticsearch pause coincided with four delayed local reads on a different trial. No single diagnosis explains all stalls. The later provider change removed all 20/20 unnecessary Overview lookups. A new first entry measured 4877 ms end to end compared with 837 ms from navigation start to Overview in the page. This misses the 3 s overall budget. See the dated record for paired timings.
- G06 N Final candidate full automation and live browser regression
- G07 B Live MSG91 normal SMS with approved test credentials and handset
- G08 B Live MSG91 OTP with approved test credentials and handset

## Open work and effort estimate, 17 December

The earlier 3/16 count cannot measure the latest work. On this fixed sample the comparable change is 59 to 63 passes out of 76, up 5.3 percentage points before rounding. Of the 68 area checkpoints, 63 passed. Thirteen areas have all four sampled passes. The eight shared checks remain open. The sample cannot estimate the percentage of all individual button, route, state and device combinations.

| Remaining scope | Count | Evidence or dependency |
| --- | ---: | --- |
| A05 and A08 | 2 | Automatic timed file removal is absent. Verify scope against the retention contract. The scheduler passed controlled clocks. Live transition evidence requires an isolated clock or a real daylight-saving change. Never change the shared system clock. |
| A15, A16 and G02 | 4 | Two enabled billing role checks, usage and balance reconciliation, and permission and app separation across the final candidate. Allow 1–2 days including review of the two items above, with an isolated fixture available. |
| G03 and G04 | 2 | Allow 1–2 days for alignment, overflow, error and long text, dialogs, keyboard, contrast, zoom, landscape and reduced motion across remaining critical paths. The panel patch passed automated checks and inbuilt keyboard retests at five widths after browser recovery. Other dialogs remain in scope. |
| G01, G05 and G06 | 3 | Allow about one day for upgrade and rollback evidence, built-page performance and final regression. 60 read samples and 60 keyed retry requests passed, with three intended sends and no duplicates. Warm UI 80/80 passed. Full entry has intermittent delays. Lab LCP, layout shift and interaction event durations measured, including one 3976 ms LCP. No field Web Vitals. |
| G07 and G08 | 2 | Live SMS and OTP require the designated handset and MSG91 credentials. No live verification date yet. |

The estimate covers focused local work after access resumes. It cannot guarantee a release date, close an unsupported requirement, or substitute for a live transition or provider test.

## 17 December browser and reliability checkpoint

- Keep the 76-check denominator. Do not promote a whole release check from a partial run. The score stays at 63 passes. 13 of 17 areas have four sampled passes each. The additional work is tracked below and in the dated running record.
- G03 and G04. Checked 612 main layouts (17 areas, 18 viewport settings, both themes), another 324 billing layouts in the disabled fixture, 72 guide link sizes, 12 search clear and focus combinations, 18 bulk picker layouts and 25 Broadcast menus. No overflow on the final measured passes. These counts overlap by surface. Full contrast, zoom, reduced motion, errors and populated billing still need coverage.
- G05. Removed redundant notification requests and orphan retries, isolated delayed application lists, and reduced the Overview syntax sample JS from 648,912 to 79,366 bytes. All 21 rendered sample fingerprints matched. At 775191f1 the plain click, traced click and traced keyboard journeys had maxima of 2642, 2483 and 1072 ms respectively. The one extra token request followed a successful session refresh. Inbuilt automated click dispatch tracked long frame gaps. No single cause proven for every outlier.
- G01 and G06. At 52e80576, 655/655 passed in 109 local UI test files (444.36 seconds serial, no skipped tests). See output/dec17-ui-52e80576.log. This precedes the homepage layout changes. The running UI matched all 32 changed source files since 1d003bbf. The retained template fingerprint across 90 documents including 85 legacy v1 IDs stayed unchanged. Upgrade, rollback and full candidate checks remain open.
- G03, G04 and G05. At 4d541168 all 340 warm navigations in the populated app finished below one second (17 areas, 20 each, median / p95 / max 181 / 286 / 619 ms). Notifications filter changes preserve keyboard focus, selection stays on visible records and a failed history read can be retried. Verification at 52e80576 includes a simulated failed application read with a successful keyboard retry and a denied unrelated app without Retry or data. See the record for scope and fixture differences.

- G03 and G04. Stabilized homepage button positions across all four headline phrases, exercised 36 demo inbox filter changes across 12 widths and checked the reduced-motion headline with a simulated preference. Quick Send exposes the saved webhook target, drops manual overrides between templates and blocks missing overrides. Checked at 320, 390, 768 and 1440 px. Tested batch sample download and preview, mouse and keyboard file selection, file removal and focus return across five layouts including 700x320. Real device and operating system accessibility testing remain open.
- G05 and G06. At 410cdcb8, 40/40 empty app compiled entries under three seconds. Another delayed pair of application and provider GETs coincided with an Elasticsearch collection pause lasting 439 ms. At 99f5388b, 39/40 within budget including all 20 plain clicks. At c4be24b1, full UI regression passed 662/663. One isolated test was missing a provider state input. After fixture correction, 7/7 preview tests passed, then 25/25 batch and related tests passed on dfc2fe5c.

## Latest local build, 92b147dc

- The full serial UI run passed 676/676 in 113 files, zero skips. The three linked-template tests spanning or adjacent to a long local interruption also passed on separate rerun. All 35 changed UI source files since 1d003bbf matched the running UI. All 90 retained template documents matched the earlier fingerprint.
- The server now issues distinct refresh credentials in the same second. Existing access survived the API-only rebuild. Three renewals in 125 ms preserved the same owner. Five controlled browser scenarios settled all 15 requests. An actual successful renewal was logged after the interruption and the browser retained the same owner after reload.
- The final compiled Juniper sample passed 40/40 entries (maximum 1096 ms) and 120/120 warm tab changes (maximum 308 ms). The fixture now has two templates and one provider. Earlier stalls and the final large-fixture repeat remain open. See the running record for timing distributions.
- Four of nine notification channels have local end-to-end delivery evidence. Email, In-App, SSE and Generic Webhook. A fifth, Discord, has a real receipt via a Windows relay. Direct worker delivery and native voting remain unverified. Normal SMS and OTP are one mocked channel. Slack, Teams and real-device push remain pending. WhatsApp is excluded. These are delivery checks across the campaign, not every send mode on this build.

## Scope and next actions

- Baseline on 17 December before the preview retest was 59 P, 2 F, 13 N and 2 B. Keep the denominator fixed and log status changes. Full serial UI regression at 9db42eb0 passed 593/593 in 89 files with zero skips (output/dec17-ui-9db42eb0.log). Automated test counts are tracked separately.
- A05 logical expiry and physical cleanup after explicit deletion passed, including a real worker retry on 17 December. Automatic physical expiry is unsupported. Its original checkpoint remains unverified.
- A14 subscriber SSE passed with two local websites, two live apps and a restricted Viewer. API restrictions also passed for two separate apps via the local proxy with scoped preflight, authenticated reads, removal and restoration. The API list is opt-in. Without app_id the generic preflight cannot select a policy, so the authenticated request checks the key’s application. See the 17 December A14 record for compatibility limits.
- Billing evidence covers scratch mock payments only. Original mounts and 64 fingerprints were restored. Enabled role and metering tests need safe isolation. Keep the original data untouched. ENV passed the two-process contention test using shared temporary Redis with simulated repositories and a live browser retry with a temporary reservation. This does not guarantee atomic storage across repositories.
- G07 and G08 wait for Dave's test setup. Both mock paths passed. Push is on hold, WhatsApp is excluded, and Slack and Teams are deferred. Discord relay delivery passed. Native voting and direct worker delivery remain unverified. No live charge was attempted. Record any later scope change separately.
- Local estimate of 3–5 focused working days assumes a stable shared machine, safe fixture access and no major new defect. No date for externally dependent checks. No CI, push, deployment or production measurement. Fictional users, messages and invoices are excluded from growth and revenue figures.
