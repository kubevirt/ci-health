# Weekly triage CLI

`ci-failures weekly-triage` implements the deterministic collection behind the
[weekly review skill](../.claude/skills/weekly-ci-triage/SKILL.md). It makes
read-only CI requests, writes local evidence, and **cannot publish to GitHub**.
The agent still diagnoses causes, matches tracking issues, prepares bodies, and
obtains explicit approval before any publication.

## Collect

Use the installed CLI from the selected writable `ci-health` checkout, following
[installation and session setup](skills-overview.md#cli-installation-and-setup).
For a complete live artifact collection:

```bash
ci-failures --session-id weekly-review-1 weekly-triage --days 14 --with-k8s --dry-run
```

The last inclusive source day defaults to yesterday in UTC. Pin it for a
repeatable window, and optionally verify the original `project-infra`
`flake-stats` Markdown report:

```bash
ci-failures --session-id weekly-review-1 weekly-triage --end-date 2026-12-08 --source-report /tmp/flake-stats.md --with-k8s --dry-run
```

Without `--with-k8s`, the command collects final Prow status, failed-build logs,
and JUnit, but does not run Kubernetes artifact discovery. With it, the existing
Kubernetes analyzer runs for completed failed builds; matching completed
Kubernetes analyses in the same output directory are reused on resumption.
The optional analyzer retains its existing network-discovery behavior and
checks cancellation between builds, not during each artifact request.

`--dry-run` defaults to true. False is rejected rather than enabling publication.
No GitHub token or `gh` executable is needed by this collector.

## Outputs

The output defaults to the session's `weekly-triage/` directory. Override it
with `--output-dir`.

- `report.json`: source totals, selected lanes, per-test rates, recurring-test
  candidates, every deduplicated build, JUnit failures, per-lane TestGrid
  snapshot provenance, and explicit data gaps.
- `review.md`: compact `overall`/lane outline with the source counts, percentages,
  order, and TestGrid links. Rate-selected lanes are appended with their share
  and lane failure rate. The skill adds reviewed tracker pointers.
- `builds/<id>/analysis.yaml`: the existing Go build-log analyzer's output.
- `builds/<id>/k8s-analysis.yaml`: optional Kubernetes analysis.
- `inputs/`: raw source, TestGrid, metadata, logs, index resolutions, and JUnit
  cache; `--cache-dir` can select another cache directory.

Source report failures stop collection before making health claims. Lane/build
gaps are retained in the output; the command exits nonzero after writing those
partial results. Inspect and report the gaps rather than treating empty data
as a healthy lane.

## Cohorts and thresholds

- Select lanes with **strictly more than 5% of all source test failures** after
  excluding lanes ending in `-root`, **or** a non-quarantine lane failure rate
  of **at least 50%** across **at least five failed test executions**. The
  rate denominator comes from TestGrid per-test results, because flakefinder
  only lists tests that failed somewhere and cannot provide lane execution
  counts. Share is not lane build-failure rate; the rate axis keeps lanes that
  fail nearly every run even when their failure share is below the cut.
  Share-selected lanes keep the source outline, rate-only lanes are appended
  with their share and lane rate, and rate-only lanes are not required to
  appear in the flake-stats Markdown.
- Compute test rates from full retained TestGrid results with build starts
  inside the UTC source-day bounds. TestGrid wire statuses map `FAIL` and
  `FLAKY` to failed and `PASS` and `PASS_WITH_SKIPS` to succeeded; skipped and
  not-run entries do not enter the denominator. Select **strictly >20%**.
  Rates retain the original TestGrid row names; quarantine/rename transitions
  require review of the cached histories before combining underlying-test rates.
- Failed or flaky `.Overall` columns register the whole job's build for the
  audit; the final result still comes from Prow. They never enter test rates,
  lane opacity, or recurring-test candidates, and source test counts stay
  unchanged.
- Enumerate source builds independently of TestGrid. Daily report inclusion and
  build-start dates are different cohorts; opaque lanes still have source
  failures even when their tables expose only `.Overall` and `.Pod`.
- Recurring candidates require **more than five distinct completed FAILURE
  builds**. A repeated test name is not proof of a shared error signature.
- `recurring_signature_candidates` groups normalized JUnit failure texts and
  primary build-log errors across builds, independent of test names, under the
  same more-than-five-completed-failures rule. Signatures mask numbers, hex
  identifiers, and timestamps; they are clustering hints for the agent, not
  root-cause verdicts.
- Aborted jobs do not qualify as failed builds, even when they retain a failed
  JUnit testcase. Such source-reported JUnit evidence remains visible.
- Build identifiers remain exact strings. Source metadata or validated Prow
  directory indexes resolve presubmit URLs; PR numbers are never guessed.
- Kubernetes discovery is skipped for aborted, successful, or unscheduled jobs.

## Resume and offline replay

Reusing the same pinned dates and cache avoids redownloading immutable inputs.
TestGrid tables change over time, so their snapshots are cached per requested
UTC window (and dashboard/tab): replaying the same window reuses the stored
snapshot, while a new window fetches a fresh table and a lane whose retained
history cannot cover the window start is reported as an explicit coverage gap.
Legacy lane-only cache entries are never silently reused. Parallel build
collection defaults to four workers; `--concurrency` accepts
1–16. The existing `output/tmp/build-logs/<id>.yaml` cache is reused only when
its canonical Prow URL matches the resolved build and its result is terminal.

```bash
ci-failures --session-id weekly-replay-1 weekly-triage --end-date 2026-12-08 --cache-dir /path/to/saved/inputs --offline
```

Offline mode never performs HTTP requests. Missing inputs are reported, not
silently fetched. It cannot be combined with `--with-k8s`, whose existing
analyzer performs live discovery. Existing older build-log caches can also
supply metadata/logs during replay.

The collector intentionally does not embed issue searches, run-specific root
causes, hardcoded findings, or publication decisions. Use the skill and the
meeting template to add short per-lane notes and tracker pointers. Detailed
evidence is placed in the approved issue bodies/comments; meeting notes link
there, preferably to the exact evidence comment. No standalone `evidence.md`
is generated. `report.json`, analysis YAML, and raw caches remain internal
working data, not additional documents to attach to meeting notes.

## Basic checks

```bash
go test ./pkg/ci-failures ./cmd/ci-failures
```

The focused weekly-triage tests cover strict thresholds, skipped denominators,
deduplication/exact IDs, opaque source enumeration, aborted JUnit, cache-only
replay, read-only HTTP, missing coverage, window-scoped TestGrid snapshots and
provenance, literal wire status mapping, `.Overall` job-level audits, lane-rate
selection with quarantine exclusion, cross-test signature clustering, panic
recovery gaps, and safe Markdown evidence.
