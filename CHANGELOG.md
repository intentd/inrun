# Changelog

Inrun follows [Semantic Versioning](https://semver.org/). Until `v1.0`, minor versions may contain breaking changes.

## v0.2.1

Inrun runs on jig v0.2.1 , kel v0.2.2 and tools 0c7b075.

### Added

- `operatorBox.reconcile.enabled: false` declares a kind for the gateway alone: admission, serve, migrate and deletion protection, with no informer, queue or worker. `gateway.standalone: true` turns reconcile off for every kind. `inrun validate` refuses the fields that need reconcile on such a kind, and prints `reconcile: off` with the reason.
- A reconcile can change the object it reconciles, not only its labels and annotations: `onReconcile.self` is a partial object of templates (`spec.replicas: '{{ if weekend }}0{{ else }}2{{ end }}'`), resolved to native types and applied with server-side apply on every reconcile. Hooks and remote reconcilers return the same as the Result's `self`. `apiVersion`, `kind`, `metadata` and `status` are refused, and `self` is allowed in `onReconcile` only.
- Deletion protection covers every kind in `spec.kinds`, built-in or custom. Each built-in kind gets its own webhook, narrowed to its namespaces and `labelSelector`.
- The schema lists the allowed values of every field with a fixed set, so editors complete and check them.
- E2E files get jig v0.2.1: `kubectl.delete` takes `exitCode`, the output assertions and `dryRun`, and Helm `values` take templates and CEL.

### Changed

- `protectSchema` is `protectCRD` again, and only for custom kinds: it guards deleting the CRD object, which a built-in kind doesn't have.
- `inrun validate` checks every field with a fixed set of values, and refuses a value outside it, naming its path. Some were unchecked before, such as a validation rule's `action`, a queue's `type` and every `failurePolicy`.
- The runtime's role on a kind it reconciles is what it does to that kind: get, list, watch, update and patch. It gets `delete` only when the kind can be cleaned up (`runtime.cleanup`, or a hooks, constructor or remote reconciler), never `create`, and the `/status` rule only when it writes status (not for built-in kinds or `ignoreStatusPatch`).

### Fixed

- Deletion protection skipped the core kinds (Secret, Namespace, Service, ConfigMap).
- `security.deletionProtection.failurePolicy` was ignored: the webhook always used `Fail`.
- A reconciled Deployment was reconciled again and again: the runtime's own health and metrics annotations bump a Deployment's generation, so the informer took Inrun's write for a change. Updates that only touch those annotations no longer enqueue.
- The runtime wrote its conditions and `observedGeneration` into a reconciled built-in object's status, such as a Deployment's, where the object's own controller overwrites them. A built-in kind's status is now left to its controller.
- The runtime added `inrun.dev/deletion-protection` to every object of a built-in kind it reconciled, so an object its owner left unprotected (a chart's Deployment) could no longer be deleted or pruned. A built-in object's protection is now its owner's label, which the runtime neither adds nor removes.
- Gateway replicas starting together raced to create the webhook TLS Secret, and the loser exited with `already exists`. They now take turns under a Lease, `inrun-gateway-tls`: the first creates the Secret and the others use it.
- The runtime wrote its metrics and health annotations onto every built-in object it reconciled, rewriting objects a chart or Argo CD owns on every pass. They now go on custom kinds' objects only.

## v0.2.0

Inrun runs on jig v0.2.0, KOME v0.2.0, KEL v0.2.1 and tools 8be95ae.

### Breaking

- Comparisons are typed: `max: 10` is a number and `equals: true` a bool; numbers compare as numbers. `in`, `notIn`, `between` and `notBetween` take lists, not comma strings.
- `${ }` CEL sees what templates see: the CR is `object` and the Blueprint's functions are callable by name.
- Names say kind, not CRD, since an entry covers any kind: `spec.crds` → `spec.kinds`; `crdFile` → `schema` and `crFiles` → `objects` (entries, children, migrate); in simulate and e2e specs `crd`, `crdFiles`, `cr`, `crFiles` → `schema`, `schemas`, `object`, `objects`; simulate `expect.crds` → `expect.kinds`; e2e `after: cr-applied`/`cr-deleted` → `object-applied`/`object-deleted`; `protectCRs`/`protectCRD` → `protectObjects`/`protectSchema`; observe cross `crd` → `kind`; serve mode `cr` → `object`. `manageCRD` and `crossAccess` stay.
- Flags follow: `--cr` → `--object`, `--crd` → `--kind` (`-c` → `-k` on `validate template`), `--apply-cr` → `--apply-object`.

### Added

- `empty` and `notEmpty` conditions, for every shape: absent, null, `""`, `[]`, `{}`.
- Built-in kinds are scoped: `labelSelector`, `allowedNamespaces` and `restrictedNamespaces` decide which objects the webhook sees, and `inrun gate` reports objects out of scope.
- Every admission webhook answers the e2e readiness probe, namespace protection included.
- A validation rule's `link` needs no `serve` block: it is the name the violation reports, such as `spec.template.spec.containers`.
- `inrun validate` checks what each validation and mutation rule reads or writes: unknown functions in template and CEL fields, conditions, messages and values, and paths the kind doesn't have.

### Fixed

- CEL validation rules ran as plain text: only `{{ }}` counted as an expression.
- `inrun e2e` no longer requires `spec.schema` beside `spec.blueprint`.
- `inrun simulate` starts with the namespaces every API server holds (`default`, `kube-system`, `kube-public`, `kube-node-lease`), so a Blueprint that applies one matches envtest.

## v0.1.1

jig, KOME and tools leave Inrun: Inrun runs on [tools](https://github.com/intentd/tools), migrates through [KOME](https://github.com/intentd/kome) v0.1.0 and runs its end-to-end tests through [jig](https://github.com/intentd/jig) v0.1.0.

### Breaking

- E2E files are written as jig: `cluster`, `services`, `data`, `steps` and `checks` inside `spec`. `environment`, `prepare` and `expect` are refused by name, and `spec.custom` is removed: a test without a Blueprint is plain Kubernetes.
- `inrun e2e --cluster` and `inrun push --cluster` are now `--context`.
- Migrations: `migrate.from` and `migrate.to` take `crdFile` and `crFiles`, `transitional` takes a declared `crdFile`, `carryStatus` is now `copyStatus`, and `migrate.from` is a spec path.
- Go packages: `pkg/kubeclient` is `pkg/runtime/kubeclient`, `pkg/migrate` is `pkg/tools/migrate`, and the general-purpose packages (kubeclient and kubefake, conditions, the resolver, schemagen, cluster access) are in `github.com/intentd/tools`.

### Added

- `inrun migrate rehearse` and `inrun migrate transitional`; `inrun validate` runs KOME's checks on migrations.
- `inrun e2e` runs a plain `jig.yaml`; `--keep` leaves everything as the run left it.
- Images under test: `setup.images` are built, loaded into kind with `--load-images`, and deployed as a Deployment and a Service.
- `inrun e2e` waits for the admission webhooks before applying the CR.

### Changed

- The gateway no longer prunes during migrations.

## v0.1.0

Orkestra becomes Inrun, and versions start again at `v0.1.0`.

Everything Orkestra named is renamed: the CLI is `inrun`, the API group, labels, annotations and finalizers are `inrun.dev`, and Katalog, Komposer and Motif are Blueprint, Stack and Module. Resources created by Orkestra are not adopted.

Orkestra's history is on the `archive` branch and the `orkestra-v0.7.18` tag.
