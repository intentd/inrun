# Selector

Evaluate label selectors as Kubernetes does: matchLabels and matchExpressions (In, NotIn, Exists, DoesNotExist), the shape Deployments, StatefulSets, PodDisruptionBudgets, NetworkPolicies and topology spread use. An empty selector selects everything; a missing one selects nothing.

## Reference

| Function | Description |
|----------|-------------|
| [`selectedNames`](#selectednames) | Returns the names of the objects a label selector selects, in order (see selectorMatches). |
| [`selectorMatches`](#selectormatches) | Reports whether a label selector selects obj. |
| [`selectorMatchesTemplate`](#selectormatchestemplate) | Reports whether a workload's spec.selector selects its own pod template's labels. |

## Functions

### selectedNames

`selectedNames` returns the names of the objects a label selector selects, in order (see selectorMatches).

```text
{{ selectedNames (map "matchLabels" (map "app" "web")) .pods }}  → [web-0 web-1 web-2]
```

### selectorMatches

`selectorMatches` reports whether a label selector selects obj. The selector is a LabelSelector (matchLabels, matchExpressions) or a plain map of labels, as a Service's selector is. An empty selector selects every object; a missing (nil) one selects none. obj's labels are its pod template's for a workload, its own otherwise.

```text
{{ selectorMatches .pdb.spec.selector .api }}  → true
{{ selectorMatches (map "matchExpressions" (list (map "key" "app" "operator" "NotIn" "values" (list "api")))) .api }}  → false
```

### selectorMatchesTemplate

`selectorMatchesTemplate` reports whether a workload's spec.selector selects its own pod template's labels. The API server rejects a Deployment whose selector doesn't; a manifest can be checked before it is applied.

```text
{{ selectorMatchesTemplate .api }}  → true
```
