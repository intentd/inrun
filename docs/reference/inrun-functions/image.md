# Image

Take container image references apart (registry, repository, tag, digest) and check a workload's images: every container's image, the ones not pinned to a tag or digest, the ones outside a registry. The workload functions see init containers and native sidecars too; see withoutInitContainers.

## Reference

| Function | Description |
|----------|-------------|
| [`containerImages`](#containerimages) | Returns every container's image, init containers and native sidecars first, in the order they start. |
| [`effectivePullPolicy`](#effectivepullpolicy) | Returns the pull policy a container gets: the one given, or the default Kubernetes sets when it is empty, "Always" for an image tagged latest or not tagged at all and "IfNotPresent" otherwise. |
| [`imageDigest`](#imagedigest) | Returns an image reference's digest; "" when it has none. |
| [`imagePinned`](#imagepinned) | Reports whether an image reference pins what is pulled: it has a digest, or a tag other than latest. |
| [`imageRegistry`](#imageregistry) | Returns the registry an image is pulled from: "docker.io" when the reference names none. |
| [`imageRepository`](#imagerepository) | Returns an image's repository: the path without registry, tag or digest. |
| [`imageTag`](#imagetag) | Returns an image reference's tag; "" when it has none. |
| [`imagesOutsideRegistry`](#imagesoutsideregistry) | Returns the images not under prefix: a registry, or a registry and path. |
| [`unpinnedImages`](#unpinnedimages) | Returns the images not pinned to a digest or to a tag other than latest (see imagePinned), init containers and native sidecars included. |

## Functions

### containerImages

`containerImages` returns every container's image, init containers and native sidecars first, in the order they start.

```text
{{ containerImages .deployment }}  → [nginx:1.25 envoyproxy/envoy:v1.30]
```

### effectivePullPolicy

`effectivePullPolicy` returns the pull policy a container gets: the one given, or the default Kubernetes sets when it is empty, "Always" for an image tagged latest or not tagged at all and "IfNotPresent" otherwise. A digest counts as a tag.

```text
{{ effectivePullPolicy "nginx" }}  → "Always"
{{ effectivePullPolicy "nginx:1.25" }}  → "IfNotPresent"
{{ effectivePullPolicy "nginx:1.25" "Always" }}  → "Always"
```

### imageDigest

`imageDigest` returns an image reference's digest; "" when it has none.

```text
{{ imageDigest "nginx@sha256:0f2f4ddb" }}  → "sha256:0f2f4ddb"
```

### imagePinned

`imagePinned` reports whether an image reference pins what is pulled: it has a digest, or a tag other than latest.

```text
{{ imagePinned "nginx:latest" }}  → false
{{ imagePinned "nginx@sha256:0f2f4ddb" }}  → true
```

### imageRegistry

`imageRegistry` returns the registry an image is pulled from: "docker.io" when the reference names none.

```text
{{ imageRegistry "us-docker.pkg.dev/acme/release/api:1.0" }}  → "us-docker.pkg.dev"
{{ imageRegistry "nginx:1.25" }}  → "docker.io"
```

### imageRepository

`imageRepository` returns an image's repository: the path without registry, tag or digest. Docker Hub's official images get "library/", as the registry names them.

```text
{{ imageRepository "us-docker.pkg.dev/acme/release/api:1.0" }}  → "acme/release/api"
{{ imageRepository "nginx:1.25" }}  → "library/nginx"
```

### imageTag

`imageTag` returns an image reference's tag; "" when it has none. A registry's port is not a tag.

```text
{{ imageTag "registry.local:5000/team/app:1.4" }}  → "1.4"
{{ imageTag "registry.local:5000/team/app" }}  → ""
```

### imagesOutsideRegistry

`imagesOutsideRegistry` returns the images not under prefix: a registry, or a registry and path. The prefix matches whole path components, so "registry.io/team" does not admit "registry.io/team2/app". Init containers and native sidecars are included. Empty when every image is under prefix.

```text
{{ imagesOutsideRegistry .api "us-docker.pkg.dev/acme/release" }}  → [myorg/migrate fluent/fluent-bit:3.1 docker.io/library/redis:latest]
```

### unpinnedImages

`unpinnedImages` returns the images not pinned to a digest or to a tag other than latest (see imagePinned), init containers and native sidecars included. Empty when every image is pinned.

```text
{{ unpinnedImages .api }}  → [myorg/migrate docker.io/library/redis:latest]
```
