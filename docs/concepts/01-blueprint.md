# The Blueprint

A Blueprint is one YAML file that describes an operator: the kinds it gives operator behaviour to, and what each of their objects becomes. A kind can be your own CRD or one the cluster already has, such as a ConfigMap, a Secret or a Deployment. Inrun installs no CRDs of its own; in a cluster the Blueprint is a ConfigMap (`inrun generate configmap`), so the only CRDs in the API server are the ones you defined.

```yaml
apiVersion: inrun.dev/v1
kind: Blueprint
metadata:
  name: hello-website
  version: 0.1.0
spec:
  kinds:
    website:
      schema: ./manifests/crd.yaml
      operatorBox:
        reconcile:
          onCreate:
            deployments:
              - name: "{{ .metadata.name }}"
                image: "{{ .spec.image }}"
        emit:
          status:
            fields:
              - path: phase
                value: Running
```

An entry for a built-in kind names the kind and which of its objects are the Blueprint's: here a labelled ConfigMap in `team-a` owns a Deployment built from its data.

```yaml
spec:
  kinds:
    app:
      apiTypes:
        kind: ConfigMap
      labelSelector:
        acme.dev/app: "true"
      operatorBox:
        reconcile:
          onCreate:
            deployments:
              - name: "{{ .metadata.name }}"
                image: "{{ .data.image }}"
        runtime:
          allowedNamespaces:
            - team-a
```

## Top level

| Key | Holds |
| --- | --- |
| `metadata` | name, version, author, description, tags |
| `spec.kinds` | one entry per kind, keyed by a short name |
| `spec.imports` | Modules whose resources this Blueprint takes in |
| `spec.finalizers` | finalizers added to every object Inrun reconciles, besides Inrun's own |
| `imports` | other Blueprints and Stacks to merge in: from the registry, files or Helm |
| `functions` | your own template functions, beside the built-in ones |
| `presets` | named settings (resources, probes, autoscaling, PDBs…) templates can refer to |
| `security` | deletion and namespace protection, admission and conversion webhooks |
| `gateway` | the gateway's endpoint, API, tokens and clusters |
| `lifecycle` | maturity, compatibility and deprecation, for registry consumers |
| `policy` | what a Stack accepts from its imports (`policy.lifecycle.minMaturity`) |
| `publish` | what `inrun push` publishes to a registry |

## An entry

| Key | Holds |
| --- | --- |
| `schema` / `apiTypes` | the kind: a CRD manifest, or group, version, kind and plural (`apiTypes.location` makes it typed). For a built-in kind, `apiTypes.kind` alone |
| `labelSelector` | which objects of the kind are the Blueprint's. Required in practice for a built-in kind, so that only the labelled ConfigMaps (say) are reconciled and admitted |
| `operatorBox` | how the objects are reconciled, in five blocks (below) |
| `serve` | how callers reach it through the gateway |
| `admission` | validation, mutation and conversion rules |
| `migrate` | custom kinds: moving stored CRs to another CRD (`migrate.to`), scoped by `migrate.selection`; a field's move to a new path is `serve.fields[*].migrate.from` ([Migration](09-migration.md)) |
| `dependsOn` | entries that must be ready first |
| `labels`, `annotations` | set on the entry's objects |
| `enabled` | turn an entry off without deleting it |

The `operatorBox` blocks, in the order a reconcile meets them:

| Block | Decides |
| --- | --- |
| `observe` | what else triggers a reconcile: watched kinds, Kubernetes events, reads of other entries' objects |
| `preReconcile` | whether to reconcile now (`when` / `or` gates) |
| `runtime` | allowed and restricted namespaces (for a built-in kind, where its objects are the Blueprint's; elsewhere they are left alone), finalizers, deletion protection, worker autoscale, cleanup |
| `reconcile` | the reconciler (templates, hooks, a constructor or a remote endpoint) with `args`, `external`, `managedResources`, `prune`, `requeue`, and its workers, queue and resync |
| `emit` | status fields and events written back to the object |

## Templates and functions

Any string value can be a Go template over the object (`{{ .spec.image }}`, or `{{ .data.image }}` for a ConfigMap), the results of `reconcile.external` calls (`.external.<name>`), reads of other entries' objects, and runtime context (`.inrun.namespace`). Functions are what those templates can call: Kubernetes-aware helpers (pod readiness, job completion, HPA, quantities, cron, semver…) from [kel](https://github.com/intentd/kel), and your own from `functions:`. `inrun functions` lists and searches them.

## Validation

`inrun validate` checks a Blueprint block by block, in the order above, and prints the RBAC it needs with `--full`. The runtime and the gateway run the same validation at startup; a Blueprint that fails it never starts.

## Blueprints, Stacks and Modules

- A **Module** is a reusable set of resources with named inputs, which a Blueprint imports into an entry's reconciler.
- A **Stack** composes several Blueprints and Modules into one operator.
- `inrun push` and `inrun pull` move them through a [registry](08-registry.md).
