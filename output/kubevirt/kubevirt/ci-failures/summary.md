





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-14 (1x / 50.00%)


#### internal (1x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)
<details>
<summary>all...</summary>

* _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A899)

<details><summary>context</summary>
<pre>08:30:08: &#43; [[ -n &#39;&#39; ]]
08:30:08: &#43; wait 111
08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-13 (1x / 50.00%)


#### internal (1x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-13 10:14:40 &#43;0000 UTC_: <code>10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1710)
<details>
<summary>all...</summary>

* _2026-12-13 10:14:40 &#43;0000 UTC_: <code>10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1710)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A657)

<details><summary>context</summary>
<pre>10:16:46: [control-plane-check] kube-scheduler is healthy after 4.991774ms
10:16:46: [control-plane-check] kube-controller-manager is healthy after 5.320329ms
10:16:46: I1213 10:16:46.555301    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:16:47: I1213 10:16:47.051536    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:16:47: [control-plane-check] kube-apiserver is healthy after 1.502773601s
10:16:47: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1711)

<details><summary>context</summary>
<pre>10:27:58: 
10:27:58: &#43; wait 94
10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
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


### internal (2x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (2x / 100.00%) </summary>

<hr/>

**2x**: _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)
<details>
<summary>all...</summary>

* _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)
<details><summary>context</summary>
<pre>08:30:08: QEMU monitor socket is ready.
08:30:08: &#43; [[ -n &#39;&#39; ]]
08:30:08: &#43; wait 111
08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A899)

<details><summary>context</summary>
<pre>08:30:08: &#43; [[ -n &#39;&#39; ]]
08:30:08: &#43; wait 111
08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



* _2026-12-13 10:14:40 &#43;0000 UTC_: <code>10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1710)
<details><summary>context</summary>
<pre>10:27:58: &#43; [[ -n &#39;&#39; ]]
10:27:58: 
10:27:58: &#43; wait 94
10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A657)

<details><summary>context</summary>
<pre>10:16:46: [control-plane-check] kube-scheduler is healthy after 4.991774ms
10:16:46: [control-plane-check] kube-controller-manager is healthy after 5.320329ms
10:16:46: I1213 10:16:46.555301    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:16:47: I1213 10:16:47.051536    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:16:47: [control-plane-check] kube-apiserver is healthy after 1.502773601s
10:16:47: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1711)

<details><summary>context</summary>
<pre>10:27:58: 
10:27:58: &#43; wait 94
10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-branch"></a>

## per branch [⬆](#top)


### main (2x / 100.00%)


#### internal (2x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (2x / 100.00%) </summary>

<hr/>

**2x**: _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)
<details>
<summary>all...</summary>

* _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A899)

<details><summary>context</summary>
<pre>08:30:08: &#43; [[ -n &#39;&#39; ]]
08:30:08: &#43; wait 111
08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



* _2026-12-13 10:14:40 &#43;0000 UTC_: <code>10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1710)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A657)

<details><summary>context</summary>
<pre>10:16:46: [control-plane-check] kube-scheduler is healthy after 4.991774ms
10:16:46: [control-plane-check] kube-controller-manager is healthy after 5.320329ms
10:16:46: I1213 10:16:46.555301    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:16:47: I1213 10:16:47.051536    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:16:47: [control-plane-check] kube-apiserver is healthy after 1.502773601s
10:16:47: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1711)

<details><summary>context</summary>
<pre>10:27:58: 
10:27:58: &#43; wait 94
10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

<a id="per-sig"></a>

## per SIG [⬆](#top)


### sig-compute (1x / 50.00%)


#### internal (1x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)
<details>
<summary>all...</summary>

* _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A899)

<details><summary>context</summary>
<pre>08:30:08: &#43; [[ -n &#39;&#39; ]]
08:30:08: &#43; wait 111
08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-network (1x / 50.00%)


#### internal (1x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-13 10:14:40 &#43;0000 UTC_: <code>10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1710)
<details>
<summary>all...</summary>

* _2026-12-13 10:14:40 &#43;0000 UTC_: <code>10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1710)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A657)

<details><summary>context</summary>
<pre>10:16:46: [control-plane-check] kube-scheduler is healthy after 4.991774ms
10:16:46: [control-plane-check] kube-controller-manager is healthy after 5.320329ms
10:16:46: I1213 10:16:46.555301    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
10:16:47: I1213 10:16:47.051480    1988 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
10:16:47: I1213 10:16:47.051536    1988 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
10:16:47: [control-plane-check] kube-apiserver is healthy after 1.502773601s
10:16:47: [upload-config] Storing the configuration used in ConfigMap &#34;kubeadm-config&#34; in the &#34;kube-system&#34; Namespace</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:187: cluster-up] Error 1</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20305/pull-kubevirt-e2e-k8s-1.37-sig-network/2132056448413208576#1:build-log.txt%3A1711)

<details><summary>context</summary>
<pre>10:27:58: 
10:27:58: &#43; wait 94
10:28:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed
make: *** [Makefile:187: cluster-up] Error 1
&#43;&#43; collect_debug_logs
&#43;&#43; local containers
&#43;&#43;&#43; determine_cri_bin</pre>
</details>


</details>



</details>

<hr/>
</details>

Last updated: 2026-12-19 21:09:21
