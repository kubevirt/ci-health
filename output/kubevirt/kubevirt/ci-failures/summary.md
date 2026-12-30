





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-24 (1x / 50.00%)


#### pr-build (1x / 100.00%)

<details>
<summary> bazel compilation or linking failure (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)
<details>
<summary>all...</summary>

* _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>08:59:23: [control-plane-check] kube-scheduler is healthy after 4.350859ms
08:59:23: [control-plane-check] kube-controller-manager is healthy after 4.39048ms
08:59:23: I1224 03:59:23.611520    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
08:59:24: I1224 03:59:24.110408    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
08:59:24: [control-plane-check] kube-apiserver is healthy after 1.502030722s
08:59:24: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build did NOT complete successfully</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2129)

<details><summary>context</summary>
<pre>09:15:02: Use --verbose_failures to see the command lines of failed build steps.
09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2130)

<details><summary>context</summary>
<pre>09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2131)

<details><summary>context</summary>
<pre>09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2140)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
09:15:04: selecting podman as container runtime
09:15:36: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 21748cc68f7489b09b65112e33ea0d8ccd843b67bc9234a66a6f4fe4b81e50ce: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-23 (1x / 50.00%)


#### needs-investigation (1x / 100.00%)

<details>
<summary> no initiating failure identified (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)
<details>
<summary>all...</summary>

* _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)


<details>
<summary>secondary evidence</summary>


* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A2102)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:36:02: selecting podman as container runtime
10:36:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-windows2016 is being used by the following container(s): 44938b1841eb5311b1fc09ce1a72c62410195562dff9f43c894621c360df9d3a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 1
&#43; EXIT_VALUE=1</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-error-category"></a>

## per error category [⬆](#top)


### pr-build (1x / 50.00%)

<details>
<summary> bazel compilation or linking failure (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)
<details>
<summary>all...</summary>

* _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)
<details><summary>context</summary>
<pre>09:15:01: INFO: Invocation ID: a178c858-70de-4c4c-8306-3d91833fb556
09:15:02: WARNING: Build option --action_env has changed, discarding analysis cache (this can be expensive, see https://bazel.build/advanced/performance/iteration-speed).
09:15:02: INFO: Analyzed target //vendor/mvdan.cc/sh/v3/cmd/shfmt:shfmt (13 packages loaded, 1375 targets configured).
09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)
09:15:02:
09:15:02: Use --sandbox_debug to see verbose messages from the sandbox and retain the sandbox build root for debugging
09:15:02: src/main/tools/process-wrapper-legacy.cc:80: &#34;execvp(bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder, ...)&#34;: No such file or directory</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>08:59:23: [control-plane-check] kube-scheduler is healthy after 4.350859ms
08:59:23: [control-plane-check] kube-controller-manager is healthy after 4.39048ms
08:59:23: I1224 03:59:23.611520    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
08:59:24: I1224 03:59:24.110408    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
08:59:24: [control-plane-check] kube-apiserver is healthy after 1.502030722s
08:59:24: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build did NOT complete successfully</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2129)

<details><summary>context</summary>
<pre>09:15:02: Use --verbose_failures to see the command lines of failed build steps.
09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2130)

<details><summary>context</summary>
<pre>09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2131)

<details><summary>context</summary>
<pre>09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2140)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
09:15:04: selecting podman as container runtime
09:15:36: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 21748cc68f7489b09b65112e33ea0d8ccd843b67bc9234a66a6f4fe4b81e50ce: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### needs-investigation (1x / 50.00%)

<details>
<summary> no initiating failure identified (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)
<details>
<summary>all...</summary>

* _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)
<details><summary>context</summary>
<pre>10:22:03: [control-plane-check] kube-scheduler is healthy after 4.05417ms
10:22:03: [control-plane-check] kube-controller-manager is healthy after 6.502336ms
10:22:03: I1223 05:22:03.602063    1888 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:22:04: I1223 05:22:04.100772    1888 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:22:04: I1223 05:22:04.601479    1888 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
10:22:04: [control-plane-check] kube-apiserver is healthy after 1.502381309s</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A2102)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:36:02: selecting podman as container runtime
10:36:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-windows2016 is being used by the following container(s): 44938b1841eb5311b1fc09ce1a72c62410195562dff9f43c894621c360df9d3a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 1
&#43; EXIT_VALUE=1</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-branch"></a>

## per branch [⬆](#top)


### main (2x / 100.00%)


#### needs-investigation (1x / 50.00%)

<details>
<summary> no initiating failure identified (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)
<details>
<summary>all...</summary>

* _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)


<details>
<summary>secondary evidence</summary>


* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A2102)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:36:02: selecting podman as container runtime
10:36:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-windows2016 is being used by the following container(s): 44938b1841eb5311b1fc09ce1a72c62410195562dff9f43c894621c360df9d3a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 1
&#43; EXIT_VALUE=1</pre>
</details>


</details>



</details>

<hr/>
</details>

#### pr-build (1x / 50.00%)

<details>
<summary> bazel compilation or linking failure (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)
<details>
<summary>all...</summary>

* _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>08:59:23: [control-plane-check] kube-scheduler is healthy after 4.350859ms
08:59:23: [control-plane-check] kube-controller-manager is healthy after 4.39048ms
08:59:23: I1224 03:59:23.611520    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
08:59:24: I1224 03:59:24.110408    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
08:59:24: [control-plane-check] kube-apiserver is healthy after 1.502030722s
08:59:24: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build did NOT complete successfully</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2129)

<details><summary>context</summary>
<pre>09:15:02: Use --verbose_failures to see the command lines of failed build steps.
09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2130)

<details><summary>context</summary>
<pre>09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2131)

<details><summary>context</summary>
<pre>09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2140)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
09:15:04: selecting podman as container runtime
09:15:36: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 21748cc68f7489b09b65112e33ea0d8ccd843b67bc9234a66a6f4fe4b81e50ce: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-sig"></a>

## per SIG [⬆](#top)


### sig-storage (1x / 50.00%)


#### pr-build (1x / 100.00%)

<details>
<summary> bazel compilation or linking failure (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)
<details>
<summary>all...</summary>

* _2026-12-24 08:58:30 &#43;0000 UTC_: <code>09:15:02: ERROR: /root/go/src/kubevirt.io/kubevirt/vendor/github.com/pkg/diff/edit/BUILD.bazel:3:11: Running nogo on //vendor/github.com/pkg/diff/edit:go_default_library failed: (Exit 1): builder failed: error executing RunNogo command (from go_library rule target //vendor/github.com/pkg/diff/edit:go_default_library) bazel-out/linux_amd64_cgo-opt-exec/bin/external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64/builder_reset/builder nogo -sdk external/rules_go&#43;&#43;go_sdk&#43;main___download_0_linux_amd64 -goroot ... (remaining 23 arguments skipped)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2121)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>08:59:23: [control-plane-check] kube-scheduler is healthy after 4.350859ms
08:59:23: [control-plane-check] kube-controller-manager is healthy after 4.39048ms
08:59:23: I1224 03:59:23.611520    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
08:59:24: I1224 03:59:24.110311    1889 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
08:59:24: I1224 03:59:24.110408    1889 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
08:59:24: [control-plane-check] kube-apiserver is healthy after 1.502030722s
08:59:24: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build did NOT complete successfully</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2129)

<details><summary>context</summary>
<pre>09:15:02: Use --verbose_failures to see the command lines of failed build steps.
09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>09:15:02: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2130)

<details><summary>context</summary>
<pre>09:15:02: INFO: Elapsed time: 1.172s, Critical Path: 0.56s
09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2131)

<details><summary>context</summary>
<pre>09:15:02: INFO: 11 processes: 71 action cache hit, 2 remote cache hit, 7 internal, 2 processwrapper-sandbox.
09:15:02: ERROR: Build did NOT complete successfully
09:15:02: ERROR: Build failed. Not running target
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20405/pull-kubevirt-e2e-k8s-1.36-sig-storage/2136023547498205184#1:build-log.txt%3A2140)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
09:15:04: selecting podman as container runtime
09:15:36: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 21748cc68f7489b09b65112e33ea0d8ccd843b67bc9234a66a6f4fe4b81e50ce: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-compute (1x / 50.00%)


#### needs-investigation (1x / 100.00%)

<details>
<summary> no initiating failure identified (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)
<details>
<summary>all...</summary>

* _2026-12-23 10:21:09 &#43;0000 UTC_: <code>10:22:04: I1223 05:22:04.100743    1888 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A630)


<details>
<summary>secondary evidence</summary>


* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.36-windows2016/2135681673847640064#1:build-log.txt%3A2102)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:36:02: selecting podman as container runtime
10:36:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-windows2016 is being used by the following container(s): 44938b1841eb5311b1fc09ce1a72c62410195562dff9f43c894621c360df9d3a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 1
&#43; EXIT_VALUE=1</pre>
</details>


</details>



</details>

<hr/>
</details>

Last updated: 2026-12-30 00:10:39
