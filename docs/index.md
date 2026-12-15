# Inrun documentation

A Kubernetes operator makes a kind behave the way you want: when an object appears or changes, the right things happen, and an object that is wrong never gets in. Kubernetes is great at this for its built-ins: a Deployment rolls out, a Service routes. Making a kind behave *your* way, even a Deployment or a Service, means writing a controller: Kubernetes expertise, and upkeep for as long as it runs.

Inrun does it for **any kind**, without a controller to write: a Deployment can manage or police itself, with no CRD to install. A ConfigMap can own a Deployment, a Secret can own a custom resource, and your own CRDs work the same way. You declare what should happen; Inrun runs the machinery.

## Why Inrun

- **Any kind.** A custom resource of your own, or a kind the cluster already has, scoped by label and namespace: reconcile, admission and protection work the same way for both.
- **One contract, four ways to fill it.** Templates in a **[Blueprint](./concepts/01-blueprint.md)**, an HTTP service in any language, an existing API that knows nothing about Inrun, or Go. Each takes the same request and returns the same Result, so you can change how an object is reconciled without changing it.
- **Inrun does every write.** Informers, queues, retries, leader election, server-side apply, finalizers, status, events and cleanup are Inrun's; only for kinds the Blueprint declares, with RBAC generated from it.
- **No CRDs of its own.** The only CRDs in your cluster are the ones you defined; the Blueprint is a ConfigMap.
- **Callers never touch Kubernetes.** For a custom kind, the gateway takes intents (a small payload in the caller's own words, with no `apiVersion`, `kind` or `spec`) and returns views.
- **The schema can change under stored data.** `migrate.from` moves fields to new paths and `migrate.to` moves resources to a new CRD, with rollback, while callers keep sending the same intents.
- **Kubernetes as a backend.** A reconciler doesn't have to create anything: the object can be a durable state machine, cleaned up when it's done.
- **Tested before a cluster.** `inrun simulate` runs the runtime's own reconcile pass in memory; `inrun e2e` runs the same example on kind.
- **Shared as data.** Blueprints are published to a registry with their tests and the proof that they passed.

## Start

- [Install](getting-started/01-install.md)
- [Learning Inrun](getting-started/02-learning-inrun.md): your first reconciled resource, then six example packs

## Concepts

- [The Blueprint](concepts/01-blueprint.md)
- [Reconcilers](concepts/02-reconcilers.md)
- [The runtime](concepts/03-runtime.md)
- [Gateway and intents](concepts/04-gateway.md)
- [The console](concepts/05-console.md)
- [Testing](concepts/06-testing.md)
- [Security](concepts/07-security.md)
- [The registry](concepts/08-registry.md)
- [Migration](concepts/09-migration.md)
- [Where's my client?](concepts/10-wheres-my-client.md)

## Reference

- [Reference index](reference/index.md): schema, functions and the CLI
- [Resources](reference/schema/resources/index.md): every kind a template can declare
- [Functions](reference/inrun-functions/index.md): what templates can call

## Project

- [Roadmap](roadmap.md)
- [Changelog](https://github.com/intentd/inrun/blob/main/CHANGELOG.md)
- [Contributing](contributing/index.md)
