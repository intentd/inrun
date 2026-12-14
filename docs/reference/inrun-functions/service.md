# Service

Read a Service (cluster IP, node port, load balancer IP and host) and its EndpointSlices, passed as one slice or a list: whether any endpoint is ready, and the endpoints as "ip:port".

What a Service's spec means: its type (ClusterIP when unset), every port and node port, the container port a targetPort reaches (by number or by a container port's name), whether it is headless, has a selector, selects a pod, and opens ports on every node.

## Reference

| Function | Description |
|----------|-------------|
| [`endpointsReady`](#endpointsready) | Reports whether an EndpointSlice (or a core/v1 Endpoints object) has at least one ready address. |
| [`hasEndpoints`](#hasendpoints) | Reports whether any endpoint in the EndpointSlices is ready. |
| [`hasNodePorts`](#hasnodeports) | Reports whether the Service opens a port on every node: a NodePort Service, or a LoadBalancer one unless allocateLoadBalancerNodePorts is false. |
| [`isNodePortInRange`](#isnodeportinrange) | Reports whether a port is in Kubernetes' default NodePort range, 30000-32767. |
| [`serviceClusterIP`](#serviceclusterip) | Returns `spec.clusterIP`. |
| [`serviceEndpointCount`](#serviceendpointcount) | Returns the number of endpoints (address and port pairs), ready or not. |
| [`serviceEndpoints`](#serviceendpoints) | Returns the ready endpoints as "ip:port", one per address and port. |
| [`serviceFirstEndpoint`](#servicefirstendpoint) | Returns the first ready endpoint as "ip:port"; "" when none is ready. |
| [`serviceHasSelector`](#servicehasselector) | Reports whether the Service selects pods. |
| [`serviceIsHeadless`](#serviceisheadless) | Reports whether the Service is headless (clusterIP None): DNS returns the pods' addresses and nothing load-balances. |
| [`serviceLoadBalancerHost`](#serviceloadbalancerhost) | Returns the hostname assigned by the load balancer (`status.loadBalancer.ingress[0].hostname`). |
| [`serviceLoadBalancerIP`](#serviceloadbalancerip) | Returns the external IP assigned by the load balancer (`status.loadBalancer.ingress[0].ip`). |
| [`serviceNodePort`](#servicenodeport) | Returns the `nodePort` of the first Service port. |
| [`serviceNodePorts`](#servicenodeports) | Returns the node port of every Service port that has one. |
| [`servicePort`](#serviceport) | Returns the port number of the Service port with the name, or of the first port when no name is given. |
| [`serviceSelectsPod`](#serviceselectspod) | Reports whether the Service's selector selects the pod: every selector label matches. |
| [`serviceTargetPort`](#servicetargetport) | Returns the container port a Service port sends traffic to on a pod: targetPort when it is a number, the pod's container port of that name when it is a name (pods may differ), and port when targetPort is unset. |
| [`serviceType`](#servicetype) | Returns the Service's type: "ClusterIP" when unset. |

## Functions

### endpointsReady

`endpointsReady` reports whether an EndpointSlice (or a core/v1 Endpoints object) has at least one ready address. Pass the Service's EndpointSlice, not the Service.

```text
{{ endpointsReady (index .endpointSlices 0) }}  → true
```

### hasEndpoints

`hasEndpoints` reports whether any endpoint in the EndpointSlices is ready.

```text
{{ hasEndpoints .endpointSlices }}
```

### hasNodePorts

`hasNodePorts` reports whether the Service opens a port on every node: a NodePort Service, or a LoadBalancer one unless allocateLoadBalancerNodePorts is false.

```text
{{ hasNodePorts .apiService }}  → true
```

### isNodePortInRange

`isNodePortInRange` reports whether a port is in Kubernetes' default NodePort range, 30000-32767. A cluster can change the range (the API server's --service-node-port-range).

```text
{{ isNodePortInRange 31080 }}  → true
{{ isNodePortInRange 8080 }}  → false
```

### serviceClusterIP

`serviceClusterIP` returns `spec.clusterIP`. Returns `""` before the IP is assigned or when the Service is absent.

```text
{{ serviceClusterIP .service }}  → "10.96.14.2"
```

### serviceEndpointCount

`serviceEndpointCount` returns the number of endpoints (address and port pairs), ready or not.

```text
{{ serviceEndpointCount .endpointSlices }}  → 3
```

### serviceEndpoints

`serviceEndpoints` returns the ready endpoints as "ip:port", one per address and port.

```text
{{ serviceEndpoints .endpointSlices }}  → [10.0.0.1:8080 10.0.0.2:8080]
```

### serviceFirstEndpoint

`serviceFirstEndpoint` returns the first ready endpoint as "ip:port"; "" when none is ready.

```text
{{ serviceFirstEndpoint .endpointSlices }}  → "10.0.0.1:8080"
```

### serviceHasSelector

`serviceHasSelector` reports whether the Service selects pods. Without a selector Kubernetes manages no endpoints for it: someone else has to (an ExternalName Service has none at all).

```text
{{ serviceHasSelector .apiService }}  → true
```

### serviceIsHeadless

`serviceIsHeadless` reports whether the Service is headless (clusterIP None): DNS returns the pods' addresses and nothing load-balances.

```text
{{ serviceIsHeadless .apiService }}  → false
```

### serviceLoadBalancerHost

`serviceLoadBalancerHost` returns the hostname assigned by the load balancer (`status.loadBalancer.ingress[0].hostname`). Cloud providers (AWS, GCP) typically assign a hostname rather than an IP.

```text
{{ serviceLoadBalancerHost .service }}  → "abc123.us-east-1.elb.amazonaws.com"
https://{{ serviceLoadBalancerHost .service }}
```

### serviceLoadBalancerIP

`serviceLoadBalancerIP` returns the external IP assigned by the load balancer (`status.loadBalancer.ingress[0].ip`). Returns `""` while provisioning — cloud LB provisioning typically takes 30–90 seconds.

```text
{{ serviceLoadBalancerIP .service }}  → "34.123.45.67"
```

### serviceNodePort

`serviceNodePort` returns the `nodePort` of the first Service port. Returns `0` before the port is assigned. A Service with several ports has a node port for each: see serviceNodePorts.

```text
{{ serviceNodePort .service }}  → 31234
```

### serviceNodePorts

`serviceNodePorts` returns the node port of every Service port that has one.

```text
{{ serviceNodePorts .apiService }}  → [31080 31090]
```

### servicePort

`servicePort` returns the port number of the Service port with the name, or of the first port when no name is given. 0 when there is none.

```text
{{ servicePort .apiService "metrics" }}  → 9090
```

### serviceSelectsPod

`serviceSelectsPod` reports whether the Service's selector selects the pod: every selector label matches. A Service selects only pods in its own namespace; when both name one, they must agree. The pod may be a workload: its pod template's labels are read.

```text
{{ serviceSelectsPod .apiService .api }}  → true
```

### serviceTargetPort

`serviceTargetPort` returns the container port a Service port sends traffic to on a pod: targetPort when it is a number, the pod's container port of that name when it is a name (pods may differ), and port when targetPort is unset. The Service port is the named one, or the first. 0 when the name matches no container port. The pod may be a workload: its pod template is read.

```text
{{ serviceTargetPort .apiService .api }}  → 8080
{{ serviceTargetPort .apiService .api "metrics" }}  → 9090
```

### serviceType

`serviceType` returns the Service's type: "ClusterIP" when unset.

```text
{{ serviceType .apiService }}  → "LoadBalancer"
{{ serviceType .service }}  → "ClusterIP"
```
