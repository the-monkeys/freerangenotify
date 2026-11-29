# Application overview feedback — 2026-11-30

## Retired Organization section

The user requested removal of the Organization section from application overview. The initial application effect fetched the application, initialized its fields, then awaited `/tenants` before clearing the full-page loading state. The selector was the only consumer of that request on this page. Removing the field also removes the unnecessary blocking request and its local state. Existing organization APIs, backend data and authorization remain supported. Overview updates omit `tenant_id`; the backend handler changes an assignment only when that pointer is explicitly supplied.

Before editing, the visible inbuilt-browser regression check found one Organization combobox and failed the expected-zero assertion. After rebuilding/refreshed owned UI only, the combobox was absent and existing Description/Save controls remained available at measured CSS390, 768 and desktop widths. Compact checks found no root horizontal overflow. Existing code-sample horizontal tabs remain a separate previously reported issue. No existing app was renamed or saved during acceptance.

In the same browser, the Bengaluru application opened in 13,858ms before removal and 852ms after removal; returning to the list subsequently took 1,654ms. These are observed warm UI/navigation timings, including browser-control overhead, not a cold-load benchmark or production performance guarantee. Heavy eager panel/code-highlighter imports remain a separate cold-load investigation.

Production UI build passed (30.57s, existing bundle-size warnings). Four regression cases were discovered successfully in the existing mocked test configuration: stalled organization dependency at phone/tablet/desktop sizes and saving an application without resubmitting/changing an existing assignment. Full automated execution is pending CI; no local Chrome/headless session was launched. Existing backend contracts, unrelated local files, theme previews and earlier feedback are outside this commit.

## Other feedback retained

- Application opening: repeat cold-load investigation after the removed dependency; do not equate warm timing with all-load performance.
- Current section: make the existing selected destination unambiguous on desktop/mobile, retaining direct navigation and labels. Separate fix/commit.
- Light theme boundaries: strengthen shared card/input/separator visibility without introducing glare. Separate fix/commit.
- Navy/orange theme: user-approved direction with bell retained; local changes remain separate, pending completion of representative checks.
- All earlier master-plan/audit issues remain open until individually verified; this inventory is not complete.

Production registration/active/paying-user and revenue metrics remain unknown/unverified. Local fixtures are excluded; no outreach, production deployment or PR occurred.
