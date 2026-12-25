





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-24 (1x / 25.00%)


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

### 2026-12-23 (1x / 25.00%)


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

### 2026-12-22 (2x / 50.00%)


#### external (1x / 50.00%)

<details>
<summary> download failure from external URL (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)
<details>
<summary>all...</summary>

* _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A806)

<details><summary>context</summary>
<pre>14:10:28: [control-plane-check] kube-scheduler is healthy after 2.131400874s
14:10:28: I1222 09:10:28.736590    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.237224    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:10:29: I1222 09:10:29.737769    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:10:30: [control-plane-check] kube-apiserver is healthy after 4.003617359s
14:10:30: I1222 09:10:30.241650    1637 kubeconfig.go:657] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4210)

<details><summary>context</summary>
<pre>14:17:41:  * Hash &#39;7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc&#39; for https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc
14:17:41: If the definition of &#39;repository @virt_template_controller_single&#39; was updated, verify that the hashes were also updated.
14:17:41: WARNING: Download from https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100 failed: class com.google.devtools.build.lib.bazel.repository.downloader.ContentLengthMismatchException Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:
14:17:41:    Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4219)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 183, column 68, in lambda</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4226)

<details><summary>context</summary>
<pre>14:17:41: 		download_blob = lambda identifier, output, block: _download(rctx, authn, identifier, output, &#34;blobs&#34;, block = block),
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4227)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4228)

<details><summary>context</summary>
<pre>14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4231)

<details><summary>context</summary>
<pre>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:189: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4233)

<details><summary>context</summary>
<pre>14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:177: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4241)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:44: selecting podman as container runtime
14:18:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9 is being used by the following container(s): c2b5056201eb702ef1fbf9815a780a3254bef6de23e628a5b2766caab4d1e018: volume is being used
make: *** [Makefile:177: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### internal (1x / 50.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)
<details>
<summary>all...</summary>

* _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>11:47:50: [control-plane-check] kube-scheduler is healthy after 3.274306ms
11:47:50: [control-plane-check] kube-controller-manager is healthy after 4.632817ms
11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A617)

<details><summary>context</summary>
<pre>11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:52: I1222 11:47:52.228182    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
11:47:52: [control-plane-check] kube-apiserver is healthy after 2.005208913s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1363)

<details><summary>context</summary>
<pre>11:58:13: 
11:58:13: &#43; wait 98
11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-error-category"></a>

## per error category [⬆](#top)


### internal (1x / 25.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 25.00%) </summary>

<hr/>

**1x**: _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)
<details>
<summary>all...</summary>

* _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)
<details><summary>context</summary>
<pre>11:58:13: &#43; [[ -n &#39;&#39; ]]
11:58:13: 
11:58:13: &#43; wait 98
11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>11:47:50: [control-plane-check] kube-scheduler is healthy after 3.274306ms
11:47:50: [control-plane-check] kube-controller-manager is healthy after 4.632817ms
11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A617)

<details><summary>context</summary>
<pre>11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:52: I1222 11:47:52.228182    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
11:47:52: [control-plane-check] kube-apiserver is healthy after 2.005208913s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1363)

<details><summary>context</summary>
<pre>11:58:13: 
11:58:13: &#43; wait 98
11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

### pr-build (1x / 25.00%)

<details>
<summary> bazel compilation or linking failure (1x / 25.00%) </summary>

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

### external (1x / 25.00%)

<details>
<summary> download failure from external URL (1x / 25.00%) </summary>

<hr/>

**1x**: _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)
<details>
<summary>all...</summary>

* _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)
<details><summary>context</summary>
<pre>14:17:41: 		download_blob = lambda identifier, output, block: _download(rctx, authn, identifier, output, &#34;blobs&#34;, block = block),
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A806)

<details><summary>context</summary>
<pre>14:10:28: [control-plane-check] kube-scheduler is healthy after 2.131400874s
14:10:28: I1222 09:10:28.736590    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.237224    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:10:29: I1222 09:10:29.737769    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:10:30: [control-plane-check] kube-apiserver is healthy after 4.003617359s
14:10:30: I1222 09:10:30.241650    1637 kubeconfig.go:657] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4210)

<details><summary>context</summary>
<pre>14:17:41:  * Hash &#39;7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc&#39; for https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc
14:17:41: If the definition of &#39;repository @virt_template_controller_single&#39; was updated, verify that the hashes were also updated.
14:17:41: WARNING: Download from https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100 failed: class com.google.devtools.build.lib.bazel.repository.downloader.ContentLengthMismatchException Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:
14:17:41:    Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4219)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 183, column 68, in lambda</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4226)

<details><summary>context</summary>
<pre>14:17:41: 		download_blob = lambda identifier, output, block: _download(rctx, authn, identifier, output, &#34;blobs&#34;, block = block),
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4227)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4228)

<details><summary>context</summary>
<pre>14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4231)

<details><summary>context</summary>
<pre>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:189: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4233)

<details><summary>context</summary>
<pre>14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:177: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4241)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:44: selecting podman as container runtime
14:18:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9 is being used by the following container(s): c2b5056201eb702ef1fbf9815a780a3254bef6de23e628a5b2766caab4d1e018: volume is being used
make: *** [Makefile:177: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### needs-investigation (1x / 25.00%)

<details>
<summary> no initiating failure identified (1x / 25.00%) </summary>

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


### main (3x / 75.00%)


#### needs-investigation (1x / 33.33%)

<details>
<summary> no initiating failure identified (1x / 33.33%) </summary>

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

#### internal (1x / 33.33%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)
<details>
<summary>all...</summary>

* _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>11:47:50: [control-plane-check] kube-scheduler is healthy after 3.274306ms
11:47:50: [control-plane-check] kube-controller-manager is healthy after 4.632817ms
11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A617)

<details><summary>context</summary>
<pre>11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:52: I1222 11:47:52.228182    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
11:47:52: [control-plane-check] kube-apiserver is healthy after 2.005208913s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1363)

<details><summary>context</summary>
<pre>11:58:13: 
11:58:13: &#43; wait 98
11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

#### pr-build (1x / 33.33%)

<details>
<summary> bazel compilation or linking failure (1x / 33.33%) </summary>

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

### release-1.9 (1x / 25.00%)


#### external (1x / 100.00%)

<details>
<summary> download failure from external URL (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)
<details>
<summary>all...</summary>

* _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A806)

<details><summary>context</summary>
<pre>14:10:28: [control-plane-check] kube-scheduler is healthy after 2.131400874s
14:10:28: I1222 09:10:28.736590    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.237224    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:10:29: I1222 09:10:29.737769    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:10:30: [control-plane-check] kube-apiserver is healthy after 4.003617359s
14:10:30: I1222 09:10:30.241650    1637 kubeconfig.go:657] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4210)

<details><summary>context</summary>
<pre>14:17:41:  * Hash &#39;7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc&#39; for https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc
14:17:41: If the definition of &#39;repository @virt_template_controller_single&#39; was updated, verify that the hashes were also updated.
14:17:41: WARNING: Download from https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100 failed: class com.google.devtools.build.lib.bazel.repository.downloader.ContentLengthMismatchException Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:
14:17:41:    Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4219)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 183, column 68, in lambda</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4226)

<details><summary>context</summary>
<pre>14:17:41: 		download_blob = lambda identifier, output, block: _download(rctx, authn, identifier, output, &#34;blobs&#34;, block = block),
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4227)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4228)

<details><summary>context</summary>
<pre>14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4231)

<details><summary>context</summary>
<pre>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:189: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4233)

<details><summary>context</summary>
<pre>14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:177: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4241)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:44: selecting podman as container runtime
14:18:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9 is being used by the following container(s): c2b5056201eb702ef1fbf9815a780a3254bef6de23e628a5b2766caab4d1e018: volume is being used
make: *** [Makefile:177: cluster-down] Error 1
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


### sig-storage (1x / 25.00%)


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

### sig-compute (2x / 50.00%)


#### external (1x / 50.00%)

<details>
<summary> download failure from external URL (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)
<details>
<summary>all...</summary>

* _2026-12-22 13:57:44 &#43;0000 UTC_: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4218)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A806)

<details><summary>context</summary>
<pre>14:10:28: [control-plane-check] kube-scheduler is healthy after 2.131400874s
14:10:28: I1222 09:10:28.736590    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.237224    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;
14:10:29: I1222 09:10:29.737723    1637 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:10:29: I1222 09:10:29.737769    1637 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:10:30: [control-plane-check] kube-apiserver is healthy after 4.003617359s
14:10:30: I1222 09:10:30.241650    1637 kubeconfig.go:657] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4210)

<details><summary>context</summary>
<pre>14:17:41:  * Hash &#39;7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc&#39; for https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:7f53453a06ce9b3dccd47b64b7573be15e40c8f1307713500732d75e2f52a3dc
14:17:41: If the definition of &#39;repository @virt_template_controller_single&#39; was updated, verify that the hashes were also updated.
14:17:41: WARNING: Download from https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100 failed: class com.google.devtools.build.lib.bazel.repository.downloader.ContentLengthMismatchException Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: An error occurred during the fetch of repository &#39;virt_template_controller_single&#39;:
14:17:41:    Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4219)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /root/go/src/kubevirt.io/kubevirt/WORKSPACE:435:21: fetching oci_pull rule //external:virt_template_controller_single: Traceback (most recent call last):
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 302, column 60, in _oci_pull_impl
14:17:41: 		results[layer[&#34;digest&#34;]] = downloader.download_blob(
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 183, column 68, in lambda</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4226)

<details><summary>context</summary>
<pre>14:17:41: 		download_blob = lambda identifier, output, block: _download(rctx, authn, identifier, output, &#34;blobs&#34;, block = block),
14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4227)

<details><summary>context</summary>
<pre>14:17:41: 	File &#34;/tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/rules_oci/oci/private/pull.bzl&#34;, line 148, column 25, in _download
14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4228)

<details><summary>context</summary>
<pre>14:17:41: 		return rctx.download(**kwargs)
14:17:41: Error in download: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller/BUILD.bazel:7:6: @virt_template_controller//:virt_template_controller depends on @virt_template_controller_single//:virt_template_controller_single in repository @virt_template_controller_single which failed to fetch. no such package &#39;@virt_template_controller_single//&#39;: java.io.IOException: Error downloading [https://quay.io/v2/kubevirt/virt-template-controller/blobs/sha256:694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100] to /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/external/virt_template_controller_single/blobs/sha256/694d0e8a6825728618949278e9530c2081d8e3c0e063683f18795f5b576c9100: Bytes read 35651584 but wanted 42892524
14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target</pre>
</details>



* <strong>secondary</strong>: <code>14:17:41: ERROR: Build failed. Not running target</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4231)

<details><summary>context</summary>
<pre>14:17:41: ERROR: Analysis of target &#39;//:push-virt-template-controller&#39; failed; build aborted:
14:17:41: INFO: Elapsed time: 1.334s
14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:189: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4233)

<details><summary>context</summary>
<pre>14:17:41: INFO: 0 processes.
14:17:41: ERROR: Build failed. Not running target
14:17:44: &#43; rm -f /tmp/kubevirt.deploy.aRRF
make: *** [Makefile:189: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:177: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20484/pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9/2135373271820931072#1:build-log.txt%3A4241)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:44: selecting podman as container runtime
14:18:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-compute-serial-1.9 is being used by the following container(s): c2b5056201eb702ef1fbf9815a780a3254bef6de23e628a5b2766caab4d1e018: volume is being used
make: *** [Makefile:177: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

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

### sig-monitoring (1x / 25.00%)


#### internal (1x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)
<details>
<summary>all...</summary>

* _2026-12-22 11:47:16 &#43;0000 UTC_: <code>11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1362)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>11:47:50: [control-plane-check] kube-scheduler is healthy after 3.274306ms
11:47:50: [control-plane-check] kube-controller-manager is healthy after 4.632817ms
11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A617)

<details><summary>context</summary>
<pre>11:47:50: I1222 11:47:50.725274    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
11:47:51: I1222 11:47:51.224553    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.224605    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:51: I1222 11:47:51.731393    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
11:47:51: I1222 11:47:51.731462    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
11:47:52: I1222 11:47:52.228182    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
11:47:52: [control-plane-check] kube-apiserver is healthy after 2.005208913s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20407/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2135341267339448320#1:build-log.txt%3A1363)

<details><summary>context</summary>
<pre>11:58:13: 
11:58:13: &#43; wait 98
11:58:24: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

Last updated: 2026-12-25 03:08:45
