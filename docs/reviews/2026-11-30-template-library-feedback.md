# Template Library refinement — 2026-11-30

User annotated the Browse Library page as requiring refinement while the existing-template collection/editor work was in progress. Keep this feedback and its implementation separate from the collection, source-editor and email-preview device controls.

Direction: reuse the compact collection, established shared header/buttons and navy/orange theme. Make library names/channels/categories scannable and searchable; open full previews on demand instead of rendering every large email at once. Keep channel access direct, retain preview data and import/copy capabilities, and preserve library template names, source HTML, variables and supported API behavior. Do not recolor or rewrite supplied email designs as a side effect of changing the page.

Use TDD where behavior changes, a separate commit on the current branch, responsive/light/dark checks and visible inbuilt-browser acceptance. Existing production collections must remain untouched; imports/test writes use only the separate owned local review application. Status: queued after current template compatibility and email-preview work. No production deployment or growth/registration claim is implied.
