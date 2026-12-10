





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-10 (1x / 20.00%)


#### external (1x / 100.00%)

<details>
<summary> container image pull failure (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)
<details>
<summary>all...</summary>

* _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A609)

<details><summary>context</summary>
<pre>09:32:23: I1210 09:32:23.705240    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:23: [control-plane-check] kube-scheduler is healthy after 4.746393ms
09:32:24: I1210 09:32:24.203650    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
09:32:24: I1210 09:32:24.702793    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
09:32:25: [control-plane-check] kube-apiserver is healthy after 1.503000173s
09:32:25: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A937)

<details><summary>context</summary>
<pre>09:33:21: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)
09:33:30: &#43; rm -f /tmp/kubevirt.deploy.DWXT
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-05 (1x / 20.00%)


#### needs-investigation (1x / 100.00%)

<details>
<summary> no matching pattern (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)
<details>
<summary>all...</summary>

* _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A667)

<details><summary>context</summary>
<pre>03:41:58: [control-plane-check] kube-scheduler is healthy after 8.962942ms
03:41:58: [control-plane-check] kube-controller-manager is healthy after 10.281151ms
03:41:59: I1205 03:41:59.423344    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
03:41:59: I1205 03:41:59.904478    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
03:42:00: [control-plane-check] kube-apiserver is healthy after 1.502885479s
03:42:00: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1564)

<details><summary>context</summary>
<pre>03:49:53: INFO: Running command line: bazel-bin/push-alpine-ext-kernel-boot-demo.exe &lt;args omitted&gt;
03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF
03:50:05: &#43; rm -f /tmp/kubevirt.deploy.jUBb
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1573)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
03:50:06: selecting podman as container runtime
03:50:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations is being used by the following container(s): 3b310f0b5b8b0025a05348227c3e6adf8b0bb5ac91e186002f82819b24ba8378: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-04 (1x / 20.00%)


#### needs-investigation (1x / 100.00%)

<details>
<summary> no matching pattern (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)
<details>
<summary>all...</summary>

* _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>12:23:38: [control-plane-check] kube-controller-manager is healthy after 8.623893ms
12:23:38: [control-plane-check] kube-scheduler is healthy after 10.982909ms
12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A626)

<details><summary>context</summary>
<pre>12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A628)

<details><summary>context</summary>
<pre>12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: [control-plane-check] kube-apiserver is healthy after 2.502829013s
12:23:40: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1311)

<details><summary>context</summary>
<pre>12:29:27: INFO: Running command line: bazel-bin/push-example-hook-sidecar.exe &lt;args omitted&gt;
12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer
12:29:32: &#43; rm -f /tmp/kubevirt.deploy.H46g
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1320)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:29:32: selecting podman as container runtime
12:29:55: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-serial is being used by the following container(s): e4d8f687cac691a2d9495cec98c2450dff657cf72195bd1bc5f44313a3dd8ecc: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-03 (2x / 40.00%)


#### needs-investigation (1x / 50.00%)

<details>
<summary> no matching pattern (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)
<details>
<summary>all...</summary>

* _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A616)

<details><summary>context</summary>
<pre>19:37:01: [control-plane-check] kube-scheduler is healthy after 3.683167ms
19:37:01: [control-plane-check] kube-controller-manager is healthy after 4.153634ms
19:37:01: I1203 19:37:01.268489    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
19:37:02: I1203 19:37:01.768231    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
19:37:02: I1203 19:37:02.269425    1939 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
19:37:02: [control-plane-check] kube-apiserver is healthy after 1.502986058s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1211)

<details><summary>context</summary>
<pre>19:41:38: INFO: Running command line: bazel-bin/push-virt-launcher.exe &lt;args omitted&gt;
19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer
19:41:45: &#43; rm -f /tmp/kubevirt.deploy.oKi9
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1220)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
19:41:45: selecting podman as container runtime
19:42:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): f33d5d95991ffbb6c11d5a8c1594705130a40e718346b98eb96066101bf9fce6: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (1x / 50.00%)

<details>
<summary> container image pull failure (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)
<details>
<summary>all...</summary>

* _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A607)

<details><summary>context</summary>
<pre>18:39:12: [control-plane-check] kube-controller-manager is healthy after 7.578362ms
18:39:12: [control-plane-check] kube-scheduler is healthy after 7.923202ms
18:39:13: I1203 18:39:12.797458    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
18:39:13: I1203 18:39:13.297971    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
18:39:13: [control-plane-check] kube-apiserver is healthy after 1.503038774s
18:39:13: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A954)

<details><summary>context</summary>
<pre>18:40:34: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)
18:40:46: &#43; rm -f /tmp/kubevirt.deploy.UI1a
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-error-category"></a>

## per error category [⬆](#top)


### needs-investigation (3x / 60.00%)

<details>
<summary> no matching pattern (3x / 60.00%) </summary>

<hr/>

**1x**: _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)
<details>
<summary>all...</summary>

* _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)
<details><summary>context</summary>
<pre>03:49:53: INFO: 17 processes: 4 remote cache hit, 13 internal.
03:49:53: INFO: Build completed successfully, 17 total actions
03:49:53: INFO: Running command line: bazel-bin/push-alpine-ext-kernel-boot-demo.exe &lt;args omitted&gt;
03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF
03:50:05: &#43; rm -f /tmp/kubevirt.deploy.jUBb
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A667)

<details><summary>context</summary>
<pre>03:41:58: [control-plane-check] kube-scheduler is healthy after 8.962942ms
03:41:58: [control-plane-check] kube-controller-manager is healthy after 10.281151ms
03:41:59: I1205 03:41:59.423344    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
03:41:59: I1205 03:41:59.904478    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
03:42:00: [control-plane-check] kube-apiserver is healthy after 1.502885479s
03:42:00: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1564)

<details><summary>context</summary>
<pre>03:49:53: INFO: Running command line: bazel-bin/push-alpine-ext-kernel-boot-demo.exe &lt;args omitted&gt;
03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF
03:50:05: &#43; rm -f /tmp/kubevirt.deploy.jUBb
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1573)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
03:50:06: selecting podman as container runtime
03:50:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations is being used by the following container(s): 3b310f0b5b8b0025a05348227c3e6adf8b0bb5ac91e186002f82819b24ba8378: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)
<details>
<summary>all...</summary>

* _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)
<details><summary>context</summary>
<pre>12:29:27: INFO: 34 processes: 654 action cache hit, 24 remote cache hit, 10 internal.
12:29:27: INFO: Build completed successfully, 34 total actions
12:29:27: INFO: Running command line: bazel-bin/push-example-hook-sidecar.exe &lt;args omitted&gt;
12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer
12:29:32: &#43; rm -f /tmp/kubevirt.deploy.H46g
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>12:23:38: [control-plane-check] kube-controller-manager is healthy after 8.623893ms
12:23:38: [control-plane-check] kube-scheduler is healthy after 10.982909ms
12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A626)

<details><summary>context</summary>
<pre>12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A628)

<details><summary>context</summary>
<pre>12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: [control-plane-check] kube-apiserver is healthy after 2.502829013s
12:23:40: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1311)

<details><summary>context</summary>
<pre>12:29:27: INFO: Running command line: bazel-bin/push-example-hook-sidecar.exe &lt;args omitted&gt;
12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer
12:29:32: &#43; rm -f /tmp/kubevirt.deploy.H46g
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1320)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:29:32: selecting podman as container runtime
12:29:55: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-serial is being used by the following container(s): e4d8f687cac691a2d9495cec98c2450dff657cf72195bd1bc5f44313a3dd8ecc: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)
<details>
<summary>all...</summary>

* _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)
<details><summary>context</summary>
<pre>19:41:38: INFO: 411 processes: 55 action cache hit, 274 remote cache hit, 136 internal, 1 processwrapper-sandbox.
19:41:38: INFO: Build completed successfully, 411 total actions
19:41:38: INFO: Running command line: bazel-bin/push-virt-launcher.exe &lt;args omitted&gt;
19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer
19:41:45: &#43; rm -f /tmp/kubevirt.deploy.oKi9
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A616)

<details><summary>context</summary>
<pre>19:37:01: [control-plane-check] kube-scheduler is healthy after 3.683167ms
19:37:01: [control-plane-check] kube-controller-manager is healthy after 4.153634ms
19:37:01: I1203 19:37:01.268489    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
19:37:02: I1203 19:37:01.768231    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
19:37:02: I1203 19:37:02.269425    1939 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
19:37:02: [control-plane-check] kube-apiserver is healthy after 1.502986058s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1211)

<details><summary>context</summary>
<pre>19:41:38: INFO: Running command line: bazel-bin/push-virt-launcher.exe &lt;args omitted&gt;
19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer
19:41:45: &#43; rm -f /tmp/kubevirt.deploy.oKi9
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1220)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
19:41:45: selecting podman as container runtime
19:42:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): f33d5d95991ffbb6c11d5a8c1594705130a40e718346b98eb96066101bf9fce6: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### external (2x / 40.00%)

<details>
<summary> container image pull failure (2x / 40.00%) </summary>

<hr/>

**1x**: _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)
<details>
<summary>all...</summary>

* _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)
<details><summary>context</summary>
<pre>09:33:21: Copying blob sha256:013a87d40f12dde3f11fbbf7080072cd6f000ee8d8eef76af234d750b6f5d29f
09:33:21: Copying blob sha256:2e71045c36d028769c03a044d0f22947b5dab98579029b682c6b2c66996dc043
09:33:21: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)
09:33:30: &#43; rm -f /tmp/kubevirt.deploy.DWXT
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A609)

<details><summary>context</summary>
<pre>09:32:23: I1210 09:32:23.705240    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:23: [control-plane-check] kube-scheduler is healthy after 4.746393ms
09:32:24: I1210 09:32:24.203650    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
09:32:24: I1210 09:32:24.702793    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
09:32:25: [control-plane-check] kube-apiserver is healthy after 1.503000173s
09:32:25: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A937)

<details><summary>context</summary>
<pre>09:33:21: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)
09:33:30: &#43; rm -f /tmp/kubevirt.deploy.DWXT
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)
<details>
<summary>all...</summary>

* _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)
<details><summary>context</summary>
<pre>18:40:33: Copying blob sha256:013a87d40f12dde3f11fbbf7080072cd6f000ee8d8eef76af234d750b6f5d29f
18:40:34: Copying blob sha256:2e71045c36d028769c03a044d0f22947b5dab98579029b682c6b2c66996dc043
18:40:34: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)
18:40:46: &#43; rm -f /tmp/kubevirt.deploy.UI1a
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A607)

<details><summary>context</summary>
<pre>18:39:12: [control-plane-check] kube-controller-manager is healthy after 7.578362ms
18:39:12: [control-plane-check] kube-scheduler is healthy after 7.923202ms
18:39:13: I1203 18:39:12.797458    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
18:39:13: I1203 18:39:13.297971    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
18:39:13: [control-plane-check] kube-apiserver is healthy after 1.503038774s
18:39:13: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A954)

<details><summary>context</summary>
<pre>18:40:34: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)
18:40:46: &#43; rm -f /tmp/kubevirt.deploy.UI1a
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-branch"></a>

## per branch [⬆](#top)


### main (5x / 100.00%)


#### needs-investigation (3x / 60.00%)

<details>
<summary> no matching pattern (3x / 60.00%) </summary>

<hr/>

**1x**: _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)
<details>
<summary>all...</summary>

* _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A667)

<details><summary>context</summary>
<pre>03:41:58: [control-plane-check] kube-scheduler is healthy after 8.962942ms
03:41:58: [control-plane-check] kube-controller-manager is healthy after 10.281151ms
03:41:59: I1205 03:41:59.423344    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
03:41:59: I1205 03:41:59.904478    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
03:42:00: [control-plane-check] kube-apiserver is healthy after 1.502885479s
03:42:00: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1564)

<details><summary>context</summary>
<pre>03:49:53: INFO: Running command line: bazel-bin/push-alpine-ext-kernel-boot-demo.exe &lt;args omitted&gt;
03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF
03:50:05: &#43; rm -f /tmp/kubevirt.deploy.jUBb
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1573)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
03:50:06: selecting podman as container runtime
03:50:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations is being used by the following container(s): 3b310f0b5b8b0025a05348227c3e6adf8b0bb5ac91e186002f82819b24ba8378: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)
<details>
<summary>all...</summary>

* _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>12:23:38: [control-plane-check] kube-controller-manager is healthy after 8.623893ms
12:23:38: [control-plane-check] kube-scheduler is healthy after 10.982909ms
12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A626)

<details><summary>context</summary>
<pre>12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A628)

<details><summary>context</summary>
<pre>12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: [control-plane-check] kube-apiserver is healthy after 2.502829013s
12:23:40: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1311)

<details><summary>context</summary>
<pre>12:29:27: INFO: Running command line: bazel-bin/push-example-hook-sidecar.exe &lt;args omitted&gt;
12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer
12:29:32: &#43; rm -f /tmp/kubevirt.deploy.H46g
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1320)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:29:32: selecting podman as container runtime
12:29:55: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-serial is being used by the following container(s): e4d8f687cac691a2d9495cec98c2450dff657cf72195bd1bc5f44313a3dd8ecc: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)
<details>
<summary>all...</summary>

* _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A616)

<details><summary>context</summary>
<pre>19:37:01: [control-plane-check] kube-scheduler is healthy after 3.683167ms
19:37:01: [control-plane-check] kube-controller-manager is healthy after 4.153634ms
19:37:01: I1203 19:37:01.268489    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
19:37:02: I1203 19:37:01.768231    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
19:37:02: I1203 19:37:02.269425    1939 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
19:37:02: [control-plane-check] kube-apiserver is healthy after 1.502986058s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1211)

<details><summary>context</summary>
<pre>19:41:38: INFO: Running command line: bazel-bin/push-virt-launcher.exe &lt;args omitted&gt;
19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer
19:41:45: &#43; rm -f /tmp/kubevirt.deploy.oKi9
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1220)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
19:41:45: selecting podman as container runtime
19:42:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): f33d5d95991ffbb6c11d5a8c1594705130a40e718346b98eb96066101bf9fce6: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (2x / 40.00%)

<details>
<summary> container image pull failure (2x / 40.00%) </summary>

<hr/>

**1x**: _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)
<details>
<summary>all...</summary>

* _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A609)

<details><summary>context</summary>
<pre>09:32:23: I1210 09:32:23.705240    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:23: [control-plane-check] kube-scheduler is healthy after 4.746393ms
09:32:24: I1210 09:32:24.203650    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
09:32:24: I1210 09:32:24.702793    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
09:32:25: [control-plane-check] kube-apiserver is healthy after 1.503000173s
09:32:25: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A937)

<details><summary>context</summary>
<pre>09:33:21: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)
09:33:30: &#43; rm -f /tmp/kubevirt.deploy.DWXT
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)
<details>
<summary>all...</summary>

* _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A607)

<details><summary>context</summary>
<pre>18:39:12: [control-plane-check] kube-controller-manager is healthy after 7.578362ms
18:39:12: [control-plane-check] kube-scheduler is healthy after 7.923202ms
18:39:13: I1203 18:39:12.797458    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
18:39:13: I1203 18:39:13.297971    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
18:39:13: [control-plane-check] kube-apiserver is healthy after 1.503038774s
18:39:13: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A954)

<details><summary>context</summary>
<pre>18:40:34: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)
18:40:46: &#43; rm -f /tmp/kubevirt.deploy.UI1a
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-sig"></a>

## per SIG [⬆](#top)


### sig-compute (5x / 100.00%)


#### needs-investigation (3x / 60.00%)

<details>
<summary> no matching pattern (3x / 60.00%) </summary>

<hr/>

**1x**: _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)
<details>
<summary>all...</summary>

* _2026-12-05 03:41:23 &#43;0000 UTC_: <code>03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1562)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A667)

<details><summary>context</summary>
<pre>03:41:58: [control-plane-check] kube-scheduler is healthy after 8.962942ms
03:41:58: [control-plane-check] kube-controller-manager is healthy after 10.281151ms
03:41:59: I1205 03:41:59.423344    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
03:41:59: I1205 03:41:59.904411    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
03:41:59: I1205 03:41:59.904478    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
03:42:00: [control-plane-check] kube-apiserver is healthy after 1.502885479s
03:42:00: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1564)

<details><summary>context</summary>
<pre>03:49:53: INFO: Running command line: bazel-bin/push-alpine-ext-kernel-boot-demo.exe &lt;args omitted&gt;
03:50:03: Error during deploy: deploying images: Patch &#34;http://localhost:43129/v2/kubevirt/alpine-ext-kernel-boot-demo/blobs/uploads/86b4a9cf-9d92-4179-9eb8-0d8bd1f5472d?_state=i19Vq3Lo56r08A2I6lIRPIYcUNbdG1v4D6bs0f04Lvx7Ik5hbWUiOiJrdWJldmlydC9hbHBpbmUtZXh0LWtlcm5lbC1ib290LWRlbW8iLCJVVUlEIjoiODZiNGE5Y2YtOWQ5Mi00MTc5LTllYjgtMGQ4YmQxZjU0NzJkIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTA1VDAzOjUwOjAyLjM0NjAxMzIyNloifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:57388-&gt;127.0.0.1:43129: unexpected EOF
03:50:05: &#43; rm -f /tmp/kubevirt.deploy.jUBb
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19814/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2129058384819785728#1:build-log.txt%3A1573)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
03:50:06: selecting podman as container runtime
03:50:47: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations is being used by the following container(s): 3b310f0b5b8b0025a05348227c3e6adf8b0bb5ac91e186002f82819b24ba8378: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)
<details>
<summary>all...</summary>

* _2026-12-04 12:18:59 &#43;0000 UTC_: <code>12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1309)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>12:23:38: [control-plane-check] kube-controller-manager is healthy after 8.623893ms
12:23:38: [control-plane-check] kube-scheduler is healthy after 10.982909ms
12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A626)

<details><summary>context</summary>
<pre>12:23:38: I1204 12:23:39.017850    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:23:39: I1204 12:23:39.516757    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A628)

<details><summary>context</summary>
<pre>12:23:39: I1204 12:23:39.516808    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:39: I1204 12:23:40.022295    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:39: I1204 12:23:40.022402    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: I1204 12:23:40.658444    1959 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:23:40: I1204 12:23:40.658557    1959 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:23:40: [control-plane-check] kube-apiserver is healthy after 2.502829013s
12:23:40: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1311)

<details><summary>context</summary>
<pre>12:29:27: INFO: Running command line: bazel-bin/push-example-hook-sidecar.exe &lt;args omitted&gt;
12:29:29: Error during deploy: deploying images: Patch &#34;http://localhost:33279/v2/kubevirt/example-hook-sidecar/blobs/uploads/c6341798-81ae-4c58-85df-8a76498d9584?_state=Sy1nZ9T3y--XNB0yJluj9jR0Gv0PkfyTocOeT9m1HUp7Ik5hbWUiOiJrdWJldmlydC9leGFtcGxlLWhvb2stc2lkZWNhciIsIlVVSUQiOiJjNjM0MTc5OC04MWFlLTRjNTgtODVkZi04YTc2NDk4ZDk1ODQiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDRUMTI6Mjk6MjguOTc1NTI0NDg2WiJ9&#34;: readfrom tcp 127.0.0.1:34458-&gt;127.0.0.1:33279: stream error: stream ID 95; INTERNAL_ERROR; received from peer
12:29:32: &#43; rm -f /tmp/kubevirt.deploy.H46g
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20192/pull-kubevirt-e2e-k8s-1.37-sig-compute-serial/2128826239757062144#1:build-log.txt%3A1320)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:29:32: selecting podman as container runtime
12:29:55: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-compute-serial is being used by the following container(s): e4d8f687cac691a2d9495cec98c2450dff657cf72195bd1bc5f44313a3dd8ecc: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)
<details>
<summary>all...</summary>

* _2026-12-03 19:36:24 &#43;0000 UTC_: <code>19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1209)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A616)

<details><summary>context</summary>
<pre>19:37:01: [control-plane-check] kube-scheduler is healthy after 3.683167ms
19:37:01: [control-plane-check] kube-controller-manager is healthy after 4.153634ms
19:37:01: I1203 19:37:01.268489    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
19:37:02: I1203 19:37:01.768188    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
19:37:02: I1203 19:37:01.768231    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
19:37:02: I1203 19:37:02.269425    1939 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
19:37:02: [control-plane-check] kube-apiserver is healthy after 1.502986058s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1211)

<details><summary>context</summary>
<pre>19:41:38: INFO: Running command line: bazel-bin/push-virt-launcher.exe &lt;args omitted&gt;
19:41:41: Error during deploy: deploying images: Patch &#34;http://localhost:38929/v2/kubevirt/virt-launcher/blobs/uploads/288f290b-073a-4351-98bb-7f3d03bff78f?_state=aISWBEIAFHd0TNJkoKhF8kwpM6k1A1rEc63rt128jZF7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWxhdW5jaGVyIiwiVVVJRCI6IjI4OGYyOTBiLTA3M2EtNDM1MS05OGJiLTdmM2QwM2JmZjc4ZiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxOTo0MTo0MC43NDA3Mzk3MDhaIn0%3D&#34;: readfrom tcp 127.0.0.1:58518-&gt;127.0.0.1:38929: stream error: stream ID 95; INTERNAL_ERROR; received from peer
19:41:45: &#43; rm -f /tmp/kubevirt.deploy.oKi9
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19846/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128557035204120576#1:build-log.txt%3A1220)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
19:41:45: selecting podman as container runtime
19:42:07: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): f33d5d95991ffbb6c11d5a8c1594705130a40e718346b98eb96066101bf9fce6: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (2x / 40.00%)

<details>
<summary> container image pull failure (2x / 40.00%) </summary>

<hr/>

**1x**: _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)
<details>
<summary>all...</summary>

* _2026-12-10 09:31:30 &#43;0000 UTC_: <code>09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A935)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A609)

<details><summary>context</summary>
<pre>09:32:23: I1210 09:32:23.705240    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:23: [control-plane-check] kube-scheduler is healthy after 4.746393ms
09:32:24: I1210 09:32:24.203650    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
09:32:24: I1210 09:32:24.702738    1960 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
09:32:24: I1210 09:32:24.702793    1960 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
09:32:25: [control-plane-check] kube-apiserver is healthy after 1.503000173s
09:32:25: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20133/pull-kubevirt-e2e-k8s-1.37-sig-compute/2130958439080267776#1:build-log.txt%3A937)

<details><summary>context</summary>
<pre>09:33:21: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
09:33:30: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage109828694/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T093318Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=8ac27b6d94a7e5f969a652a17f1cf8c42d40a0f26122e64f33489176b26d4924&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796896098~hmac=79f09ea6bf6f4d80ce610f19864df37cb6bd87e88e603d48b56e5fd4147f1ea9&#34;: EOF)
09:33:30: &#43; rm -f /tmp/kubevirt.deploy.DWXT
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)
<details>
<summary>all...</summary>

* _2026-12-03 18:38:28 &#43;0000 UTC_: <code>18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A952)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A607)

<details><summary>context</summary>
<pre>18:39:12: [control-plane-check] kube-controller-manager is healthy after 7.578362ms
18:39:12: [control-plane-check] kube-scheduler is healthy after 7.923202ms
18:39:13: I1203 18:39:12.797458    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
18:39:13: I1203 18:39:13.297899    1939 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
18:39:13: I1203 18:39:13.297971    1939 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
18:39:13: [control-plane-check] kube-apiserver is healthy after 1.503038774s
18:39:13: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20182/pull-kubevirt-e2e-k8s-1.37-sig-operator/2128553904856633344#1:build-log.txt%3A954)

<details><summary>context</summary>
<pre>18:40:34: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
18:40:46: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1695423101/8&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/e3/e3fcc3ae51bedd7e06532ba993330138d4914263d216e6b28ba52d35d12d47f7?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261203%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261203T184031Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=ed9a8fc4a8b3f46603bcc2b003a9e2655771f7fca8332ff8efed679def201364&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796324131~hmac=e04483bd954704d76427ad87a3e718fb422eea0ee067e726525727b43ee1aa5c&#34;: EOF)
18:40:46: &#43; rm -f /tmp/kubevirt.deploy.UI1a
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

Last updated: 2026-12-10 18:13:58
