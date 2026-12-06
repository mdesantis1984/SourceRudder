# Size Exception Receipt: release-3.1.0

Branch: chore/release-3.1.0
Commit: e5e665ec0928a01716d17efc0e7cdb448533f25b
Approval Reference: Owner instruction 2026-12-06 ("termina el Git Flow completo de forma continua lo miro cuando ya esté todo listo sincronizado y con las ramas limpias y los Work trick también limpios"), recorded in the release task document (odd/tasks/release-3.1.0.md, L1); one release PR of develop into main instead of a chained split.
Scope: Release of develop into main for v3.1.0: the 17 squash-merged PRs on origin/main..develop (search_web fan-out to SearXNG, Keenable and Exa; search hardening; SearXNG capabilities and keyless news and video sources; result sets and cursor paging; YouTube transcripts; Agent-Bridge docs template with Spanish as primary language; brand, CI and release automation syncs) plus the release-preparation commits on this branch (version bump to 3.1.0, changelog cut, release notes, docs, this receipt).
Expiration: 2026-12-31
Forward Reference: GitHub release v3.1.0 (https://github.com/mdesantis1984/SourceRudder/releases/tag/v3.1.0), published from main after this PR merges; the merge completes the Git Flow cycle the owner requested.

Commit above is the last code commit; this receipt sits on top of it.

Size at that commit, `git diff --shortstat origin/main...HEAD`:
 272 files changed, 22287 insertions(+), 3218 deletions(-)
(the receipt and workflow edit add a few more). Every PR in the range already
passed the release gate individually; this PR only aggregates them for main.

Verification already done on that commit: gofmt clean, go vet clean,
`go test -count=1 ./...` ok, Python quality tests 62/0, QA script checks
39/0.

The exception does not waive build, vet, test, race, gosec, govulncheck,
Gitleaks, Actionlint, CodeQL, issue approval, or type-label gates. It applies
only to the exact branch above and expires after this PR is merged or closed.
