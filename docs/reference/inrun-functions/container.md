# Container

Read the containers of a workload: a Pod, a PodTemplate, a CronJob, or anything with a pod template at spec.template (Deployment, StatefulSet, DaemonSet, ReplicaSet, Job). Functions that look at every container include init containers and native sidecars; pass the object through withoutInitContainers or withoutInitAndSidecars to leave them out. A container index counts spec.containers only.

Check a workload's resource requests and limits, container by container: whether every container sets them, and which containers don't, so a denial can name them.

## Reference

| Function | Description |
|----------|-------------|
| [`containerCount`](#containercount) | Returns the number of containers in the pod spec, init containers and native sidecars included. |
| [`containerEnv`](#containerenv) | Returns the value of a named environment variable from the container at the given index. |
| [`containerImage`](#containerimage) | Returns the container image at the given index. |
| [`containerPort`](#containerport) | Returns a containerPort number: by default the first port of the first container; an optional container index and port index choose another. |
| [`containerPortByName`](#containerportbyname) | Returns the port number for a named container port. |
| [`containerPorts`](#containerports) | Returns the containerPort numbers the container at index exposes. |
| [`containersWithoutRequestAndLimit`](#containerswithoutrequestandlimit) | Returns the names of the containers that lack a request or a limit for a named resource; CPU and memory when none is named. |
| [`containersWithoutResources`](#containerswithoutresources) | Returns the names of the containers that set no request or limit at all. |
| [`hasContainerPort`](#hascontainerport) | Reports whether the container exposes a specific port number. |
| [`hasRequestAndLimit`](#hasrequestandlimit) | Reports whether every container sets both a request and a limit for each named resource; CPU and memory when none is named. |
| [`hasResourceCPU`](#hasresourcecpu) | Reports whether every container sets a CPU request or limit. |
| [`hasResourceCPULimit`](#hasresourcecpulimit) | Reports whether every container sets a CPU limit. |
| [`hasResourceCPURequest`](#hasresourcecpurequest) | Reports whether every container sets a CPU request. |
| [`hasResourceMemory`](#hasresourcememory) | Reports whether every container sets a memory request or limit. |
| [`hasResourceMemoryLimit`](#hasresourcememorylimit) | Reports whether every container sets a memory limit. |
| [`hasResourceMemoryRequest`](#hasresourcememoryrequest) | Reports whether every container sets a memory request. |
| [`hasResources`](#hasresources) | Reports whether every container sets at least one request or limit. |
| [`withoutInitAndSidecars`](#withoutinitandsidecars) | Returns the object without any init containers, native sidecars included: only spec.containers remain. |
| [`withoutInitContainers`](#withoutinitcontainers) | Returns the object without the init containers that run to completion. |

## Functions

### containerCount

`containerCount` returns the number of containers in the pod spec, init containers and native sidecars included.

```text
{{ containerCount .deployment }}  → 2
{{ containerCount .api }}  → 4
```

### containerEnv

`containerEnv` returns the value of a named environment variable from the container at the given index.

```text
{{ containerEnv .deployment "APP_ENV" }}  → "production"
```

### containerImage

`containerImage` returns the container image at the given index.

```text
{{ containerImage .deployment }}    → "nginx:1.25"
{{ containerImage .deployment 1 }}  → "envoyproxy/envoy:v1.30"
```

### containerPort

`containerPort` returns a containerPort number: by default the first port of the first container; an optional container index and port index choose another. 0 when there is no such port.

```text
{{ containerPort .deployment }}  → 8080
```

### containerPortByName

`containerPortByName` returns the port number for a named container port. Returns 0 when not found.

```text
{{ containerPortByName .deployment 0 "metrics" }}  → 9090
```

### containerPorts

`containerPorts` returns the containerPort numbers the container at index exposes.

```text
{{ containerPorts .deployment 0 }}  → [8080 9090]
```

### containersWithoutRequestAndLimit

`containersWithoutRequestAndLimit` returns the names of the containers that lack a request or a limit for a named resource; CPU and memory when none is named. Empty when every container sets both.

```text
{{ containersWithoutRequestAndLimit .api }}  → [migrate log-shipper worker]
{{ containersWithoutRequestAndLimit .api "memory" }}  → [migrate worker]
```

### containersWithoutResources

`containersWithoutResources` returns the names of the containers that set no request or limit at all. Empty when every container sets one.

```text
{{ containersWithoutResources .api }}  → [migrate]
```

### hasContainerPort

`hasContainerPort` reports whether the container exposes a specific port number.

```text
{{ hasContainerPort .deployment 0 9090 }}  → true
```

### hasRequestAndLimit

`hasRequestAndLimit` reports whether every container sets both a request and a limit for each named resource; CPU and memory when none is named.

```text
{{ hasRequestAndLimit .api }}  → false
{{ hasRequestAndLimit (withoutInitAndSidecars .api) "memory" }}  → false
```

### hasResourceCPU

`hasResourceCPU` reports whether every container sets a CPU request or limit.

```text
{{ hasResourceCPU (withoutInitContainers .api) }}  → true
```

### hasResourceCPULimit

`hasResourceCPULimit` reports whether every container sets a CPU limit.

```text
{{ hasResourceCPULimit (withoutInitContainers .api) }}  → false
```

### hasResourceCPURequest

`hasResourceCPURequest` reports whether every container sets a CPU request. A CPU limit counts: Kubernetes sets the request to it when the request is unset.

```text
{{ hasResourceCPURequest (withoutInitContainers .api) }}  → true
```

### hasResourceMemory

`hasResourceMemory` reports whether every container sets a memory request or limit.

```text
{{ hasResourceMemory (withoutInitContainers .api) }}  → true
```

### hasResourceMemoryLimit

`hasResourceMemoryLimit` reports whether every container sets a memory limit.

```text
{{ hasResourceMemoryLimit (withoutInitContainers .api) }}  → false
```

### hasResourceMemoryRequest

`hasResourceMemoryRequest` reports whether every container sets a memory request. A memory limit counts, as for hasResourceCPURequest.

```text
{{ hasResourceMemoryRequest (withoutInitContainers .api) }}  → true
```

### hasResources

`hasResources` reports whether every container sets at least one request or limit. Init containers and native sidecars count; false when the object has no containers.

```text
{{ hasResources .api }}  → false
{{ hasResources (withoutInitContainers .api) }}  → true
```

### withoutInitAndSidecars

`withoutInitAndSidecars` returns the object without any init containers, native sidecars included: only spec.containers remain.

```text
{{ containerImages (withoutInitAndSidecars .api) }}  → [us-docker.pkg.dev/acme/release/api@sha256:0f2f4ddb docker.io/library/redis:latest]
```

### withoutInitContainers

`withoutInitContainers` returns the object without the init containers that run to completion. Native sidecars (init containers with restartPolicy Always) stay: they run next to the app's containers. Pass the result to any container function to leave init containers out.

```text
{{ containerImages (withoutInitContainers .api) }}  → [fluent/fluent-bit:3.1 us-docker.pkg.dev/acme/release/api@sha256:0f2f4ddb docker.io/library/redis:latest]
```
