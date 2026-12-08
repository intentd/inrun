# Changelog

Inrun follows [Semantic Versioning](https://semver.org/). Until `v1.0`, minor versions may contain breaking changes.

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
