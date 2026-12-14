# RBAC

Read Roles, ClusterRoles and their bindings for what they really grant: wildcards, the verbs and resources that lead to more access than they name (escalate, bind, impersonate, reading Secrets, exec into pods), and bindings to cluster-admin.

## Reference

| Function | Description |
|----------|-------------|
| [`bindsClusterAdmin`](#bindsclusteradmin) | Reports whether a RoleBinding or ClusterRoleBinding grants the cluster-admin ClusterRole. |
| [`rbacDangerousRules`](#rbacdangerousrules) | Returns the rules that grant more than they name: |
| [`rbacWildcards`](#rbacwildcards) | Returns the rules of a Role or ClusterRole that use "*" in verbs, resources or API groups, as "verbs on resources (groups)". |

## Functions

### bindsClusterAdmin

`bindsClusterAdmin` reports whether a RoleBinding or ClusterRoleBinding grants the cluster-admin ClusterRole. Through a RoleBinding it is full control of that namespace; through a ClusterRoleBinding, of the cluster.

```text
{{ bindsClusterAdmin .roleBinding }}  → true
```

### rbacDangerousRules

`rbacDangerousRules` returns the rules that grant more than they name:
- escalate, bind or impersonate (on anything);
- get, list or watch on secrets (list returns every Secret's data);
- create on pods/exec or pods/attach, get on nodes/proxy;
- create on serviceaccounts/token;
- any verb on any resource ("*" on "*").

```text
{{ rbacDangerousRules .role }}  → [get,list on secrets get on * (*) create on pods/exec]
```

### rbacWildcards

`rbacWildcards` returns the rules of a Role or ClusterRole that use "*" in verbs, resources or API groups, as "verbs on resources (groups)". A wildcard also grants whatever is added to the cluster later.

```text
{{ rbacWildcards .role }}  → [get on * (*)]
```
