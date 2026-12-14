# Gateway API

Read Gateway API routes (HTTPRoute, GRPCRoute, TLSRoute, …). A route reports its conditions per parent Gateway in status.parents, not in status.conditions, so the standard condition functions don't see them.

## Reference

| Function | Description |
|----------|-------------|
| [`routeAccepted`](#routeaccepted) | Reports whether every parent the route names has accepted it (Accepted True) and resolved its backends (ResolvedRefs not False). |
| [`routeParentsNotAccepted`](#routeparentsnotaccepted) | Returns the parents, as [namespace/]name[/section], that haven't accepted the route or can't resolve its backends, including parents that haven't reported at all. |

## Functions

### routeAccepted

`routeAccepted` reports whether every parent the route names has accepted it (Accepted True) and resolved its backends (ResolvedRefs not False). A parent that hasn't reported yet counts as not accepted.

```text
{{ routeAccepted .route }}  → false
```

### routeParentsNotAccepted

`routeParentsNotAccepted` returns the parents, as [namespace/]name[/section], that haven't accepted the route or can't resolve its backends, including parents that haven't reported at all.

```text
{{ routeParentsNotAccepted .route }}  → [internal]
```
