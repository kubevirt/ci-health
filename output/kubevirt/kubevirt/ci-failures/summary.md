





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-05 (1x / 8.33%)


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

### 2026-12-04 (1x / 8.33%)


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

### 2026-12-03 (6x / 50.00%)


#### internal (3x / 50.00%)

<details>
<summary> missing command in CI environment (3x / 50.00%) </summary>

<hr/>

**2x**: _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>13:20:50: [control-plane-check] kube-scheduler is healthy after 8.075453ms
13:20:50: [control-plane-check] kube-controller-manager is healthy after 8.746396ms
13:20:50: I1203 08:20:50.885349    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:51: I1203 08:20:51.383672    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:51: [control-plane-check] kube-apiserver is healthy after 1.502064808s
13:20:51: I1203 08:20:51.884104    1915 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2134)

<details><summary>context</summary>
<pre>13:31:15: INFO: Build completed successfully, 22 total actions
13:31:15: INFO: Running command line: bazel-bin/goimports.bash
13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2143)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:31:20: selecting podman as container runtime
13:31:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 187e7c56d1a3969544ab527a6ba934286ae52093cf3faa50d6e162cbea564803: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



* _2026-12-03 13:19:42 &#43;0000 UTC_: <code>13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2198)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A629)

<details><summary>context</summary>
<pre>13:20:39: [control-plane-check] kube-controller-manager is healthy after 3.474382ms
13:20:39: [control-plane-check] kube-scheduler is healthy after 8.338788ms
13:20:39: I1203 08:20:39.950931    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:40: I1203 08:20:40.451273    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:40: I1203 08:20:40.950118    1907 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:40: [control-plane-check] kube-apiserver is healthy after 1.501592017s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2199)

<details><summary>context</summary>
<pre>13:36:12: INFO: Build completed successfully, 22 total actions
13:36:12: INFO: Running command line: bazel-bin/goimports.bash
13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2208)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:36:30: selecting podman as container runtime
13:37:20: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 448c825e77ea019032f54536f07be88c42cfe0152f942fb23ec268168cbb925a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A642)

<details><summary>context</summary>
<pre>13:20:34: [control-plane-check] kube-controller-manager is healthy after 3.769531ms
13:20:34: [control-plane-check] kube-scheduler is healthy after 5.317431ms
13:20:34: I1203 08:20:34.705824    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:35: I1203 08:20:35.205449    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:35: I1203 08:20:35.705963    1956 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:35: [control-plane-check] kube-apiserver is healthy after 1.502195234s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1714)

<details><summary>context</summary>
<pre>13:33:47: INFO: Build completed successfully, 0 total actions
13:33:47: ./hack/build-manifests.sh: line 48: find: command not found
13:33:51: &#43; rm -f /tmp/kubevirt.deploy.Xn9u
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1723)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:33:51: selecting podman as container runtime
13:34:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-network is being used by the following container(s): 95a77e820e8a2bb90bc996b5783e2d6832f4d032b3ca8e6832beb895f9ac30a3: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### needs-investigation (2x / 33.33%)

<details>
<summary> no matching pattern (2x / 33.33%) </summary>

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

**1x**: _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)
<details>
<summary>all...</summary>

* _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>10:45:10: [control-plane-check] kube-scheduler is healthy after 8.16474ms
10:45:10: [control-plane-check] kube-controller-manager is healthy after 10.465292ms
10:45:11: I1203 10:45:11.192754    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:45:11: I1203 10:45:11.691547    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:45:12: I1203 10:45:12.192501    1938 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
10:45:12: [control-plane-check] kube-apiserver is healthy after 1.502594404s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1392)

<details><summary>context</summary>
<pre>10:52:18: INFO: Running command line: bazel-bin/push-virt-synchronization-controller.exe &lt;args omitted&gt;
10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer
10:52:22: &#43; rm -f /tmp/kubevirt.deploy.3Gac
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1401)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:52:23: selecting podman as container runtime
10:52:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-monitoring is being used by the following container(s): acd98a4eb7d6a4efeb85105b6fc5cf6c98063b5a5e11b0cdff8391b2d175b8a2: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (1x / 16.67%)

<details>
<summary> container image pull failure (1x / 16.67%) </summary>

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

### 2026-12-02 (2x / 16.67%)


#### external (1x / 50.00%)

<details>
<summary> container image pull failure (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)
<details>
<summary>all...</summary>

* _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:174: cluster-up] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A544)

<details><summary>context</summary>
<pre>09:30:22: Copying blob sha256:7be39e07f3a362cb350d0d0b5a554e29829fce73909cb105a3eafeaa5677068a
09:30:22: Copying blob sha256:5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8
09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)
make: *** [Makefile:174: cluster-up] Error 125
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

#### needs-investigation (1x / 50.00%)

<details>
<summary> no matching pattern (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)
<details>
<summary>all...</summary>

* _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>12:08:47: [control-plane-check] kube-controller-manager is healthy after 3.990543ms
12:08:47: [control-plane-check] kube-scheduler is healthy after 10.319132ms
12:08:47: I1202 07:08:47.292476    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:08:48: I1202 07:08:47.792292    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:08:48: [control-plane-check] kube-apiserver is healthy after 1.503002851s
12:08:48: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1198)

<details><summary>context</summary>
<pre>12:13:26: INFO: Running command line: bazel-bin/push-virt-handler.exe &lt;args omitted&gt;
12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer
12:13:33: &#43; rm -f /tmp/kubevirt.deploy.mqqz
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1207)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:13:33: selecting podman as container runtime
12:13:54: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 4a666e5890ece359ca26d7a2edf46fe38a5425e55999b8417ec9442bde4f6c30: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-01 (2x / 16.67%)


#### needs-investigation (1x / 50.00%)

<details>
<summary> no matching pattern (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)
<details>
<summary>all...</summary>

* _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>14:12:14: [control-plane-check] kube-controller-manager is healthy after 6.507422ms
14:12:14: [control-plane-check] kube-scheduler is healthy after 6.653684ms
14:12:15: I1201 14:12:15.687412    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:12:15: I1201 14:12:16.186657    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:12:16: I1201 14:12:16.685260    1940 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
14:12:16: [control-plane-check] kube-apiserver is healthy after 1.502153302s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1405)

<details><summary>context</summary>
<pre>14:17:15: INFO: Running command line: bazel-bin/push-virt-api.exe &lt;args omitted&gt;
14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer
14:17:20: &#43; rm -f /tmp/kubevirt.deploy.DHsY
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1414)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:20: selecting podman as container runtime
14:17:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): 11cf6a780cbdf2e778cef763375ff5b5cf514e74ed1b794fb0a2243fbc11a4dd: volume is being used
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

**1x**: _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)
<details>
<summary>all...</summary>

* _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:23: bazel-build] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A44)

<details><summary>context</summary>
<pre>11:50:30: Copying blob sha256:e72db699015cb485a27a7e2fd26d285929e9d37dff3199f54e43bb80ef239f87
11:50:30: Copying blob sha256:6fd3cd43edc0f1f123efc21b47476936c9f23f245430f97ebd9dbc771d5f51fa
11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)
make: *** [Makefile:23: bazel-build] Error 125
&#43; EXIT_VALUE=2
&#43; set &#43;o xtrace
Cleaning up after podman in container.</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-error-category"></a>

## per error category [⬆](#top)


### needs-investigation (6x / 50.00%)

<details>
<summary> no matching pattern (6x / 50.00%) </summary>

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

**1x**: _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)
<details>
<summary>all...</summary>

* _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)
<details><summary>context</summary>
<pre>10:52:18: INFO: 32 processes: 501 action cache hit, 22 remote cache hit, 10 internal.
10:52:18: INFO: Build completed successfully, 32 total actions
10:52:18: INFO: Running command line: bazel-bin/push-virt-synchronization-controller.exe &lt;args omitted&gt;
10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer
10:52:22: &#43; rm -f /tmp/kubevirt.deploy.3Gac
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>10:45:10: [control-plane-check] kube-scheduler is healthy after 8.16474ms
10:45:10: [control-plane-check] kube-controller-manager is healthy after 10.465292ms
10:45:11: I1203 10:45:11.192754    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:45:11: I1203 10:45:11.691547    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:45:12: I1203 10:45:12.192501    1938 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
10:45:12: [control-plane-check] kube-apiserver is healthy after 1.502594404s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1392)

<details><summary>context</summary>
<pre>10:52:18: INFO: Running command line: bazel-bin/push-virt-synchronization-controller.exe &lt;args omitted&gt;
10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer
10:52:22: &#43; rm -f /tmp/kubevirt.deploy.3Gac
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1401)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:52:23: selecting podman as container runtime
10:52:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-monitoring is being used by the following container(s): acd98a4eb7d6a4efeb85105b6fc5cf6c98063b5a5e11b0cdff8391b2d175b8a2: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)
<details>
<summary>all...</summary>

* _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)
<details><summary>context</summary>
<pre>12:13:26: INFO: 149 processes: 2916 action cache hit, 128 remote cache hit, 16 internal, 4 processwrapper-sandbox, 1 worker.
12:13:26: INFO: Build completed successfully, 149 total actions
12:13:26: INFO: Running command line: bazel-bin/push-virt-handler.exe &lt;args omitted&gt;
12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer
12:13:33: &#43; rm -f /tmp/kubevirt.deploy.mqqz
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>12:08:47: [control-plane-check] kube-controller-manager is healthy after 3.990543ms
12:08:47: [control-plane-check] kube-scheduler is healthy after 10.319132ms
12:08:47: I1202 07:08:47.292476    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:08:48: I1202 07:08:47.792292    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:08:48: [control-plane-check] kube-apiserver is healthy after 1.503002851s
12:08:48: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1198)

<details><summary>context</summary>
<pre>12:13:26: INFO: Running command line: bazel-bin/push-virt-handler.exe &lt;args omitted&gt;
12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer
12:13:33: &#43; rm -f /tmp/kubevirt.deploy.mqqz
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1207)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:13:33: selecting podman as container runtime
12:13:54: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 4a666e5890ece359ca26d7a2edf46fe38a5425e55999b8417ec9442bde4f6c30: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)
<details>
<summary>all...</summary>

* _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)
<details><summary>context</summary>
<pre>14:17:15: INFO: 1 process: 432 action cache hit, 1 internal.
14:17:15: INFO: Build completed successfully, 1 total action
14:17:15: INFO: Running command line: bazel-bin/push-virt-api.exe &lt;args omitted&gt;
14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer
14:17:20: &#43; rm -f /tmp/kubevirt.deploy.DHsY
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>14:12:14: [control-plane-check] kube-controller-manager is healthy after 6.507422ms
14:12:14: [control-plane-check] kube-scheduler is healthy after 6.653684ms
14:12:15: I1201 14:12:15.687412    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:12:15: I1201 14:12:16.186657    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:12:16: I1201 14:12:16.685260    1940 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
14:12:16: [control-plane-check] kube-apiserver is healthy after 1.502153302s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1405)

<details><summary>context</summary>
<pre>14:17:15: INFO: Running command line: bazel-bin/push-virt-api.exe &lt;args omitted&gt;
14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer
14:17:20: &#43; rm -f /tmp/kubevirt.deploy.DHsY
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1414)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:20: selecting podman as container runtime
14:17:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): 11cf6a780cbdf2e778cef763375ff5b5cf514e74ed1b794fb0a2243fbc11a4dd: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### external (3x / 25.00%)

<details>
<summary> container image pull failure (3x / 25.00%) </summary>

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

**1x**: _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)
<details>
<summary>all...</summary>

* _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)
<details><summary>context</summary>
<pre>09:30:22: Getting image source signatures
09:30:22: Copying blob sha256:7be39e07f3a362cb350d0d0b5a554e29829fce73909cb105a3eafeaa5677068a
09:30:22: Copying blob sha256:5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8
09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)
make: *** [Makefile:174: cluster-up] Error 125
&#43;&#43; collect_debug_logs
&#43;&#43; local containers</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:174: cluster-up] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A544)

<details><summary>context</summary>
<pre>09:30:22: Copying blob sha256:7be39e07f3a362cb350d0d0b5a554e29829fce73909cb105a3eafeaa5677068a
09:30:22: Copying blob sha256:5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8
09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)
make: *** [Makefile:174: cluster-up] Error 125
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)
<details>
<summary>all...</summary>

* _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)
<details><summary>context</summary>
<pre>11:50:30: Copying blob sha256:8bbc2e79917dd39e0c32bab564fdd18ea595fde718e9b0434be3272be9d223d7
11:50:30: Copying blob sha256:e72db699015cb485a27a7e2fd26d285929e9d37dff3199f54e43bb80ef239f87
11:50:30: Copying blob sha256:6fd3cd43edc0f1f123efc21b47476936c9f23f245430f97ebd9dbc771d5f51fa
11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)
make: *** [Makefile:23: bazel-build] Error 125
&#43; EXIT_VALUE=2
&#43; set &#43;o xtrace</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:23: bazel-build] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A44)

<details><summary>context</summary>
<pre>11:50:30: Copying blob sha256:e72db699015cb485a27a7e2fd26d285929e9d37dff3199f54e43bb80ef239f87
11:50:30: Copying blob sha256:6fd3cd43edc0f1f123efc21b47476936c9f23f245430f97ebd9dbc771d5f51fa
11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)
make: *** [Makefile:23: bazel-build] Error 125
&#43; EXIT_VALUE=2
&#43; set &#43;o xtrace
Cleaning up after podman in container.</pre>
</details>


</details>



</details>

<hr/>
</details>

### internal (3x / 25.00%)

<details>
<summary> missing command in CI environment (3x / 25.00%) </summary>

<hr/>

**2x**: _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)
<details><summary>context</summary>
<pre>13:31:15: INFO: 22 processes: 1 action cache hit, 16 remote cache hit, 6 internal.
13:31:15: INFO: Build completed successfully, 22 total actions
13:31:15: INFO: Running command line: bazel-bin/goimports.bash
13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>13:20:50: [control-plane-check] kube-scheduler is healthy after 8.075453ms
13:20:50: [control-plane-check] kube-controller-manager is healthy after 8.746396ms
13:20:50: I1203 08:20:50.885349    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:51: I1203 08:20:51.383672    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:51: [control-plane-check] kube-apiserver is healthy after 1.502064808s
13:20:51: I1203 08:20:51.884104    1915 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2134)

<details><summary>context</summary>
<pre>13:31:15: INFO: Build completed successfully, 22 total actions
13:31:15: INFO: Running command line: bazel-bin/goimports.bash
13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2143)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:31:20: selecting podman as container runtime
13:31:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 187e7c56d1a3969544ab527a6ba934286ae52093cf3faa50d6e162cbea564803: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



* _2026-12-03 13:19:42 &#43;0000 UTC_: <code>13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2198)
<details><summary>context</summary>
<pre>13:36:12: INFO: 22 processes: 1 action cache hit, 16 remote cache hit, 6 internal.
13:36:12: INFO: Build completed successfully, 22 total actions
13:36:12: INFO: Running command line: bazel-bin/goimports.bash
13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A629)

<details><summary>context</summary>
<pre>13:20:39: [control-plane-check] kube-controller-manager is healthy after 3.474382ms
13:20:39: [control-plane-check] kube-scheduler is healthy after 8.338788ms
13:20:39: I1203 08:20:39.950931    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:40: I1203 08:20:40.451273    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:40: I1203 08:20:40.950118    1907 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:40: [control-plane-check] kube-apiserver is healthy after 1.501592017s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2199)

<details><summary>context</summary>
<pre>13:36:12: INFO: Build completed successfully, 22 total actions
13:36:12: INFO: Running command line: bazel-bin/goimports.bash
13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2208)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:36:30: selecting podman as container runtime
13:37:20: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 448c825e77ea019032f54536f07be88c42cfe0152f942fb23ec268168cbb925a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)
<details><summary>context</summary>
<pre>13:33:47: INFO: Elapsed time: 0.893s, Critical Path: 0.00s
13:33:47: INFO: 0 processes.
13:33:47: INFO: Build completed successfully, 0 total actions
13:33:47: ./hack/build-manifests.sh: line 48: find: command not found
13:33:51: &#43; rm -f /tmp/kubevirt.deploy.Xn9u
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A642)

<details><summary>context</summary>
<pre>13:20:34: [control-plane-check] kube-controller-manager is healthy after 3.769531ms
13:20:34: [control-plane-check] kube-scheduler is healthy after 5.317431ms
13:20:34: I1203 08:20:34.705824    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:35: I1203 08:20:35.205449    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:35: I1203 08:20:35.705963    1956 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:35: [control-plane-check] kube-apiserver is healthy after 1.502195234s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1714)

<details><summary>context</summary>
<pre>13:33:47: INFO: Build completed successfully, 0 total actions
13:33:47: ./hack/build-manifests.sh: line 48: find: command not found
13:33:51: &#43; rm -f /tmp/kubevirt.deploy.Xn9u
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1723)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:33:51: selecting podman as container runtime
13:34:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-network is being used by the following container(s): 95a77e820e8a2bb90bc996b5783e2d6832f4d032b3ca8e6832beb895f9ac30a3: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-branch"></a>

## per branch [⬆](#top)


### main (10x / 83.33%)


#### needs-investigation (6x / 60.00%)

<details>
<summary> no matching pattern (6x / 60.00%) </summary>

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

**1x**: _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)
<details>
<summary>all...</summary>

* _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>10:45:10: [control-plane-check] kube-scheduler is healthy after 8.16474ms
10:45:10: [control-plane-check] kube-controller-manager is healthy after 10.465292ms
10:45:11: I1203 10:45:11.192754    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:45:11: I1203 10:45:11.691547    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:45:12: I1203 10:45:12.192501    1938 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
10:45:12: [control-plane-check] kube-apiserver is healthy after 1.502594404s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1392)

<details><summary>context</summary>
<pre>10:52:18: INFO: Running command line: bazel-bin/push-virt-synchronization-controller.exe &lt;args omitted&gt;
10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer
10:52:22: &#43; rm -f /tmp/kubevirt.deploy.3Gac
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1401)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:52:23: selecting podman as container runtime
10:52:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-monitoring is being used by the following container(s): acd98a4eb7d6a4efeb85105b6fc5cf6c98063b5a5e11b0cdff8391b2d175b8a2: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)
<details>
<summary>all...</summary>

* _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>12:08:47: [control-plane-check] kube-controller-manager is healthy after 3.990543ms
12:08:47: [control-plane-check] kube-scheduler is healthy after 10.319132ms
12:08:47: I1202 07:08:47.292476    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:08:48: I1202 07:08:47.792292    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:08:48: [control-plane-check] kube-apiserver is healthy after 1.503002851s
12:08:48: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1198)

<details><summary>context</summary>
<pre>12:13:26: INFO: Running command line: bazel-bin/push-virt-handler.exe &lt;args omitted&gt;
12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer
12:13:33: &#43; rm -f /tmp/kubevirt.deploy.mqqz
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1207)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:13:33: selecting podman as container runtime
12:13:54: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 4a666e5890ece359ca26d7a2edf46fe38a5425e55999b8417ec9442bde4f6c30: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)
<details>
<summary>all...</summary>

* _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>14:12:14: [control-plane-check] kube-controller-manager is healthy after 6.507422ms
14:12:14: [control-plane-check] kube-scheduler is healthy after 6.653684ms
14:12:15: I1201 14:12:15.687412    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:12:15: I1201 14:12:16.186657    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:12:16: I1201 14:12:16.685260    1940 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
14:12:16: [control-plane-check] kube-apiserver is healthy after 1.502153302s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1405)

<details><summary>context</summary>
<pre>14:17:15: INFO: Running command line: bazel-bin/push-virt-api.exe &lt;args omitted&gt;
14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer
14:17:20: &#43; rm -f /tmp/kubevirt.deploy.DHsY
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1414)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:20: selecting podman as container runtime
14:17:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): 11cf6a780cbdf2e778cef763375ff5b5cf514e74ed1b794fb0a2243fbc11a4dd: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### internal (3x / 30.00%)

<details>
<summary> missing command in CI environment (3x / 30.00%) </summary>

<hr/>

**2x**: _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>13:20:50: [control-plane-check] kube-scheduler is healthy after 8.075453ms
13:20:50: [control-plane-check] kube-controller-manager is healthy after 8.746396ms
13:20:50: I1203 08:20:50.885349    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:51: I1203 08:20:51.383672    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:51: [control-plane-check] kube-apiserver is healthy after 1.502064808s
13:20:51: I1203 08:20:51.884104    1915 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2134)

<details><summary>context</summary>
<pre>13:31:15: INFO: Build completed successfully, 22 total actions
13:31:15: INFO: Running command line: bazel-bin/goimports.bash
13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2143)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:31:20: selecting podman as container runtime
13:31:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 187e7c56d1a3969544ab527a6ba934286ae52093cf3faa50d6e162cbea564803: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



* _2026-12-03 13:19:42 &#43;0000 UTC_: <code>13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2198)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A629)

<details><summary>context</summary>
<pre>13:20:39: [control-plane-check] kube-controller-manager is healthy after 3.474382ms
13:20:39: [control-plane-check] kube-scheduler is healthy after 8.338788ms
13:20:39: I1203 08:20:39.950931    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:40: I1203 08:20:40.451273    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:40: I1203 08:20:40.950118    1907 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:40: [control-plane-check] kube-apiserver is healthy after 1.501592017s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2199)

<details><summary>context</summary>
<pre>13:36:12: INFO: Build completed successfully, 22 total actions
13:36:12: INFO: Running command line: bazel-bin/goimports.bash
13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2208)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:36:30: selecting podman as container runtime
13:37:20: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 448c825e77ea019032f54536f07be88c42cfe0152f942fb23ec268168cbb925a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A642)

<details><summary>context</summary>
<pre>13:20:34: [control-plane-check] kube-controller-manager is healthy after 3.769531ms
13:20:34: [control-plane-check] kube-scheduler is healthy after 5.317431ms
13:20:34: I1203 08:20:34.705824    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:35: I1203 08:20:35.205449    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:35: I1203 08:20:35.705963    1956 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:35: [control-plane-check] kube-apiserver is healthy after 1.502195234s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1714)

<details><summary>context</summary>
<pre>13:33:47: INFO: Build completed successfully, 0 total actions
13:33:47: ./hack/build-manifests.sh: line 48: find: command not found
13:33:51: &#43; rm -f /tmp/kubevirt.deploy.Xn9u
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1723)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:33:51: selecting podman as container runtime
13:34:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-network is being used by the following container(s): 95a77e820e8a2bb90bc996b5783e2d6832f4d032b3ca8e6832beb895f9ac30a3: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (1x / 10.00%)

<details>
<summary> container image pull failure (1x / 10.00%) </summary>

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

### release-1.9 (1x / 8.33%)


#### external (1x / 100.00%)

<details>
<summary> container image pull failure (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)
<details>
<summary>all...</summary>

* _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:174: cluster-up] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A544)

<details><summary>context</summary>
<pre>09:30:22: Copying blob sha256:7be39e07f3a362cb350d0d0b5a554e29829fce73909cb105a3eafeaa5677068a
09:30:22: Copying blob sha256:5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8
09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)
make: *** [Makefile:174: cluster-up] Error 125
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

### release-1.7 (1x / 8.33%)


#### external (1x / 100.00%)

<details>
<summary> container image pull failure (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)
<details>
<summary>all...</summary>

* _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:23: bazel-build] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A44)

<details><summary>context</summary>
<pre>11:50:30: Copying blob sha256:e72db699015cb485a27a7e2fd26d285929e9d37dff3199f54e43bb80ef239f87
11:50:30: Copying blob sha256:6fd3cd43edc0f1f123efc21b47476936c9f23f245430f97ebd9dbc771d5f51fa
11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)
make: *** [Makefile:23: bazel-build] Error 125
&#43; EXIT_VALUE=2
&#43; set &#43;o xtrace
Cleaning up after podman in container.</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-sig"></a>

## per SIG [⬆](#top)


### sig-compute (8x / 66.67%)


#### needs-investigation (5x / 62.50%)

<details>
<summary> no matching pattern (5x / 62.50%) </summary>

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

**1x**: _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)
<details>
<summary>all...</summary>

* _2026-12-02 12:07:51 &#43;0000 UTC_: <code>12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1196)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>12:08:47: [control-plane-check] kube-controller-manager is healthy after 3.990543ms
12:08:47: [control-plane-check] kube-scheduler is healthy after 10.319132ms
12:08:47: I1202 07:08:47.292476    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
12:08:48: I1202 07:08:47.792255    1914 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
12:08:48: I1202 07:08:47.792292    1914 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
12:08:48: [control-plane-check] kube-apiserver is healthy after 1.503002851s
12:08:48: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1198)

<details><summary>context</summary>
<pre>12:13:26: INFO: Running command line: bazel-bin/push-virt-handler.exe &lt;args omitted&gt;
12:13:28: Error during deploy: deploying images: Patch &#34;http://localhost:38799/v2/kubevirt/virt-handler/blobs/uploads/bc6d902a-3793-4027-9b96-b71d3600d342?_state=3wUIMmZT_U1PpQFyhhNOHGluagh2rI1dVeabLX0XR3V7Ik5hbWUiOiJrdWJldmlydC92aXJ0LWhhbmRsZXIiLCJVVUlEIjoiYmM2ZDkwMmEtMzc5My00MDI3LTliOTYtYjcxZDM2MDBkMzQyIiwiT2Zmc2V0IjowLCJTdGFydGVkQXQiOiIyMDI2LTEyLTAyVDEyOjEzOjI4LjcyNDQ0MzA1WiJ9&#34;: readfrom tcp 127.0.0.1:57444-&gt;127.0.0.1:38799: stream error: stream ID 93; INTERNAL_ERROR; received from peer
12:13:33: &#43; rm -f /tmp/kubevirt.deploy.mqqz
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19643/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128098664374079488#1:build-log.txt%3A1207)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
12:13:33: selecting podman as container runtime
12:13:54: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 4a666e5890ece359ca26d7a2edf46fe38a5425e55999b8417ec9442bde4f6c30: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)
<details>
<summary>all...</summary>

* _2026-12-01 14:08:17 &#43;0000 UTC_: <code>14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1403)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A615)

<details><summary>context</summary>
<pre>14:12:14: [control-plane-check] kube-controller-manager is healthy after 6.507422ms
14:12:14: [control-plane-check] kube-scheduler is healthy after 6.653684ms
14:12:15: I1201 14:12:15.687412    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
14:12:15: I1201 14:12:16.186540    1940 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
14:12:15: I1201 14:12:16.186657    1940 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
14:12:16: I1201 14:12:16.685260    1940 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
14:12:16: [control-plane-check] kube-apiserver is healthy after 1.502153302s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1405)

<details><summary>context</summary>
<pre>14:17:15: INFO: Running command line: bazel-bin/push-virt-api.exe &lt;args omitted&gt;
14:17:18: Error during deploy: deploying images: Patch &#34;http://localhost:43715/v2/kubevirt/kv-virt-api/blobs/uploads/d14e6171-7aed-499b-81a3-9dd086baccab?_state=vKvU5oySOvVYSgLjyAUvdRvGIfheE6l9sKTrUxUl_KZ7Ik5hbWUiOiJrdWJldmlydC9rdi12aXJ0LWFwaSIsIlVVSUQiOiJkMTRlNjE3MS03YWVkLTQ5OWItODFhMy05ZGQwODZiYWNjYWIiLCJPZmZzZXQiOjAsIlN0YXJ0ZWRBdCI6IjIwMjYtMTItMDFUMTQ6MTc6MTcuNTYzNzYxMTU0WiJ9&#34;: readfrom tcp 127.0.0.1:33734-&gt;127.0.0.1:43715: stream error: stream ID 91; INTERNAL_ERROR; received from peer
14:17:20: &#43; rm -f /tmp/kubevirt.deploy.DHsY
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20144/pull-kubevirt-e2e-k8s-1.37-sig-operator/2127766583404138496#1:build-log.txt%3A1414)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
14:17:20: selecting podman as container runtime
14:17:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-operator is being used by the following container(s): 11cf6a780cbdf2e778cef763375ff5b5cf514e74ed1b794fb0a2243fbc11a4dd: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (2x / 25.00%)

<details>
<summary> container image pull failure (2x / 25.00%) </summary>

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

**1x**: _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)
<details>
<summary>all...</summary>

* _2026-12-02 09:20:09 &#43;0000 UTC_: <code>09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A543)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:174: cluster-up] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20084/pull-kubevirt-e2e-kind-1.35-vgpu-1.9/2128056481117900800#1:build-log.txt%3A544)

<details><summary>context</summary>
<pre>09:30:22: Copying blob sha256:7be39e07f3a362cb350d0d0b5a554e29829fce73909cb105a3eafeaa5677068a
09:30:22: Copying blob sha256:5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8
09:30:24: Error: unable to copy from source docker://quay.io/phoracek/lspci@sha256:0f3cacf7098202ef284308c64e3fc0ba441871a846022bb87d65ff130c79adb1: writing blob: storing blob to file &#34;/var/tmp/container_images_storage1275583513/2&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/5c/5c1b9e8d7bf7b758fa84807a6bce45e4af333e1ddd566b5972550b6fcfbed9b8?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261202%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261202T093024Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=eb165cbc09198dbed869eddbeadeb16db494c572c60f2e4c1556454a56c8ae19&amp;region=us-east-1&amp;namespace=phoracek&amp;repo_name=lspci&amp;akamai_signature=exp=1796204724~hmac=a171fb1ea48568928405265779c3fbc9654ddfd6f3d07e960d5d403e518eeff0&#34;: EOF)
make: *** [Makefile:174: cluster-up] Error 125
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

#### internal (1x / 12.50%)

<details>
<summary> missing command in CI environment (1x / 12.50%) </summary>

<hr/>

**1x**: _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:45 &#43;0000 UTC_: <code>13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2133)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>13:20:50: [control-plane-check] kube-scheduler is healthy after 8.075453ms
13:20:50: [control-plane-check] kube-controller-manager is healthy after 8.746396ms
13:20:50: I1203 08:20:50.885349    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:51: I1203 08:20:51.383600    1915 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:51: I1203 08:20:51.383672    1915 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:51: [control-plane-check] kube-apiserver is healthy after 1.502064808s
13:20:51: I1203 08:20:51.884104    1915 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2134)

<details><summary>context</summary>
<pre>13:31:15: INFO: Build completed successfully, 22 total actions
13:31:15: INFO: Running command line: bazel-bin/goimports.bash
13:31:15: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-operator/2128479143669534720#1:build-log.txt%3A2143)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:31:20: selecting podman as container runtime
13:31:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-operator is being used by the following container(s): 187e7c56d1a3969544ab527a6ba934286ae52093cf3faa50d6e162cbea564803: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-network (1x / 8.33%)


#### internal (1x / 100.00%)

<details>
<summary> missing command in CI environment (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:44 &#43;0000 UTC_: <code>13:33:47: ./hack/build-manifests.sh: line 48: find: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1712)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A642)

<details><summary>context</summary>
<pre>13:20:34: [control-plane-check] kube-controller-manager is healthy after 3.769531ms
13:20:34: [control-plane-check] kube-scheduler is healthy after 5.317431ms
13:20:34: I1203 08:20:34.705824    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:35: I1203 08:20:35.205406    1956 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:35: I1203 08:20:35.205449    1956 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:35: I1203 08:20:35.705963    1956 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:35: [control-plane-check] kube-apiserver is healthy after 1.502195234s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1714)

<details><summary>context</summary>
<pre>13:33:47: INFO: Build completed successfully, 0 total actions
13:33:47: ./hack/build-manifests.sh: line 48: find: command not found
13:33:51: &#43; rm -f /tmp/kubevirt.deploy.Xn9u
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-network/2128479143342379008#1:build-log.txt%3A1723)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:33:51: selecting podman as container runtime
13:34:41: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-network is being used by the following container(s): 95a77e820e8a2bb90bc996b5783e2d6832f4d032b3ca8e6832beb895f9ac30a3: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-storage (1x / 8.33%)


#### internal (1x / 100.00%)

<details>
<summary> missing command in CI environment (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-03 13:19:42 &#43;0000 UTC_: <code>13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2198)
<details>
<summary>all...</summary>

* _2026-12-03 13:19:42 &#43;0000 UTC_: <code>13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2198)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A629)

<details><summary>context</summary>
<pre>13:20:39: [control-plane-check] kube-controller-manager is healthy after 3.474382ms
13:20:39: [control-plane-check] kube-scheduler is healthy after 8.338788ms
13:20:39: I1203 08:20:39.950931    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:20:40: I1203 08:20:40.451198    1907 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:20:40: I1203 08:20:40.451273    1907 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:20:40: I1203 08:20:40.950118    1907 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:20:40: [control-plane-check] kube-apiserver is healthy after 1.501592017s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:28: bazel-build-functests] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2199)

<details><summary>context</summary>
<pre>13:36:12: INFO: Build completed successfully, 22 total actions
13:36:12: INFO: Running command line: bazel-bin/goimports.bash
13:36:12: /tmp/cache/bazel/6f347497f91c9a385dcd9294645b76e0/execroot/_main/bazel-out/k8-fastbuild/bin/goimports.bash: line 14: mktemp: command not found
make: *** [Makefile:28: bazel-build-functests] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19581/pull-kubevirt-e2e-k8s-1.36-sig-storage/2128479143438848000#1:build-log.txt%3A2208)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
13:36:30: selecting podman as container runtime
13:37:20: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.36-sig-storage is being used by the following container(s): 448c825e77ea019032f54536f07be88c42cfe0152f942fb23ec268168cbb925a: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-monitoring (1x / 8.33%)


#### needs-investigation (1x / 100.00%)

<details>
<summary> no matching pattern (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)
<details>
<summary>all...</summary>

* _2026-12-03 10:44:24 &#43;0000 UTC_: <code>10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1390)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A613)

<details><summary>context</summary>
<pre>10:45:10: [control-plane-check] kube-scheduler is healthy after 8.16474ms
10:45:10: [control-plane-check] kube-controller-manager is healthy after 10.465292ms
10:45:11: I1203 10:45:11.192754    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:45:11: I1203 10:45:11.691498    1938 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:45:11: I1203 10:45:11.691547    1938 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:45:12: I1203 10:45:12.192501    1938 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
10:45:12: [control-plane-check] kube-apiserver is healthy after 1.502594404s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1392)

<details><summary>context</summary>
<pre>10:52:18: INFO: Running command line: bazel-bin/push-virt-synchronization-controller.exe &lt;args omitted&gt;
10:52:19: Error during deploy: deploying images: Patch &#34;http://localhost:34651/v2/kubevirt/virt-synchronization-controller/blobs/uploads/e29b7a0e-9f28-42ab-bb44-3ed22275ad96?_state=rkbR65KRYdAgNFyc5cKIUG6GnL34KaeK4YIa2c4vdcJ7Ik5hbWUiOiJrdWJldmlydC92aXJ0LXN5bmNocm9uaXphdGlvbi1jb250cm9sbGVyIiwiVVVJRCI6ImUyOWI3YTBlLTlmMjgtNDJhYi1iYjQ0LTNlZDIyMjc1YWQ5NiIsIk9mZnNldCI6MCwiU3RhcnRlZEF0IjoiMjAyNi0xMi0wM1QxMDo1MjoxOC43NDg2Njc0NVoifQ%3D%3D&#34;: readfrom tcp 127.0.0.1:46008-&gt;127.0.0.1:34651: stream error: stream ID 27; INTERNAL_ERROR; received from peer
10:52:22: &#43; rm -f /tmp/kubevirt.deploy.3Gac
make: *** [Makefile:202: cluster-sync] Error 1
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>



* <strong>cleanup</strong>: <code>make: *** [Makefile:190: cluster-down] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20047/pull-kubevirt-e2e-k8s-1.37-sig-monitoring/2128440055746793472#1:build-log.txt%3A1401)

<details><summary>context</summary>
<pre>./kubevirtci/cluster-up/down.sh
10:52:23: selecting podman as container runtime
10:52:46: Error response from daemon: volume pull-kubevirt-e2e-k8s-1.37-sig-monitoring is being used by the following container(s): acd98a4eb7d6a4efeb85105b6fc5cf6c98063b5a5e11b0cdff8391b2d175b8a2: volume is being used
make: *** [Makefile:190: cluster-down] Error 1
&#43; true
&#43; exit 2
&#43; EXIT_VALUE=2</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-performance (1x / 8.33%)


#### external (1x / 100.00%)

<details>
<summary> container image pull failure (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)
<details>
<summary>all...</summary>

* _2026-12-01 11:50:15 &#43;0000 UTC_: <code>11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A43)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:23: bazel-build] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20141/pull-kubevirt-e2e-k8s-1.34-sig-performance-1.7/2127731861005275136#1:build-log.txt%3A44)

<details><summary>context</summary>
<pre>11:50:30: Copying blob sha256:e72db699015cb485a27a7e2fd26d285929e9d37dff3199f54e43bb80ef239f87
11:50:30: Copying blob sha256:6fd3cd43edc0f1f123efc21b47476936c9f23f245430f97ebd9dbc771d5f51fa
11:50:46: Error: unable to copy from source docker://quay.io/kubevirt/builder:2510281240-82d14f4b41: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2817757208/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/47/471cdf38d36066895bd20bed80420f86afb273f02a1f473ebdeda9d3cbde0ad2?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261201%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261201T115027Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e8d1edc9aa6ca715719f99f7ed0229c88a5df769da9a9b86025c6f61bd9c6f96&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder&amp;akamai_signature=exp=1796126727~hmac=413f0f3bacbca63551b3487e617d8e190b6914ac7df826e7e7e6eb3ee33a54a3&#34;: EOF)
make: *** [Makefile:23: bazel-build] Error 125
&#43; EXIT_VALUE=2
&#43; set &#43;o xtrace
Cleaning up after podman in container.</pre>
</details>


</details>



</details>

<hr/>
</details>

Last updated: 2026-12-08 09:14:32
