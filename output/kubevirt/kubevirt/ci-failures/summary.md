





<a id="top"></a>

# CI failures for kubevirt/kubevirt

- [per day](#per-day)
- [per error category](#per-error-category)
- [per branch](#per-branch)
- [per SIG](#per-sig)


<a id="per-day"></a>

## per day [⬆](#top)


### 2026-12-14 (1x / 100.00%)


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

<a id="per-error-category"></a>

## per error category [⬆](#top)


### internal (1x / 100.00%)

<details>
<summary> VM SSH connection timeout during cluster provisioning (1x / 100.00%) </summary>

<hr/>

**1x**: _2026-12-14 08:19:41 &#43;0000 UTC_: <code>08:30:19: could not establish a connection to the node after a generous timeout: ssh.sh echo VM is up failed</code> [build-log](https://prow.ci.kubevirt.io/view/gs/kubevirt-prow/pr-logs/pull/kubevirt_kubevirt/20222/pull-kubevirt-e2e-k8s-1.37-sig-compute-migrations/2132389915000836096#1:build-log.txt%3A898)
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



</details>

<hr/>
</details>

<a id="per-branch"></a>

## per branch [⬆](#top)


### main (1x / 100.00%)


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

<a id="per-sig"></a>

## per SIG [⬆](#top)


### sig-compute (1x / 100.00%)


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

Last updated: 2026-12-20 12:08:52
