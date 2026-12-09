# Weekly CI review — YYYY-MM-DD

<!-- Replace placeholders, align filled tables, and remove these comments.
     Omit empty detail sections, but retain the scope, outcome, and limitations.
     Include the full document in the final response as well as saving the file.
     Do not present this unfilled template as a completed review. -->

## Summary

- **Observation window:** <source dates and timezone; default 14 daily reports>.
- **Scope:** lanes contributing **>5% of all test failures**, excluding `-root`.
  This is failure share, not percentage of lane builds failing.
- **Review:** <lanes selected>, <recurring clusters>, <high-rate tests>,
  <consolidated findings>; cluster builds analyzed: <completed>/<required>.
- **Tracking:** <issues created>, <comments posted>, <already recorded>,
  <not published or uncertain>.
- **Main takeaway:** <evidence-backed impact and most important follow-up>.

## Lanes reviewed

| Lane                      | Test failures | Share of all failures | Analysis window / coverage  |
| ------------------------- | ------------- | --------------------- | --------------------------- |
| <lane linked to TestGrid> | <count>       | <percentage>          | <actual dates; limitations> |

## Findings

### <finding ID>: <underlying problem>

- **Type:** <recurring cluster / high-rate test / shared infrastructure symptom>.
- **Assessment:** <diagnosis>; **confidence:** <confirmed / likely / unknown>.
- **Observed signature:** <short error excerpt; distinguish cause from symptoms>.
- **Affected lanes/tests:** <full names; note quarantine or small samples>.
- **Tracking:** <created issue / exact posted comment / existing evidence link>;
  <actual publication status, including declined, pending, failed, or uncertain>.
- **Next step:** <action; owner only if known>.

| Lane   | Test   | Failed / executed | Failure rate | Window / coverage |
| ------ | ------ | ----------------- | ------------ | ----------------- |
| <lane> | <test> | <failed>/<runs>   | <percentage> | <actual bounds>   |

<!-- Include the rate table for high-rate tests, not fabricated cluster rates.
     More than 20% means failed / (failed + succeeded); skips are excluded.
     Preserve per-lane rates even when multiple symptoms share one cause. -->

<details>
<summary>Primary evidence — <completed>/<required> cluster builds analyzed</summary>

- <build permalink> — <timestamp, signature, diagnosis; log-line permalink>.
- <unavailable build permalink> — <missing evidence; analysis incomplete>.

</details>

<!-- Repeat for every consolidated finding. The separate evidence.md appendix
     retains every matching build; keep only primary links in these notes.
     For standalone tests, do not imply complete cluster coverage. -->

## Limitations and follow-up

- <Missing artifacts, incomplete searches, opaque lanes, retention limits,
  source-versus-analysis window differences, uncertain publications, or "None".>
- <Prioritized next actions; no invented owner assignments.>

<!-- If no lanes qualify, use a short document retaining review date, window,
     threshold, and the explicit statement "No lanes qualified."
     If coverage is incomplete, say so instead of implying no failures. -->
