# NetworkPolicy

Read a NetworkPolicy as the cluster applies it: the directions it covers when policyTypes is left out, and whether it denies all traffic in a direction to every pod in its namespace.

## Reference

| Function | Description |
|----------|-------------|
| [`isDefaultDeny`](#isdefaultdeny) | Reports whether the policy denies all traffic to every pod in its namespace in a direction, "Ingress" or "Egress": its podSelector is empty, it covers the direction, and it has no rules for it. |
| [`networkPolicyTypes`](#networkpolicytypes) | Returns the directions the policy covers. |

## Functions

### isDefaultDeny

`isDefaultDeny` reports whether the policy denies all traffic to every pod in its namespace in a direction, "Ingress" or "Egress": its podSelector is empty, it covers the direction, and it has no rules for it. An empty rule list denies all; a list with one empty rule ([{}]) allows all. With no direction, every direction the policy covers must be denied.

```text
{{ isDefaultDeny .denyAll }}  → true
{{ isDefaultDeny .allowApi "Ingress" }}  → false
```

### networkPolicyTypes

`networkPolicyTypes` returns the directions the policy covers. When policyTypes is unset, Kubernetes infers it: Ingress always, Egress only when the policy has egress rules. A policy written for egress alone without policyTypes also isolates ingress.

```text
{{ networkPolicyTypes .allowApi }}  → [Ingress Egress]
{{ networkPolicyTypes .ingressOnly }}  → [Ingress]
```
