# Lane stability report

Page generated: **2027-01-01 15:19 UTC** — data window: last 14 days (2026-12-18 to 2027-01-01).

Swept 99 testgrid lanes: 64 with data, 35 without.

## Lanes with a failure rate over 50%

> Periodic lanes that run the kubevirt e2e suite execute quarantined tests on
> every run (`KUBEVIRT_QUARANTINE=true` in their job definitions), so their
> failure rates include expected failures of known-flaky tests. Presubmit
> lanes and non-e2e periodics (unit, conformance, performance, arm64) never
> run quarantined tests. Aborted, running and cancelled builds are excluded
> from the failure-rate denominator.

| Lane | Failure rate | Failed builds | Builds | Window |
|------|--------------|---------------|--------|--------|
| [periodic-kubevirt-e2e-k8s-1.37-s390x](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-s390x) | 100.0% | 55 | 55 | 2026-12-18 to 2027-01-01 |
| [periodic-kubevirt-e2e-k8s-1.37-sig-compute-root](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-sig-compute-root) | 100.0% | 27 | 27 | 2026-12-19 to 2027-01-01 |
| [periodic-kubevirt-e2e-k8s-1.37-sig-storage-root](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-sig-storage-root) | 100.0% | 28 | 28 | 2026-12-18 to 2027-01-01 |
| [periodic-kubevirt-push-nightly-conformance](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-push-nightly-conformance) | 100.0% | 14 | 14 | 2026-12-19 to 2027-01-01 |
| [pull-kubevirt-e2e-k8s-1.37-s390x](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-s390x) | 100.0% | 207 | 207 | 2026-12-23 to 2026-12-31 |
| [periodic-kubevirt-e2e-k8s-1.38-sig-compute](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.38-sig-compute) | 98.2% | 55 | 56 | 2026-12-18 to 2027-01-01 |
| [periodic-kubevirt-e2e-k8s-1.37-sig-compute](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-sig-compute) | 96.3% | 52 | 54 | 2026-12-18 to 2027-01-01 |
| [periodic-kubevirt-e2e-kind-1.37-sev](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-kind-1.37-sev) | 87.8% | 36 | 41 | 2026-12-18 to 2027-01-01 |
| [periodic-kubevirt-e2e-k8s-1.36-sig-compute](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.36-sig-compute) | 83.6% | 46 | 55 | 2026-12-18 to 2027-01-01 |
| [pull-kubevirt-e2e-k8s-1.38-sig-compute](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.38-sig-compute) | 82.6% | 228 | 276 | 2026-12-18 to 2026-12-31 |
| [periodic-kubevirt-e2e-k8s-1.37-sig-compute-migrations](https://testgrid.k8s.io/kubevirt-periodics#periodic-kubevirt-e2e-k8s-1.37-sig-compute-migrations) | 63.0% | 34 | 54 | 2026-12-18 to 2027-01-01 |

## Lanes without data

- [build-kubevirt-builder](https://testgrid.k8s.io/kubevirt-presubmits#build-kubevirt-builder) — no completed builds in the last 14 days
- [build-kubevirt-builder-cs10](https://testgrid.k8s.io/kubevirt-presubmits#build-kubevirt-builder-cs10) — no completed builds in the last 14 days
- [pull-kubevirt-aie-kind-1.35-conformance-arm64-1.8-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-kind-1.35-conformance-arm64-1.8-aie-nv) — empty testgrid table
- [pull-kubevirt-aie-kind-1.35-sig-compute-arm64-1.10-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-kind-1.35-sig-compute-arm64-1.10-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-kind-1.35-sig-compute-arm64-1.8-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-kind-1.35-sig-compute-arm64-1.8-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-kind-1.35-sig-compute-arm64-1.9-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-kind-1.35-sig-compute-arm64-1.9-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-unit-test-1.10-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-unit-test-1.10-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-unit-test-1.8-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-unit-test-1.8-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-unit-test-1.9-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-unit-test-1.9-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-unit-test-arm64-1.10-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-unit-test-arm64-1.10-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-unit-test-arm64-1.8-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-unit-test-arm64-1.8-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-aie-unit-test-arm64-1.9-aie-nv](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-aie-unit-test-arm64-1.9-aie-nv) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-conformance) — empty testgrid table
- [pull-kubevirt-e2e-k8s-1.37-sig-compute-dra-cpu](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-dra-cpu) — empty testgrid table
- [pull-kubevirt-e2e-k8s-1.37-sig-compute-dra-gpu](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-dra-gpu) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-k8s-1.37-sig-compute-root](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-compute-root) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-k8s-1.37-sig-network-with-dnc](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-network-with-dnc) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-k8s-1.37-sig-performance-kube-burner](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-performance-kube-burner) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-k8s-1.37-sig-performance-kwok](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-k8s-1.37-sig-performance-kwok) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-kind-1.35-sig-compute-parallel-wg-mshv-amd64](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-kind-1.35-sig-compute-parallel-wg-mshv-amd64) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-kind-1.37-sig-compute-conformance-arm64](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-kind-1.37-sig-compute-conformance-arm64) — empty testgrid table
- [pull-kubevirt-e2e-kind-1.37-vgpu](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-kind-1.37-vgpu) — no completed builds in the last 14 days
- [pull-kubevirt-e2e-test-cex-dra-driver-s390x](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-e2e-test-cex-dra-driver-s390x) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-s390x](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-s390x) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-compute](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-compute) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-compute-migrations](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-compute-migrations) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-compute-serial](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-compute-serial) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-monitoring](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-monitoring) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-network](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-network) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-operator](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-operator) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-storage](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-k8s-1.36-sig-storage) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-e2e-kind-1.36-sig-compute-arm64](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-e2e-kind-1.36-sig-compute-arm64) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-unit-test](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-unit-test) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-unit-test-arm64](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-unit-test-arm64) — no completed builds in the last 14 days
- [pull-kubevirt-no-bazel-unit-test-s390x](https://testgrid.k8s.io/kubevirt-presubmits#pull-kubevirt-no-bazel-unit-test-s390x) — no completed builds in the last 14 days

