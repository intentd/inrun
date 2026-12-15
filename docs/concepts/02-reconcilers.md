# Reconcilers

A reconciler decides what an object should become: a custom resource, or a built-in object the Blueprint owns, such as a labelled ConfigMap. Everything else (watching, queueing, retries, applying, pruning, status, events, deletion) belongs to the runtime. Every reconciler takes the same **Request** and returns the same **Result**, so a kind can change how it is reconciled without changing its API.

## The contract

**In:** the object (`req.Object`), its rendered `reconcile.args` (`req.Args()`), and whether it is being deleted (`req.Finalizing()`).

**Out:** a Result. The reconciler only declares; the runtime does every write.

| Field | What the runtime does with it |
| --- | --- |
| `status` | Merged into the object's status, after `emit.status` fields (the Result wins) |
| `resources` | Applied with server-side apply, field manager `inrun-reconciler`; full objects or intent form (`{"type": "deployment", "fields": {...}}`). Each kind must be listed in `reconcile.managedResources`. Objects in the owner's namespace get it as their owner |
| `labels`, `annotations` | Set on the object itself; a key dropped from a later Result is removed. `inrun.dev/` keys are reserved |
| `self` | Fields set on the object itself, as a partial object (`{"spec": {"replicas": 0}}`), in the same server-side apply as `labels` and `annotations`. A field dropped from a later Result is released, and removed when no other manager sets it. `apiVersion`, `kind`, `metadata` and `status` are not allowed. Declaratively: `reconcile.onReconcile.self` |
| `requeue` / `requeueAfter` | Reconcile again after a delay (only after a successful reconcile; failures use retry backoff) |
| `cleanup` | Delete the object after a grace period; returning no `cleanup` withdraws a pending one |

A failed reconcile returns an error: the runtime records a `ReconcileError`
event and retries with backoff.

## Four kinds

| Kind | Blueprint | You write |
| --- | --- | --- |
| **declarative** | templates under `reconcile.onCreate` / `onReconcile` | nothing: the templates are the reconciler |
| **hooks** | `reconcile.hooks` (location, function) | Go hooks next to the templates, for what YAML does not cover |
| **constructor** | `reconcile.default: false`, `reconcile.constructor` | a full Go `Reconciler` |
| **remote** | `reconcile.default: false`, `reconcile.remote.endpoint` | an HTTP endpoint, in any language |

Hooks and constructors are compiled into your own `inrun` build
(`inrun generate registry`, then build); declarative and remote run on the
stock binary. `/blueprint` and the console show each entry's reconciler.

### Remote

Inrun POSTs, once per reconcile:

```json
{ "key": "default/my-webapp",
  "apiVersion": "demo.inrun.dev/v1alpha1", "kind": "WebApp",
  "object": { ... },
  "args": { "image": "nginx:latest" } }
```

plus `target` when the object came through a serve target, `children` when `request.children` is set, and `finalizing: true` while the object is being deleted. `request.object.exclude` strips paths from `object`. The reply is the Result as JSON with `"result": "ok"`, or `"result": "error"` and an `"error"` message. `auth` sends a token from a Secret; `timeout` caps the call.

## Shaping the input

- **`reconcile.args`** map the object's fields into the reconciler's own names, with templates (`image: "{{ .spec.image }}"`). A reconciler can read only `args` and never parse the object.
- **`reconcile.external`** calls run before the reconciler (HTTP, Prometheus, Postgres, Redis and more); their results are `.external.<name>.*` in `args` and templates.

## Changing the object itself

A reconciler writes children; `self` is how it changes the object it reconciles. In templates, `onReconcile.self` is a partial object whose values are templates, resolved to their native type and applied on every reconcile (the block's `when`/`or` gate it).

Here a selected Deployment sleeps at weekends and wakes to the count its chart recorded:

```yaml
onReconcile:
  self:
    spec:
      replicas: '{{ if weekend }}0{{ else }}{{ index .metadata.annotations "example.io/replicas" }}{{ end }}'
```

A hook or remote reconciler returns the same as the Result's `self`; a hook's top-level keys win over the templates'.

## Writes are fenced

The runtime applies only kinds listed in `reconcile.managedResources`, and
the RBAC it runs with is generated from the Blueprint (`inrun generate rbac`).
A reconciler cannot write anything the Blueprint did not declare.

## Per serve target

A CRD served through the gateway can have serve targets, and each target can
carry its own `reconcile` block: templates on one, a remote reconciler or a
constructor on another, each with its own `managedResources`. The caller picks
the target with the intent; the CRD stays one API.
