# Local fixture cleanup deadline

The owned local financial regression run reached the existing 15-second cleanup deadline in otherwise passing assertions while the laptop was under load. This is test infrastructure, not a production billing change.

`FRN_BIZ_TEST_CLEANUP_TIMEOUT=60s` allows an explicit longer local deadline. The default remains 15 seconds. Invalid values, durations below 15 seconds and durations above two minutes fail before deletion. Application scoping, explicit index checks, refresh checks, conflict retries and deletion-result assertions remain unchanged.

TDD: the standalone deadline test first failed to compile because the validator did not exist, then its eight boundary cases passed. `go test -vet=off -p 1 ./internal/testutil -count=1` passed, including the existing ownership and worker-conflict cleanup checks. No GitHub Actions were run.

The private local fixture runner opts into 60 seconds. Production data and customer records were not changed. Production-user, activity and revenue metrics remain unverified; local fixtures are excluded from growth counts.
