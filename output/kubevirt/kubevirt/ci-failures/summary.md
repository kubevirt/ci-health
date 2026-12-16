





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-14 (1x / 11.11%)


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

### 2026-12-13 (1x / 11.11%)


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

### 2026-12-11 (5x / 55.56%)


#### needs-investigation (3x / 60.00%)

<details>
<summary> no error snippets (1x / 20.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:26 &#43;0000 UTC_:  _(no match in error message grep)_ [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:26 &#43;0000 UTC_: [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)




</details>

<hr/>
</details>
<details>
<summary> no initiating failure identified (1x / 20.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)




</details>

<hr/>
</details>
<details>
<summary> no matching pattern (1x / 20.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A791)

<details><summary>context</summary>
<pre>15:19:45: [control-plane-check] Checking kube-scheduler at https://127.0.0.1:10259/livez
15:19:47: [control-plane-check] kube-controller-manager is healthy after 2.506459698s
15:19:50: [control-plane-check] kube-scheduler is healthy after 4.575374955s
15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
15:19:51: [control-plane-check] kube-apiserver is healthy after 6.502908555s
15:19:51: I1211 10:19:51.962997    1618 kubeconfig.go:665] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists
15:19:51: I1211 10:19:51.966529    1618 kubeconfig.go:738] creating the ClusterRoleBinding for the kubeadm:cluster-admins Group by using super-admin.conf</pre>
</details>


</details>



</details>

<hr/>
</details>

#### pr-build (1x / 20.00%)

<details>
<summary> ginkgo test failure marker (1x / 20.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5116)

<details><summary>context</summary>
<pre>15:54:38:
15:54:38:   Captured StdOut/StdErr Output &gt;&gt;
15:54:38:   I1211 15:53:26.924365  403817 warnings.go:110] &#34;Warning: v1 Endpoints is deprecated in v1.33&#43;; use discovery.k8s.io/v1 EndpointSlice&#34;
15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   failed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   &lt;&lt; Captured StdOut/StdErr Output
15:54:38:</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5486)

<details><summary>context</summary>
<pre>15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;Sent: \&#34;echo $?\\n\&#34;&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:52:56.136292Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:52:56&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;[{1 stty cols 500 rows 500\r\n[root@testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx fedora]#  [#  # ]} {3 echo $?\r\n []}]&#34;,&#34;pos&#34;:&#34;login.go:253&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136833Z&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;read closing down: EOF&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136986Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:53:26&#34;}
15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137
15:54:38:   On failure, artifacts will be collected in /logs/artifacts/k8s-reporter/3/1_*
15:54:38:   STEP: Collecting Logs due to failure @ 12/11/26 15:53:26.138
15:54:38:   Skipping volume snapshot log collection</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] Expected success, but got an error:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A6461)

<details><summary>context</summary>
<pre>15:54:38:   Global test cleanup ended.
15:54:38:   &lt;&lt; Timeline
15:54:38:
15:54:38:   [FAILED] Expected success, but got an error:
15:54:38:       &lt;expect.TimeoutError&gt;:
15:54:38:       expect: timer expired after 30 seconds
15:54:38:       30000000000</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (1x / 20.00%)

<details>
<summary> container image pull failure (1x / 20.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)
<details>
<summary>all...</summary>

* _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A608)

<details><summary>context</summary>
<pre>13:59:44: [control-plane-check] kube-scheduler is healthy after 5.542116ms
13:59:44: [control-plane-check] kube-controller-manager is healthy after 7.393825ms
13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: [control-plane-check] kube-apiserver is healthy after 2.005802373s
13:59:45: I1211 13:59:45.844787    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A956)

<details><summary>context</summary>
<pre>14:01:18: Copying blob sha256:1b76f819aba9982e2015d841058c6d3924a53077badf8c17019fb3674e68cb24
14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)
14:01:35: &#43; rm -f /tmp/kubevirt.deploy.Sp7Z
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

### 2026-12-10 (2x / 22.22%)


#### external (2x / 100.00%)

<details>
<summary> container image pull failure (2x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)
<details>
<summary>all...</summary>

* _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>13:02:43: [control-plane-check] kube-scheduler is healthy after 4.843075ms
13:02:43: [control-plane-check] kube-controller-manager is healthy after 5.637387ms
13:02:43: I1210 13:02:43.457060    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:02:44: I1210 13:02:43.956397    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:02:44: I1210 13:02:44.457808    1928 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:02:44: [control-plane-check] kube-apiserver is healthy after 1.504898061s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1074)

<details><summary>context</summary>
<pre>13:05:48: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)
13:05:57: &#43; rm -f /tmp/kubevirt.deploy.Wk4K
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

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

<a id="per-error-category"></a>

## per error category [⬆](#top)


### needs-investigation (3x / 33.33%)

<details>
<summary> no error snippets (1x / 11.11%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:26 &#43;0000 UTC_:  _(no match in error message grep)_ [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:26 &#43;0000 UTC_: [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)




</details>

<hr/>
</details>
<details>
<summary> no initiating failure identified (1x / 11.11%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)
<details><summary>context</summary>
<pre>15:20:25: [control-plane-check] Checking kube-scheduler at https://127.0.0.1:10259/livez
15:20:28: [control-plane-check] kube-controller-manager is healthy after 2.511113699s
15:20:30: [control-plane-check] kube-scheduler is healthy after 4.500715211s
15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
15:20:32: [control-plane-check] kube-apiserver is healthy after 6.503832258s
15:20:32: I1211 10:20:32.221809    1616 kubeconfig.go:657] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists
15:20:32: I1211 10:20:32.225702    1616 kubeconfig.go:730] creating the ClusterRoleBinding for the kubeadm:cluster-admins Group by using super-admin.conf</pre>
</details>





</details>

<hr/>
</details>
<details>
<summary> no matching pattern (1x / 11.11%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)
<details><summary>context</summary>
<pre>15:36:15:
15:36:15:   Captured StdOut/StdErr Output &gt;&gt;
15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;Event(v1.ObjectReference{Kind:\&#34;VirtualMachineInstance\&#34;, Namespace:\&#34;kubevirt-test-default4\&#34;, Name:\&#34;testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\&#34;, UID:\&#34;fbd5ebd4-8675-460d-96ac-d6414526cf2f\&#34;, APIVersion:\&#34;kubevirt.io/v1\&#34;, ResourceVersion:\&#34;6566\&#34;, FieldPath:\&#34;\&#34;}): type: &#39;Normal&#39; reason: &#39;SuccessfulCreate&#39; Created virtual machine pod virt-launcher-testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx7zx2v&#34;,&#34;pos&#34;:&#34;watcher.go:150&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:46.514516Z&#34;}
15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}
15:36:15:   &lt;&lt; Captured StdOut/StdErr Output
15:36:15: ------------------------------
15:36:35: • [39.357 seconds]</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A791)

<details><summary>context</summary>
<pre>15:19:45: [control-plane-check] Checking kube-scheduler at https://127.0.0.1:10259/livez
15:19:47: [control-plane-check] kube-controller-manager is healthy after 2.506459698s
15:19:50: [control-plane-check] kube-scheduler is healthy after 4.575374955s
15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
15:19:51: [control-plane-check] kube-apiserver is healthy after 6.502908555s
15:19:51: I1211 10:19:51.962997    1618 kubeconfig.go:665] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists
15:19:51: I1211 10:19:51.966529    1618 kubeconfig.go:738] creating the ClusterRoleBinding for the kubeadm:cluster-admins Group by using super-admin.conf</pre>
</details>


</details>



</details>

<hr/>
</details>

### external (3x / 33.33%)

<details>
<summary> container image pull failure (3x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)
<details>
<summary>all...</summary>

* _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)
<details><summary>context</summary>
<pre>14:01:18: Copying blob sha256:013a87d40f12dde3f11fbbf7080072cd6f000ee8d8eef76af234d750b6f5d29f
14:01:18: Copying blob sha256:61ba4905db485e9476f3fc34bb9251faa1bc092e82007d6591a050ee94ea831f
14:01:18: Copying blob sha256:1b76f819aba9982e2015d841058c6d3924a53077badf8c17019fb3674e68cb24
14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)
14:01:35: &#43; rm -f /tmp/kubevirt.deploy.Sp7Z
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A608)

<details><summary>context</summary>
<pre>13:59:44: [control-plane-check] kube-scheduler is healthy after 5.542116ms
13:59:44: [control-plane-check] kube-controller-manager is healthy after 7.393825ms
13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: [control-plane-check] kube-apiserver is healthy after 2.005802373s
13:59:45: I1211 13:59:45.844787    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A956)

<details><summary>context</summary>
<pre>14:01:18: Copying blob sha256:1b76f819aba9982e2015d841058c6d3924a53077badf8c17019fb3674e68cb24
14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)
14:01:35: &#43; rm -f /tmp/kubevirt.deploy.Sp7Z
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)
<details>
<summary>all...</summary>

* _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)
<details><summary>context</summary>
<pre>13:05:48: Copying blob sha256:013a87d40f12dde3f11fbbf7080072cd6f000ee8d8eef76af234d750b6f5d29f
13:05:48: Copying blob sha256:2e71045c36d028769c03a044d0f22947b5dab98579029b682c6b2c66996dc043
13:05:48: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)
13:05:57: &#43; rm -f /tmp/kubevirt.deploy.Wk4K
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>13:02:43: [control-plane-check] kube-scheduler is healthy after 4.843075ms
13:02:43: [control-plane-check] kube-controller-manager is healthy after 5.637387ms
13:02:43: I1210 13:02:43.457060    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:02:44: I1210 13:02:43.956397    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:02:44: I1210 13:02:44.457808    1928 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:02:44: [control-plane-check] kube-apiserver is healthy after 1.504898061s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1074)

<details><summary>context</summary>
<pre>13:05:48: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)
13:05:57: &#43; rm -f /tmp/kubevirt.deploy.Wk4K
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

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
</details>

### pr-build (1x / 11.11%)

<details>
<summary> ginkgo test failure marker (1x / 11.11%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)
<details><summary>context</summary>
<pre>15:54:14:   Waiting for namespace kubevirt-test-privileged4 to be removed, this can take a while ...
15:54:14:   &lt;&lt; Captured StdOut/StdErr Output
15:54:14: ------------------------------
15:54:38: • [FAILED] [135.289 seconds]
15:54:38: [sig-network] MultiQueue VMI should boot fedora to the login prompt and report the correct number of queues [It] [test_id:4599] with default virtio interface [sig-network]
15:54:38: tests/network/multiqueue.go:69
15:54:38:</pre>
</details>



<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5116)

<details><summary>context</summary>
<pre>15:54:38:
15:54:38:   Captured StdOut/StdErr Output &gt;&gt;
15:54:38:   I1211 15:53:26.924365  403817 warnings.go:110] &#34;Warning: v1 Endpoints is deprecated in v1.33&#43;; use discovery.k8s.io/v1 EndpointSlice&#34;
15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   failed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   &lt;&lt; Captured StdOut/StdErr Output
15:54:38:</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5486)

<details><summary>context</summary>
<pre>15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;Sent: \&#34;echo $?\\n\&#34;&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:52:56.136292Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:52:56&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;[{1 stty cols 500 rows 500\r\n[root@testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx fedora]#  [#  # ]} {3 echo $?\r\n []}]&#34;,&#34;pos&#34;:&#34;login.go:253&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136833Z&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;read closing down: EOF&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136986Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:53:26&#34;}
15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137
15:54:38:   On failure, artifacts will be collected in /logs/artifacts/k8s-reporter/3/1_*
15:54:38:   STEP: Collecting Logs due to failure @ 12/11/26 15:53:26.138
15:54:38:   Skipping volume snapshot log collection</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] Expected success, but got an error:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A6461)

<details><summary>context</summary>
<pre>15:54:38:   Global test cleanup ended.
15:54:38:   &lt;&lt; Timeline
15:54:38:
15:54:38:   [FAILED] Expected success, but got an error:
15:54:38:       &lt;expect.TimeoutError&gt;:
15:54:38:       expect: timer expired after 30 seconds
15:54:38:       30000000000</pre>
</details>


</details>



</details>

<hr/>
</details>

### internal (2x / 22.22%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (2x / 22.22%) </summary>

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


### main (5x / 55.56%)


#### external (3x / 60.00%)

<details>
<summary> container image pull failure (3x / 60.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)
<details>
<summary>all...</summary>

* _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A608)

<details><summary>context</summary>
<pre>13:59:44: [control-plane-check] kube-scheduler is healthy after 5.542116ms
13:59:44: [control-plane-check] kube-controller-manager is healthy after 7.393825ms
13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: [control-plane-check] kube-apiserver is healthy after 2.005802373s
13:59:45: I1211 13:59:45.844787    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A956)

<details><summary>context</summary>
<pre>14:01:18: Copying blob sha256:1b76f819aba9982e2015d841058c6d3924a53077badf8c17019fb3674e68cb24
14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)
14:01:35: &#43; rm -f /tmp/kubevirt.deploy.Sp7Z
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>

**1x**: _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)
<details>
<summary>all...</summary>

* _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>13:02:43: [control-plane-check] kube-scheduler is healthy after 4.843075ms
13:02:43: [control-plane-check] kube-controller-manager is healthy after 5.637387ms
13:02:43: I1210 13:02:43.457060    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:02:44: I1210 13:02:43.956397    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:02:44: I1210 13:02:44.457808    1928 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:02:44: [control-plane-check] kube-apiserver is healthy after 1.504898061s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1074)

<details><summary>context</summary>
<pre>13:05:48: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)
13:05:57: &#43; rm -f /tmp/kubevirt.deploy.Wk4K
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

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

#### internal (2x / 40.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (2x / 40.00%) </summary>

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

### release-1.8 (3x / 33.33%)


#### needs-investigation (2x / 66.67%)

<details>
<summary> no error snippets (1x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:26 &#43;0000 UTC_:  _(no match in error message grep)_ [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:26 &#43;0000 UTC_: [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)




</details>

<hr/>
</details>
<details>
<summary> no matching pattern (1x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A791)

<details><summary>context</summary>
<pre>15:19:45: [control-plane-check] Checking kube-scheduler at https://127.0.0.1:10259/livez
15:19:47: [control-plane-check] kube-controller-manager is healthy after 2.506459698s
15:19:50: [control-plane-check] kube-scheduler is healthy after 4.575374955s
15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
15:19:51: [control-plane-check] kube-apiserver is healthy after 6.502908555s
15:19:51: I1211 10:19:51.962997    1618 kubeconfig.go:665] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists
15:19:51: I1211 10:19:51.966529    1618 kubeconfig.go:738] creating the ClusterRoleBinding for the kubeadm:cluster-admins Group by using super-admin.conf</pre>
</details>


</details>



</details>

<hr/>
</details>

#### pr-build (1x / 33.33%)

<details>
<summary> ginkgo test failure marker (1x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5116)

<details><summary>context</summary>
<pre>15:54:38:
15:54:38:   Captured StdOut/StdErr Output &gt;&gt;
15:54:38:   I1211 15:53:26.924365  403817 warnings.go:110] &#34;Warning: v1 Endpoints is deprecated in v1.33&#43;; use discovery.k8s.io/v1 EndpointSlice&#34;
15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   failed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   &lt;&lt; Captured StdOut/StdErr Output
15:54:38:</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5486)

<details><summary>context</summary>
<pre>15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;Sent: \&#34;echo $?\\n\&#34;&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:52:56.136292Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:52:56&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;[{1 stty cols 500 rows 500\r\n[root@testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx fedora]#  [#  # ]} {3 echo $?\r\n []}]&#34;,&#34;pos&#34;:&#34;login.go:253&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136833Z&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;read closing down: EOF&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136986Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:53:26&#34;}
15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137
15:54:38:   On failure, artifacts will be collected in /logs/artifacts/k8s-reporter/3/1_*
15:54:38:   STEP: Collecting Logs due to failure @ 12/11/26 15:53:26.138
15:54:38:   Skipping volume snapshot log collection</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] Expected success, but got an error:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A6461)

<details><summary>context</summary>
<pre>15:54:38:   Global test cleanup ended.
15:54:38:   &lt;&lt; Timeline
15:54:38:
15:54:38:   [FAILED] Expected success, but got an error:
15:54:38:       &lt;expect.TimeoutError&gt;:
15:54:38:       expect: timer expired after 30 seconds
15:54:38:       30000000000</pre>
</details>


</details>



</details>

<hr/>
</details>

### release-1.9 (1x / 11.11%)


#### needs-investigation (1x / 100.00%)

<details>
<summary> no initiating failure identified (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)




</details>

<hr/>
</details>

<a id="per-sig"></a>

## per SIG [⬆](#top)


### sig-compute (4x / 44.44%)


#### internal (1x / 25.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 25.00%) </summary>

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

#### needs-investigation (1x / 25.00%)

<details>
<summary> no error snippets (1x / 25.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:26 &#43;0000 UTC_:  _(no match in error message grep)_ [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:26 &#43;0000 UTC_: [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.34-windows2016-1.8/2131372565887717376)




</details>

<hr/>
</details>

#### external (2x / 50.00%)

<details>
<summary> container image pull failure (2x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)
<details>
<summary>all...</summary>

* _2026-12-11 13:58:47 &#43;0000 UTC_: <code>14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A954)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A608)

<details><summary>context</summary>
<pre>13:59:44: [control-plane-check] kube-scheduler is healthy after 5.542116ms
13:59:44: [control-plane-check] kube-controller-manager is healthy after 7.393825ms
13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding</pre>
</details>



* <strong>diagnostic</strong>: <code>13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A610)

<details><summary>context</summary>
<pre>13:59:44: I1211 13:59:44.342689    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:59:45: I1211 13:59:44.843625    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:44.843784    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: I1211 13:59:45.343006    1936 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:59:45: I1211 13:59:45.343212    1936 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:59:45: [control-plane-check] kube-apiserver is healthy after 2.005802373s
13:59:45: I1211 13:59:45.844787    1936 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19831/pull-kubevirt-e2e-k8s-1.37-sig-operator/2131388053250379776#1:build-log.txt%3A956)

<details><summary>context</summary>
<pre>14:01:18: Copying blob sha256:1b76f819aba9982e2015d841058c6d3924a53077badf8c17019fb3674e68cb24
14:01:35: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2612101712-f2500766bd: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2399653909/10&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/7a/7acc153a3938d4380759b1af2748b152e3994a37fa4cea5c47a539e4cb7143f6?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261211%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261211T140117Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=e9565a4516f123d7af5038ee0d7f99a6e581aa370909c3f2c299039c907a21cc&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796998577~hmac=b468d058fea8031f77acaa539458e414edfa72c73820d28a7c9e7f479e9cd3f7&#34;: EOF)
14:01:35: &#43; rm -f /tmp/kubevirt.deploy.Sp7Z
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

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

### sig-network (3x / 33.33%)


#### needs-investigation (1x / 33.33%)

<details>
<summary> no initiating failure identified (1x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:28 &#43;0000 UTC_: <code>15:20:31: I1211 10:20:31.714606    1616 request.go:1500] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20318/pull-kubevirt-e2e-k8s-1.34-sig-network-1.9/2131372460283531264#1:build-log.txt%3A782)




</details>

<hr/>
</details>

#### internal (1x / 33.33%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 33.33%) </summary>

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

#### pr-build (1x / 33.33%)

<details>
<summary> ginkgo test failure marker (1x / 33.33%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:34 &#43;0000 UTC_: <code>15:54:38: • [FAILED] [135.289 seconds]</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5110)


<details>
<summary>secondary evidence</summary>


* <strong>secondary</strong>: <code>15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5116)

<details><summary>context</summary>
<pre>15:54:38:
15:54:38:   Captured StdOut/StdErr Output &gt;&gt;
15:54:38:   I1211 15:53:26.924365  403817 warnings.go:110] &#34;Warning: v1 Endpoints is deprecated in v1.33&#43;; use discovery.k8s.io/v1 EndpointSlice&#34;
15:54:38:   failed to execute command [sh -c ip neigh show] on virt-launcher-testvmi-8t489-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx4hz2z, stdout: , stderr: , error: unable to upgrade connection: pod does not existfailed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   failed console vmi kubevirt-test-default3/testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx: expect: timer expired after 10 seconds
15:54:38:   &lt;&lt; Captured StdOut/StdErr Output
15:54:38:</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A5486)

<details><summary>context</summary>
<pre>15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;Sent: \&#34;echo $?\\n\&#34;&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:52:56.136292Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:52:56&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;[{1 stty cols 500 rows 500\r\n[root@testvmi-9558d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx fedora]#  [#  # ]} {3 echo $?\r\n []}]&#34;,&#34;pos&#34;:&#34;login.go:253&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136833Z&#34;}
15:54:38:   {&#34;component&#34;:&#34;tests&#34;,&#34;level&#34;:&#34;info&#34;,&#34;msg&#34;:&#34;read closing down: EOF&#34;,&#34;pos&#34;:&#34;stdlib.go:105&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:53:26.136986Z&#34;,&#34;ts&#34;:&#34;2026/12/11 15:53:26&#34;}
15:54:38:   [FAILED] in [It] - tests/network/multiqueue.go:64 @ 12/11/26 15:53:26.137
15:54:38:   On failure, artifacts will be collected in /logs/artifacts/k8s-reporter/3/1_*
15:54:38:   STEP: Collecting Logs due to failure @ 12/11/26 15:53:26.138
15:54:38:   Skipping volume snapshot log collection</pre>
</details>



* <strong>secondary</strong>: <code>15:54:38:   [FAILED] Expected success, but got an error:</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-network-1.8/2131372560951021568#1:build-log.txt%3A6461)

<details><summary>context</summary>
<pre>15:54:38:   Global test cleanup ended.
15:54:38:   &lt;&lt; Timeline
15:54:38:
15:54:38:   [FAILED] Expected success, but got an error:
15:54:38:       &lt;expect.TimeoutError&gt;:
15:54:38:       expect: timer expired after 30 seconds
15:54:38:       30000000000</pre>
</details>


</details>



</details>

<hr/>
</details>

### sig-storage (2x / 22.22%)


#### needs-investigation (1x / 50.00%)

<details>
<summary> no matching pattern (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)
<details>
<summary>all...</summary>

* _2026-12-11 13:01:44 &#43;0000 UTC_: <code>15:36:15:   {&#34;[namespace kubevirt-test-default4 name testvmi-qwh2r-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx kind VirtualMachineInstance uid fbd5ebd4-8675-460d-96ac-d6414526cf2f]&#34;:&#34;(MISSING)&#34;,&#34;component&#34;:&#34;portforward&#34;,&#34;level&#34;:&#34;error&#34;,&#34;msg&#34;:&#34;server error. command SyncVMI failed: \&#34;LibvirtError(Code=1, Domain=10, Message=&#39;internal error: process exited while connecting to monitor: 2026-12-11T15:35:50.434423Z qemu-kvm: -blockdev {\\\&#34;driver\\\&#34;:\\\&#34;file\\\&#34;,\\\&#34;filename\\\&#34;:\\\&#34;/var/run/kubevirt-private/vmi-disks/disk0/disk.img\\\&#34;,\\\&#34;node-name\\\&#34;:\\\&#34;libvirt-1-storage\\\&#34;,\\\&#34;read-only\\\&#34;:false,\\\&#34;discard\\\&#34;:\\\&#34;unmap\\\&#34;,\\\&#34;cache\\\&#34;:{\\\&#34;direct\\\&#34;:false,\\\&#34;no-flush\\\&#34;:false}}: Could not open &#39;/var/run/kubevirt-private/vmi-disks/disk0/disk.img&#39;: Permission denied&#39;)\&#34;&#34;,&#34;pos&#34;:&#34;watcher.go:157&#34;,&#34;reason&#34;:&#34;warning event received&#34;,&#34;timestamp&#34;:&#34;2026-12-11T15:35:50.479112Z&#34;}</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A5142)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20319/pull-kubevirt-e2e-k8s-1.33-sig-storage-1.8/2131372562528079872#1:build-log.txt%3A791)

<details><summary>context</summary>
<pre>15:19:45: [control-plane-check] Checking kube-scheduler at https://127.0.0.1:10259/livez
15:19:47: [control-plane-check] kube-controller-manager is healthy after 2.506459698s
15:19:50: [control-plane-check] kube-scheduler is healthy after 4.575374955s
15:19:51: I1211 10:19:51.457081    1618 request.go:1664] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
15:19:51: [control-plane-check] kube-apiserver is healthy after 6.502908555s
15:19:51: I1211 10:19:51.962997    1618 kubeconfig.go:665] ensuring that the ClusterRoleBinding for the kubeadm:cluster-admins Group exists
15:19:51: I1211 10:19:51.966529    1618 kubeconfig.go:738] creating the ClusterRoleBinding for the kubeadm:cluster-admins Group by using super-admin.conf</pre>
</details>


</details>



</details>

<hr/>
</details>

#### external (1x / 50.00%)

<details>
<summary> container image pull failure (1x / 50.00%) </summary>

<hr/>

**1x**: _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)
<details>
<summary>all...</summary>

* _2026-12-10 13:02:07 &#43;0000 UTC_: <code>13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1072)


<details>
<summary>secondary evidence</summary>


* <strong>diagnostic</strong>: <code>13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A624)

<details><summary>context</summary>
<pre>13:02:43: [control-plane-check] kube-scheduler is healthy after 4.843075ms
13:02:43: [control-plane-check] kube-controller-manager is healthy after 5.637387ms
13:02:43: I1210 13:02:43.457060    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: forbidden: User &#34;kubernetes-admin&#34; cannot get path &#34;/livez&#34;: rbac: RBAC: clusterrole.rbac.authorization.k8s.io &#34;cluster-admin&#34; not found
13:02:44: I1210 13:02:43.956339    1928 request.go:1502] &#34;Body was not decodable (unable to check for Status)&#34; err=&#34;couldn&#39;t get version/kind; json parse error: json: cannot unmarshal array into Go value of type struct { APIVersion string \&#34;json:\\\&#34;apiVersion,omitempty\\\&#34;\&#34;; Kind string \&#34;json:\\\&#34;kind,omitempty\\\&#34;\&#34; }&#34;
13:02:44: I1210 13:02:43.956397    1928 wait.go:283] kube-apiserver check failed at https://192.168.66.101:6443/livez: an error on the server (&#34;[&#43;]ping ok\n[&#43;]log ok\n[&#43;]loopback-serving-certificate ok\n[&#43;]etcd ok\n[&#43;]poststarthook/start-apiserver-admission-initializer ok\n[&#43;]poststarthook/generic-apiserver-start-informers ok\n[&#43;]poststarthook/priority-and-fairness-config-consumer ok\n[&#43;]poststarthook/priority-and-fairness-filter ok\n[&#43;]poststarthook/storage-object-count-tracker-hook ok\n[&#43;]poststarthook/start-apiextensions-informers ok\n[&#43;]poststarthook/start-apiextensions-controllers ok\n[&#43;]poststarthook/crd-informer-synced ok\n[&#43;]poststarthook/start-system-namespaces-controller ok\n[&#43;]poststarthook/peer-endpoint-reconciler-controller ok\n[&#43;]poststarthook/start-cluster-authentication-info-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-controller ok\n[&#43;]poststarthook/start-kube-apiserver-identity-lease-garbage-collector ok\n[&#43;]poststarthook/storage-readiness ok\n[&#43;]poststarthook/start-legacy-token-tracking-controller ok\n[&#43;]poststarthook/start-service-ip-repair-controllers ok\n[-]poststarthook/rbac/bootstrap-roles failed: reason withheld\n[&#43;]poststarthook/scheduling/bootstrap-system-priority-classes ok\n[&#43;]poststarthook/priority-and-fairness-config-producer ok\n[&#43;]poststarthook/bootstrap-controller ok\n[&#43;]poststarthook/start-kubernetes-service-cidr-controller ok\n[&#43;]poststarthook/aggregator-reload-proxy-client-cert ok\n[&#43;]poststarthook/start-kube-aggregator-informers ok\n[&#43;]poststarthook/apiservice-status-local-available-controller ok\n[&#43;]poststarthook/apiservice-status-remote-available-controller ok\n[&#43;]poststarthook/apiservice-registration-controller ok\n[&#43;]poststarthook/apiservice-discovery-controller ok\n[&#43;]poststarthook/kube-apiserver-autoregistration ok\n[&#43;]autoregister-completion ok\n[&#43;]poststarthook/apiservice-openapi-controller ok\n[&#43;]poststarthook/apiservice-openapiv3-controller ok\nlivez check failed&#34;) has prevented the request from succeeding
13:02:44: I1210 13:02:44.457808    1928 uploadconfig.go:109] [upload-config] Uploading the kubeadm ClusterConfiguration to a ConfigMap
13:02:44: [control-plane-check] kube-apiserver is healthy after 1.504898061s</pre>
</details>



* <strong>secondary</strong>: <code>make: *** [Makefile:202: cluster-sync] Error 125</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/19665/pull-kubevirt-e2e-k8s-1.37-sig-storage/2131009110651441152#1:build-log.txt%3A1074)

<details><summary>context</summary>
<pre>13:05:48: Copying blob sha256:5f85de36ee7e99bcdece377493a7a1e22ed3de53a594a882b7aaeddc6bb92d47
13:05:57: Error: unable to copy from source docker://quay.io/kubevirt/builder-cs10:2611241251-d915219750: copying system image from manifest list: writing blob: storing blob to file &#34;/var/tmp/container_images_storage2189905114/3&#34;: happened during read: unexpected EOF (while reconnecting: Get &#34;https://cdn01.quay.io/quayio-production-s3/sha256/2a/2a65a4bd230faff3025e902aae4d8ace9056a1805ff6d15e2a09c9ef95c76d15?X-Amz-Algorithm=AWS4-HMAC-SHA256&amp;X-Amz-Credential=AKIATAAF2YHTO35RHSCY%2F20261210%2Fus-east-1%2Fs3%2Faws4_request&amp;X-Amz-Date=20261210T130545Z&amp;X-Amz-Expires=600&amp;X-Amz-SignedHeaders=host&amp;X-Amz-Signature=21ce2aa1ffd97e887a73c0f86e0dc7dc8880276da31aabce7cb9712fafb7a262&amp;region=us-east-1&amp;namespace=kubevirt&amp;repo_name=builder-cs10&amp;akamai_signature=exp=1796908845~hmac=a7a6f234bd6fed0474cccc575fefe2d739efdd65e97a2c59beb45836c0ede2cd&#34;: EOF)
13:05:57: &#43; rm -f /tmp/kubevirt.deploy.Wk4K
make: *** [Makefile:202: cluster-sync] Error 125
&#43; ret=2
&#43; check_for_panics
&#43; set &#43;x</pre>
</details>


</details>



</details>

<hr/>
</details>

Last updated: 2026-12-16 15:14:04
