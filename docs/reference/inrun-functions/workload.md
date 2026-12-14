# Workload

Read a workload's pod spec as Kubernetes runs it: probes, its QoS class, the service account and its token, the Secrets, ConfigMaps and claims it reads, and where it may be scheduled. Works on a Pod, a PodTemplate, a CronJob or any workload with a pod template.

## Reference

| Function | Description |
|----------|-------------|
| [`automountsToken`](#automountstoken) | Reports whether the pod gets its service account's API token mounted. |
| [`containersWithoutProbe`](#containerswithoutprobe) | Returns the names of the containers without a probe of a kind: "readiness", "liveness" or "startup". |
| [`hasLivenessProbe`](#haslivenessprobe) | Reports whether every container that can have one has a liveness probe. |
| [`hasReadinessProbe`](#hasreadinessprobe) | Reports whether every container that can have one has a readiness probe: the app containers and native sidecars. |
| [`matchesNode`](#matchesnode) | Reports whether the node's labels satisfy the pod's nodeSelector and its required node affinity (any one of the nodeSelectorTerms; In, NotIn, Exists, DoesNotExist, Gt, Lt). |
| [`qosClass`](#qosclass) | Returns the QoS class Kubernetes gives the pod, which decides what is evicted first when a node runs short: "Guaranteed" when every container sets CPU and memory limits equal to its requests, "BestEffort" when none sets any request or limit, "Burstable" otherwise. |
| [`referencedConfigMaps`](#referencedconfigmaps) | Returns the ConfigMaps the pod reads: configMap and projected volumes, env configMapKeyRef and envFrom configMapRef, in every container. |
| [`referencedPVCs`](#referencedpvcs) | Returns the PersistentVolumeClaims the pod's volumes name. |
| [`referencedSecrets`](#referencedsecrets) | Returns the Secrets the pod reads: image pull secrets, secret and projected volumes, env secretKeyRef and envFrom secretRef, in every container. |
| [`serviceAccountName`](#serviceaccountname) | Returns the service account the pod runs as: "default" when none is named. |
| [`spreadsAcrossZones`](#spreadsacrosszones) | Reports whether the pod spreads its replicas over zones: a topology spread constraint or a pod anti-affinity term on topology.kubernetes.io/zone. |
| [`tolerates`](#tolerates) | Reports whether the pod tolerates every taint on the node that keeps pods off it (NoSchedule and NoExecute; PreferNoSchedule only steers). |
| [`untoleratedTaints`](#untoleratedtaints) | Returns the node's NoSchedule and NoExecute taints the pod doesn't tolerate, as key=value:effect. |

## Functions

### automountsToken

`automountsToken` reports whether the pod gets its service account's API token mounted. It does unless automountServiceAccountToken is false on the pod. (The ServiceAccount's own setting applies when the pod leaves it unset; pass the ServiceAccount to take it into account.)

```text
{{ automountsToken .api }}  → true
```

### containersWithoutProbe

`containersWithoutProbe` returns the names of the containers without a probe of a kind: "readiness", "liveness" or "startup". Only app containers and native sidecars are checked: other init containers can't have probes.

```text
{{ containersWithoutProbe .api "readiness" }}  → [log-shipper worker]
```

### hasLivenessProbe

`hasLivenessProbe` reports whether every container that can have one has a liveness probe.

```text
{{ hasLivenessProbe .api }}  → false
```

### hasReadinessProbe

`hasReadinessProbe` reports whether every container that can have one has a readiness probe: the app containers and native sidecars. Without one, a pod is counted ready, and sent traffic, as soon as its containers start.

```text
{{ hasReadinessProbe .api }}  → false
```

### matchesNode

`matchesNode` reports whether the node's labels satisfy the pod's nodeSelector and its required node affinity (any one of the nodeSelectorTerms; In, NotIn, Exists, DoesNotExist, Gt, Lt). Taints are separate: see tolerates.

```text
{{ matchesNode .api .node }}  → true
```

### qosClass

`qosClass` returns the QoS class Kubernetes gives the pod, which decides what is evicted first when a node runs short: "Guaranteed" when every container sets CPU and memory limits equal to its requests, "BestEffort" when none sets any request or limit, "Burstable" otherwise. A limit without a request counts as both, as Kubernetes defaults the request to it.

```text
{{ qosClass .api }}  → "Burstable"
{{ qosClass .debug }}  → "Guaranteed"
```

### referencedConfigMaps

`referencedConfigMaps` returns the ConfigMaps the pod reads: configMap and projected volumes, env configMapKeyRef and envFrom configMapRef, in every container.

```text
{{ referencedConfigMaps .api }}  → [api-config api-env]
```

### referencedPVCs

`referencedPVCs` returns the PersistentVolumeClaims the pod's volumes name. A StatefulSet's volumeClaimTemplates and ephemeral volumes create their claims, named after the pod, and aren't listed.

```text
{{ referencedPVCs .api }}  → [api-data]
```

### referencedSecrets

`referencedSecrets` returns the Secrets the pod reads: image pull secrets, secret and projected volumes, env secretKeyRef and envFrom secretRef, in every container.

```text
{{ referencedSecrets .api }}  → [registry-creds api-tls api-db]
```

### serviceAccountName

`serviceAccountName` returns the service account the pod runs as: "default" when none is named.

```text
{{ serviceAccountName .api }}  → "api"
{{ serviceAccountName .debug }}  → "default"
```

### spreadsAcrossZones

`spreadsAcrossZones` reports whether the pod spreads its replicas over zones: a topology spread constraint or a pod anti-affinity term on topology.kubernetes.io/zone.

```text
{{ spreadsAcrossZones .api }}  → true
```

### tolerates

`tolerates` reports whether the pod tolerates every taint on the node that keeps pods off it (NoSchedule and NoExecute; PreferNoSchedule only steers). A toleration with operator Exists and no key tolerates every taint; one with no effect matches every effect.

```text
{{ tolerates .api .node }}  → true
{{ tolerates .debug .node }}  → false
```

### untoleratedTaints

`untoleratedTaints` returns the node's NoSchedule and NoExecute taints the pod doesn't tolerate, as key=value:effect.

```text
{{ untoleratedTaints .debug .node }}  → [dedicated=payments:NoSchedule]
```
