<div align="center">
  <img src="./docs/assets/inrun-wordmark.svg" alt="Inrun" height="64" />

  <p><strong>Operator capabilities for any Kubernetes kind, built-in or yours.</strong></p>

  <p>
    <a href="https://inrun.dev">Website</a> ·
    <a href="https://inrun.dev/docs/">Docs</a> ·
    <a href="https://inrun.dev/docs/getting-started/">Get started</a> ·
    <a href="https://inrun.dev/docs/concepts/">Concepts</a>
  </p>

  <p>
    <a href="https://github.com/intentd/inrun/actions/workflows/checks.yml"><img src="https://github.com/intentd/inrun/actions/workflows/checks.yml/badge.svg" alt="Checks" /></a>
    <a href="https://github.com/intentd/inrun/releases"><img src="https://img.shields.io/github/v/release/intentd/inrun" alt="Release" /></a>
    <img src="https://img.shields.io/badge/Go-1.27+-00ADD8.svg" alt="Go 1.27+" />
    <img src="https://img.shields.io/badge/Kubernetes-1.37-326CE5.svg" alt="Kubernetes 1.37" />
    <img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License" />
  </p>
</div>

An operator gives a kind behaviour: when an object appears or changes, the right things happen, and an object that is wrong never gets in. Kubernetes gives that to its own kinds. Writing it for anything else means a purpose-built controller, Kubernetes expertise, and maintenance for as long as it runs.

Inrun gives it to any kind, without writing a controller. Built-in or custom: a ConfigMap can own a Deployment, a Secret can own a custom resource, a Deployment can be checked before it is admitted. You declare what should happen; Inrun runs the informers, queues, retries, leader election, server-side apply, owner references, finalizers, status, events, cleanup and metrics.

## An example

A team describes an app in a ConfigMap. No CRD to install or version:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: payments
  namespace: team-a
  labels:
    inrun.dev/app: "true"
data:
  image: registry.example.com/payments:1.4.2
  replicas: "2"
```

The Blueprint says which ConfigMaps count, what each one owns, and what a valid one looks like:

```yaml
spec:
  crds:
    app:
      apiTypes:
        kind: ConfigMap
      labelSelector:
        inrun.dev/app: "true"
      admission:
        validation:
          rules:
            - field: data.image
              exists: true
              action: deny
              message: "an app needs data.image"
      operatorBox:
        reconcile:
          onCreate:
            deployments:
              - name: "{{ .metadata.name }}"
                image: "{{ .data.image }}"
                replicas: "{{ default .data.replicas 1 }}"
                reconcile: true
        runtime:
          allowedNamespaces:
            - team-a
```

Apply the ConfigMap and its Deployment follows, owned by it: change the image and the Deployment rolls, delete the ConfigMap and the Deployment goes with it. A ConfigMap without `data.image` is refused by `kubectl apply`. ConfigMaps without the label, or in other namespaces, are left alone.

## Any kind, any logic

What gets the behaviour:

- **Built-in kinds:** ConfigMaps, Secrets, Deployments, any kind the cluster already serves, scoped by label and namespace.
- **Custom kinds:** your own CRD, or one Inrun generates from the Blueprint.

Every kind gets the same operator capabilities:

- **Reconcile:** owned resources, status, requeues and cleanup.
- **Admission:** validate and mutate objects before they are stored, with [KEL](https://github.com/intentd/kel)'s Kubernetes functions (pod security, images, resources, selectors and more).
- **Protection:** deletion and namespace protection for what you declare.

Where the decision comes from:

- **Declarative:** a Blueprint, as above. No code.
- **Remote:** any HTTP service, in any language, returns what should exist.
- **Existing service:** an API that knows nothing about Inrun reconciles as it is. Inrun calls it once per reconcile and maps its answer into status.
- **Typed:** Go hooks, a full reconciler, or an unchanged controller-runtime `Reconcile`.

All four take the same request and return the same result: status, resources, labels and annotations, a requeue, or a cleanup.

## What comes with it

- **Operators as data.** A Blueprint is the operator. It's versioned and published to an OCI registry, carrying its own simulate and e2e results and the tests that produced them. `inrun inspect` shows them before you install anything; `inrun e2e` runs them again on a kind cluster it brings and tears down, so checking the claim needs nothing but Docker. See [examples/registry](examples/registry/).
- **Intents in, views out.** Callers can skip the Kubernetes API: they send an intent, a small payload in their own words, through the gateway, and get back a view of the result. The custom resource stays an internal detail. See [examples/intent](examples/intent/).
- **Schema changes under live objects.** When a field moves, `migrate.from` brings stored resources to the new shape with the same mapping the gateway applies; when the CRD itself changes (a new kind, group or scope), `migrate.to` moves them to it. See [examples/migration](examples/migration/).
- **Kubernetes as a backend.** A reconciler doesn't have to create anything: the object can be a durable state machine, cleaned up when it's done. See [examples/reconcilers/remote/existing-service-ids](examples/reconcilers/remote/existing-service-ids/).

## Install

```bash
brew install intentd/tap/inrun intentd/tap/inrun-console
# or
curl -sSL https://get.inrun.dev | bash
```

In a cluster, the chart runs the runtime, the gateway and the console:

```bash
helm upgrade --install inrun oci://ghcr.io/intentd/charts/inrun \
  --namespace inrun-system --create-namespace
```

## Try it

Two commands to your first operator:

```bash
inrun init     # a hello-website operator in the current directory
inrun          # run it on your current cluster; the console opens on :8081
```

No cluster? Add `--dev` to create a temporary kind cluster (needs Docker). Or check it without one, in memory:

```bash
inrun simulate
```

Or start from a published pattern:

```bash
inrun inspect postgres:v0.1.0                   # version, description, test results
inrun postgres:v0.1.0  --apply-cr --dev         # run it - all batteries included
```

`postgres:v0.1.0` is short for `ghcr.io/intentd/registry/patterns/blueprints/postgres:v0.1.0`. Patterns can live in any OCI registry: set `INRUN_REGISTRY` to use your own. The published ones are built from [inrun-registry](https://github.com/intentd/inrun-registry).

## Examples

Examples come in packs. Copy one into a new project with `inrun init --pack`:

```bash
inrun init --pack declarative   # Start here: operators declared in a Blueprint, no code
inrun init --pack remote        # A reconciler in any language, called over HTTP, including an existing service
inrun init --pack typed         # Go: hooks, a constructor, and a controller-runtime drop-in
inrun init --pack intent        # Intent in through the gateway, view out
inrun init --pack migration     # Change the CRD under live CRs: move fields, or move CRs to another CRD
inrun init --pack registry      # Share operators as patterns: consume one, publish your own, deprecate it
```

`inrun init --list` shows them all. Each pack is a folder of examples; for any of them:

```bash
cd declarative/01-hello-website
inrun                      # run it
inrun simulate             # check it without a cluster
inrun simulate --envtest   # the same against a real API server and etcd, still no cluster
inrun simulate --compare   # both, and check they agree
inrun e2e                  # test it end to end on a kind cluster it creates and removes
```

Each example's README is its guide.

## Built on

Four projects that came out of Inrun and stand on their own:

- [KEL](https://github.com/intentd/kel): functions that know Kubernetes, for reading state in templates and Go.
- [kubewright](https://github.com/intentd/kubewright): building and writing an owner's child resources.
- [KOME](https://github.com/intentd/kome): moving stored custom resources to a new schema or kind, reversibly.
- [jig](https://github.com/intentd/jig): declarative Kubernetes tests that own their environment; `inrun e2e` runs through it.

## Talks

- [Operators as Data: Why Lifecycle is Not a Separate Problem](https://cloudcon.au/#talk=operators-as-data-why-lifecycle), CloudCon Sydney 2026 (lightning talk)

## Status

Inrun is before `v1.0`: the API may still change, and breaking changes are listed in [CHANGELOG.md](CHANGELOG.md).

Inrun began as Orkestra. Its history is on the `archive` branch and the `orkestra-v0.7.18` tag.

## Development

```bash
make test
```

See [tests/README.md](tests/README.md) for the test tiers and [docs/contributing](docs/contributing/) for how the code is laid out.

## License

Apache 2.0. See [LICENSE](LICENSE).
