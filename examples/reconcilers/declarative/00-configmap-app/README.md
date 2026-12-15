# 00-configmap-app

A ConfigMap is an app. One labelled `acme.dev/app: "true"` in `team-a` owns a Deployment built from its data:

```yaml
data:
  image: nginx:1.25
  replicas: "2"
```

No CRD: the ConfigMap is the input, and Inrun gives it what an operator would. Change the image and the Deployment rolls; delete the ConfigMap and the Deployment goes with it. A ConfigMap without `data.image` is refused before it is stored. ConfigMaps without the label, or in other namespaces, are left alone.

| Blueprint field | What it does |
| --- | --- |
| `apiTypes.kind: ConfigMap` | A built-in kind: the kind is enough |
| `labelSelector` | Which ConfigMaps are apps; only these are reconciled and admitted |
| `admission.validation` | Checked before the ConfigMap is stored |
| `operatorBox.reconcile` | What each app owns: a Deployment from its data |
| `runtime.allowedNamespaces` | Where apps are; elsewhere they are left alone |

### 1. Simulate

No cluster needed.

```bash
inrun simulate
```

### 2. Run

Creates `team-a` and the `payments` app.

```bash
inrun
```

### 3. Check the Deployment

In a second terminal. Its owner is the ConfigMap.

```bash
kubectl get deployment payments -n team-a -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}{"\n"}'
```

### 4. Change the app

```bash
kubectl patch configmap payments -n team-a -p '{"data":{"image":"nginx:1.27"}}'
kubectl rollout status deployment payments -n team-a
```

### 5. Try an app without an image

The same rules the gateway applies at admission, checked locally:

```bash
inrun gate --object manifests/no-image.yaml
```

Refused: `an app needs data.image`. With Inrun installed from its chart, `kubectl apply -f manifests/no-image.yaml` is refused the same way. Without the label it is an ordinary ConfigMap, and nothing checks it.

### 6. Delete the app

The Deployment goes with it.

```bash
kubectl delete configmap payments -n team-a
kubectl get deployment payments -n team-a
```

### 7. Clean up

```bash
./cleanup.sh
```

### 8. E2E

Runs the same checks in a kind cluster, including the removal on delete.

```bash
inrun e2e
```
