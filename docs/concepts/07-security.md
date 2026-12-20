# Security

## RBAC from the Blueprint

Inrun's runtime and gateway run with the permissions the Blueprint needs and no more: the kinds it declares, CRDs and built-ins, the kinds in each `reconcile.managedResources` or declarative `onCreate`, `onReconcile` and `onDelete` blocks, and what its features use (events, leases, the Secrets it reads).

```bash
inrun generate rbac
```

`inrun validate --full` prints the same rules. A reconciler cannot write a kind the Blueprint did not declare: the runtime refuses it before the API server would.

## TLS

Webhooks need TLS. With no certificate configured, the gateway generates a self-signed one for its Service, keeps it in the `inrun-tls` Secret, writes its CA into the webhook configurations, and rotates it before it expires. With `TLS_CERT` and `TLS_KEY` set, it serves that certificate instead.

Every webhook points at the gateway Service, `security.serviceName.gateway` (default `inrun-gateway`).

## Admission

`admission.validation` and `admission.mutation` on an entry become a validating and a mutating webhook, served by the gateway, for a custom kind or a built-in one. A built-in kind's webhook is sent only the Blueprint's objects: those with the entry's `labelSelector` labels, in its namespaces, and never Inrun's own namespace ([Gateway](04-gateway.md#admission-for-any-kind)). The same rules run at reconcile time, so an object that slipped past admission (gateway disabled, webhook down, `failurePolicy: Ignore`) is still held to them.

## Conversion

A CRD whose `admission.conversion` declares paths between versions is served by the gateway's `/convert`. With a generated certificate, the gateway also writes the CRD's `spec.conversion` (strategy, Service, CA) and puts it back if it drifts (`conversion.manageCRD`, on by default for the entry that declares the paths). With a certificate you configured, `spec.conversion` is yours to set.

## Protection

- **Deletion protection** (`security.deletionProtection`): webhooks refuse to delete, while Inrun runs:
  - the CRDs of the custom kinds the Blueprint declares (`protectCRD`, on by default; custom kinds only, since a built-in has no CRD);
  - objects of every kind in `spec.kinds`, built-in or custom, that carry the `inrun.dev/deletion-protection=true` label (`protectObjects`, on by  default). A built-in kind's webhook is sent only the objects in its scope: its namespaces and its `labelSelector` labels, as for admission. To protect a kind's objects, declare the kind. The runtime labels the objects of a custom kind it reconciles; a built-in kind's objects carry the label their owner (a chart, Terraform) sets, and the runtime neither adds nor removes it;
  - Inrun's own objects: its namespace, Deployments, Services, RBAC and webhook configurations.

  Removing the label lifts the protection, unless `strictMode` is on: then removing it is refused too. `failurePolicy` (`Fail` by default, or `Ignore`) decides whether a deletion is refused or let through while the gateway is unreachable.
- **Namespace protection** (`security.namespaceProtection`): a webhook refuses CRs in namespaces a CRD does not allow (`runtime.allowedNamespaces` / `restrictedNamespaces`); the runtime enforces the same rules when it reconciles. For a built-in kind the same fields don't refuse anything: they say where its objects are the Blueprint's, and the runtime and the admission webhooks leave the rest alone.

The gateway's housekeeper keeps the webhook configurations, the TLS Secret and the CRDs' conversion settings in place, and recreates them if someone deletes or edits them. `cleanupOnShutdown` removes a webhook when the gateway stops gracefully.
