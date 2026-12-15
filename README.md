<div align="center">
  <img src="./docs/assets/inrun-wordmark.svg" alt="Inrun" height="64" />

  <p>Give <strong>any kind</strong> the behaviour of an operator, built-in or yours.</p>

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

A Kubernetes operator makes a kind behave the way you want: when an object appears or changes, the right things happen, and an object that is wrong never gets in. Kubernetes is great at this for its built-ins: a Deployment rolls out, a Service routes. Making a kind behave *your* way, even a Deployment or a Service, means writing a controller: Kubernetes expertise, and upkeep for as long as it runs.

Inrun does it for **any kind**, without a controller to write: a Deployment can manage or police itself, with no CRD to install. A ConfigMap can own a Deployment, a Secret can own a custom resource, and your own CRDs work the same way. You declare what should happen; Inrun runs the informers, queues, retries, leader election, server-side apply, owner references, finalizers, status, events, cleanup and metrics.

## An example

A team describes an app in a ConfigMap. No CRD to install or version:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: payments
  namespace: team-a
  labels:
    acme.dev/app: "true"
data:
  image: registry.example.com/payments:1.4.2
  replicas: "2"
```

The Blueprint says which ConfigMaps count, what each one owns, and what a valid one looks like:

```yaml
spec:
  kinds:
    app:
      apiTypes:
        kind: ConfigMap
      labelSelector:
        acme.dev/app: "true"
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

It is what `inrun init` gives you. With the [CLI installed](#install):

```bash
inrun init         # this example, in the current directory
inrun simulate     # check it without a cluster
inrun --dev        # run it on a kind cluster it creates (needs Docker)
```

Then, in a second terminal, `kubectl get deployment payments -n team-a`. Without `--dev`, `inrun` runs against your current cluster.

## Any kind, any logic

What gets the behaviour:

- **Built-in kinds:** ConfigMaps, Secrets, Deployments, any kind the cluster already serves, scoped by label and namespace.
- **Custom kinds:** any CRD, yours or one you install.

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

## Learn

[Learning Inrun](docs/getting-started/02-learning-inrun.md) goes from this example through six packs, each building on the last: declarative, remote, typed, intent, migration and registry, including running a published pattern by name. `inrun init --list` shows them.

## Built on

Four projects that came out of Inrun and stand on their own:

- [KEL](https://github.com/intentd/kel): functions that know Kubernetes, for reading state in templates and Go.
- [kubewright](https://github.com/intentd/kubewright): building and writing an owner's child resources.
- [KOME](https://github.com/intentd/kome): moving stored custom resources to a new schema or kind, reversibly.
- [jig](https://github.com/intentd/jig): Compose's simplicity, on the Kubernetes your app runs on; `inrun e2e` runs through it.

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
