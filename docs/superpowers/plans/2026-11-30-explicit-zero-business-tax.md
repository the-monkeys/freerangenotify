# TAX-01: explicit zero business tax

Scope: preserve absent/null legacy defaults (18%), honor a stored numeric 0% default in both calculation paths, retain explicit line overrides, and never reprice issued records. No backend contract changes, migration, historical cleanup, branch change, push or GitHub Actions.

Diagnosis: configuration stores raw maps, so field presence is available. Typed decoding loses that distinction, and both tax engines substitute18 whenever the numeric default is0. Carry presence only in the internal typed configuration; existing API/storage maps remain unchanged.

- [x] Observe new real-calculation/config regressions fail before implementation.
- [x] Add internal field-presence handling and retain old absent/default behavior.
- [x] Verify preview, draft, subscription and issued-history invariants locally.
- [x] Rebuild only the owned local runtime, show 0% settings and invoice preview in the inbuilt browser, and verify protected data.
- [x] Independent review and final local verification. Create the separate commit as GorillaGigabytes after the staged-scope gate.

Acceptance: six selected service tests passed141.788s/no skips; full billing-domain package passed0.942s; three documentation-verifier checks passed. Inbuilt browser and rebuilt HTTP both show tax0/total1001 for USD10.01 using business settings with a blank line override. Issued-history checks pass in both billing modes. Detailed evidence and intermediate fixture failures: `docs/reviews/2026-11-30-explicit-zero-business-tax.md`.

Engineering backlog: FIN-01 subscription repair committed locally as bbaeced; TAX-01 selected next by critical financial impact. Other audit defects remain open; inventory incomplete. Production-user, activity and revenue metrics remain unknown/unverified. Local fixtures are excluded; no outreach or production change is authorized by this repair.
