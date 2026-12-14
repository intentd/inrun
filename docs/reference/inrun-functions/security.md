# Security

Check a workload against the Pod Security Standards Kubernetes defines (privileged, baseline, restricted), and read the settings they look at: privileged containers, added capabilities, host namespaces, hostPath volumes, running as root. A container's securityContext overrides its pod's; init and ephemeral containers are checked too.

## Reference

| Function | Description |
|----------|-------------|
| [`addedCapabilities`](#addedcapabilities) | Returns the Linux capabilities the containers add, sorted, without duplicates or the CAP_ prefix. |
| [`hostPathVolumes`](#hostpathvolumes) | Returns the node paths the pod mounts through hostPath volumes. |
| [`isPrivileged`](#isprivileged) | Reports whether any container runs privileged. |
| [`mayRunAsRoot`](#mayrunasroot) | Reports whether any container may run as root: its effective runAsUser is 0, or nothing sets runAsNonRoot or a non-zero runAsUser, so the image's USER decides. |
| [`namespacePodSecurity`](#namespacepodsecurity) | Returns the Pod Security level a namespace sets for a mode: "enforce" (the default), "audit" or "warn", from its pod-security.kubernetes.io/&lt;mode&gt; label. |
| [`podSecurityLevel`](#podsecuritylevel) | Returns the strictest Pod Security Standards level the workload meets: "restricted", "baseline" or "privileged". |
| [`podSecurityViolations`](#podsecurityviolations) | Returns what keeps a workload from a Pod Security Standards level ("baseline" or "restricted"; restricted includes baseline), one entry per finding, naming the container when it is about one. |
| [`usesHostNamespaces`](#useshostnamespaces) | Reports whether the pod shares the node's network, PID or IPC namespace (hostNetwork, hostPID, hostIPC). |

## Functions

### addedCapabilities

`addedCapabilities` returns the Linux capabilities the containers add, sorted, without duplicates or the CAP_ prefix.

```text
{{ addedCapabilities .debug }}  → [NET_ADMIN SYS_TIME]
```

### hostPathVolumes

`hostPathVolumes` returns the node paths the pod mounts through hostPath volumes.

```text
{{ hostPathVolumes .debug }}  → [/]
```

### isPrivileged

`isPrivileged` reports whether any container runs privileged.

```text
{{ isPrivileged .debug }}  → true
```

### mayRunAsRoot

`mayRunAsRoot` reports whether any container may run as root: its effective runAsUser is 0, or nothing sets runAsNonRoot or a non-zero runAsUser, so the image's USER decides. The container's securityContext overrides the pod's.

```text
{{ mayRunAsRoot .api }}  → false
{{ mayRunAsRoot .debug }}  → true
```

### namespacePodSecurity

`namespacePodSecurity` returns the Pod Security level a namespace sets for a mode: "enforce" (the default), "audit" or "warn", from its pod-security.kubernetes.io/&lt;mode&gt; label. "" when unset: the cluster's default applies, privileged unless the admission configuration says otherwise.

```text
{{ namespacePodSecurity .ns }}  → "baseline"
{{ namespacePodSecurity .ns "warn" }}  → "restricted"
```

### podSecurityLevel

`podSecurityLevel` returns the strictest Pod Security Standards level the workload meets: "restricted", "baseline" or "privileged".

```text
{{ podSecurityLevel .api }}  → "baseline"
{{ podSecurityLevel .debug }}  → "privileged"
```

### podSecurityViolations

`podSecurityViolations` returns what keeps a workload from a Pod Security Standards level ("baseline" or "restricted"; restricted includes baseline), one entry per finding, naming the container when it is about one. Empty when the workload meets the level; an error for an unknown level.

```text
{{ podSecurityViolations .debug "baseline" }}  → [hostNetwork volume root: hostPath container shell: privileged container shell: capability NET_ADMIN container shell: capability SYS_TIME]
```

### usesHostNamespaces

`usesHostNamespaces` reports whether the pod shares the node's network, PID or IPC namespace (hostNetwork, hostPID, hostIPC).

```text
{{ usesHostNamespaces .debug }}  → true
```
