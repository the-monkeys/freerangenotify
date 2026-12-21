# TAX-01: explicitly configured zero business tax

## Scope and diagnosis

The next critical financial defect after FIN-01 is a saved 0% business default being replaced by18%. Raw config maps retain field presence; decoding to an integer lost it, and both tax engines treated every zero as unspecified.

The repair carries an internal `json:"-"` presence flag from the existing typed config accessor into both calculation paths. Numeric zero is honored, while absent/null historical defaults and direct legacy `TaxConfig{}` callers retain18%. Explicit per-line overrides keep precedence. No public request, response, stored-config shape, IDs, ownership, migration or historical cleanup changes.

## TDD and verification record

- Before production edits, the owned local HTTP check saved0% and previewed USD10.01 as subtotal1001, tax180, total1181 minor units; the expected-zero assertion failed.
- New Go regressions also failed on explicit zero and inclusive zero (taxable848 instead of1001). Missing-config/field/null and5% cases already passed.
- After the focused fix, configured-zero/default, inclusive and override tests passed along with existing preference validation and tax checks.
- The complete billing-domain package passed in0.942seconds. Three documentation-verifier tests passed.
- The first added integration run had a test-call compile error; corrected. The next run passed legacy history but exposed missing period-service wiring in the reviewed-mode test fixture. The fixture was corrected without weakening assertions or changing production code.
- Independent read-only review found no important findings in the focused production changes. It verified zero/omitted compatibility, line overrides and unchanged API/storage shape.

The corrected final service regression run passed all six selected test functions in141.788seconds with no skips: explicit line-zero draft compatibility, legacy subscription retry/trial, accepted trial pricing, configured-zero/default behavior, zero-tax invoice/subscription history in both billing modes, and inclusive/override behavior. The suite includes real-store paths and two config/calculation unit functions. The earlier failed fixture runs remain recorded rather than called green.

## Rebuilt runtime and browser acceptance

The local backend image built successfully (`sha256:5bd90bc45ae6b02657a551367cee81cd94a21858d92f8ff34f2a1eb0d8bc34df`). Only the owned test stack's API/worker/database containers were temporarily stopped to free memory after tests; the same database volume was retained, then database/API/worker were restored healthy. Other projects were untouched.

The rebuilt HTTP preview returned subtotal1001, tax0, total1001 (USD10.01), and the saved draft retained those amounts. The original issued response hash initially differed from GET because the existing legacy notification helper writes `notification_id` after preparing the issue response. Removing only that documented follow-up field reproduced the original hash exactly; all money, dates, ownership, links, receipt and issued-snapshot fields were unchanged. The settled complete stored fingerprint is also retained. This fixture correction changed no production logic and did not ignore financial differences.

The visible inbuilt browser showed saved default0%, then previewed USD10.01 with the per-line override blank: subtotalUSD10.01, taxUSD0.00, totalUSD10.01. Mobile390px and tablet768px showed the same result without root horizontal overflow. Temporary viewport sizing was reset, and the desktop preview was left open. Screenshots are ignored local artifacts under `output/zero-tax/`; no additional draft was saved from the demonstration form.

Read-only preservation checks confirmed the three protected application source hashes, both existing invoices, both payments, INR90 refunded, INR100 credit and three protected templates. Existing duplicates remain intact. The focused repair is verified locally and will be committed separately on the existing branch.

Local review app: `7f60694f-f476-51df-b618-25dd05d2f9f2` (Zero Tax Review), synthetic customer only. A baseline invoice was issued at18% before changing this test app's setting; acceptance must verify its complete representation stays frozen. Earlier applications, subscriptions, payment/refund records and templates are outside the write scope.

Same branch `codex/business-billing-end-to-end`; no GitHub Actions, push, PR or production deployment. Other audit issues remain open and the exhaustive inventory is incomplete. Production registration/activity/revenue counts remain unknown/unverified; local fixtures are excluded. No growth or outreach outcome is claimed.
