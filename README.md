# semdev-test-sub

Fixture submodule for SemSource git-submodule ingestion tests
([semsource#185](https://github.com/C360Studio/semsource/issues/185)).

This repo is linked into [`C360Studio/semdev-test`](https://github.com/C360Studio/semdev-test)
twice — once at the repo root and once at a nested path — pinned at **different
commits**, to exercise shared-submodule dedup and gitlink-SHA version scoping.

Contents are deliberately small and stable:

- `greeter.go` — package `greeter`: `Greeter` struct + method, `Greet`, and
  `Shout` (which calls `Greet`, giving one intra-package call edge)
- `farewell.go` — `Farewell`; exists only from v2 onward, so tests can tell the
  two pinned SHAs apart by symbol presence
- `go.mod`, `greeter_test.go`, this README

Do not rewrite history here: SemSource tests pin gitlink SHAs from this repo.
Additive commits are fine.
