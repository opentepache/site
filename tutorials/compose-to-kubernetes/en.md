---
title: Move a Compose file to Kubernetes with kompose
description: Turn your compose.yaml into Kubernetes manifests with kompose and check them with kubeconform before you apply them.
packages: [kompose, kubeconform]
tested: {kompose: 1.39.0, kubeconform: 0.8.0}
updated: 2026-12-28
---
If your application already starts with Docker Compose and you want to take it to Kubernetes, you have to write new files, called manifests, that describe each piece. kompose writes a first version from your `compose.yaml`. kubeconform checks that those files match the shape Kubernetes expects, without needing a cluster.

You do not need Docker or a cluster. You do need a network connection to validate: kubeconform downloads the schemas, the description of each kind of resource, from repositories on GitHub. Your manifests are not sent anywhere.

## Prepare a sample file

The example has a web server and a Redis cache that stores its data in a volume.

```sh
mkdir -p ~/kompose-demo && cd ~/kompose-demo
cat > compose.yaml <<'EOF'
services:
  web:
    image: nginx:1.29-alpine
    ports:
      - "8080:80"
    environment:
      CACHE_HOST: cache
    depends_on:
      - cache
  cache:
    image: redis:8-alpine
    volumes:
      - cache-data:/data

volumes:
  cache-data:
EOF
```

## Convert the file

`-o k8s/` writes one file per resource into that folder. `--with-kompose-annotation=false` leaves out the notes about the program and its version that kompose would add to each manifest.

```sh
kompose convert -o k8s/ --with-kompose-annotation=false
ls k8s
```

```text
cache-data-persistentvolumeclaim.yaml
cache-deployment.yaml
web-deployment.yaml
web-service.yaml
```

A Deployment keeps the copies of a container running. A Service gives them a fixed name and address. A PersistentVolumeClaim asks for disk space.

The conversion also prints this warning:

```text
WARN Service "cache" won't be created because 'ports' is not specified
```

In Compose, services see each other by name without doing anything else. In Kubernetes a Service is required for that, and kompose only creates one if it knows the port. The warning about `:/data` that appears next is about the named volume and does not stop the conversion.

## Declare the internal ports

`expose` states a port that the other services use, without opening it to the outside. Add it to `cache` and convert again. kompose overwrites the files in `k8s/`, so make manual changes after you finish converting.

```sh
sed -i 's/    image: redis:8-alpine/&\n    expose:\n      - "6379"/' compose.yaml
kompose convert -o k8s/ --with-kompose-annotation=false
ls k8s
```

```text
cache-data-persistentvolumeclaim.yaml
cache-deployment.yaml
cache-service.yaml
web-deployment.yaml
web-service.yaml
```

Now `cache-service.yaml` exists, and `web` can reach `cache` by that name. Read the manifests before using them: kompose picks values, such as a 100Mi disk, that you may want to change.

## Check the manifests

`-strict` also rejects fields that do not exist and repeated keys. `-summary` adds a count at the end. `-kubernetes-version` picks the version you will deploy to.

```sh
kubeconform -strict -summary -kubernetes-version 1.35.0 k8s/
```

```text
Summary: 5 resources found in 5 files - Valid: 5, Invalid: 0, Errors: 0, Skipped: 0
```

You can also check without writing files. `--stdout` sends the manifests to the output, and the final dash tells kubeconform to read them from there:

```sh
kompose convert --stdout 2>/dev/null | kubeconform -strict -summary -
```

```text
Summary: 5 resources found parsing stdin - Valid: 5, Invalid: 0, Errors: 0, Skipped: 0
```

## Catch a mistake

Misspelling a field name is a common slip. This copy changes `replicas` to `replica`:

```sh
sed 's/replicas: 1/replica: 1/' k8s/web-deployment.yaml > typo.yaml
kubeconform -summary typo.yaml
kubeconform -strict -summary typo.yaml || echo "kubeconform failed"
```

```text
Summary: 1 resource found in 1 file - Valid: 1, Invalid: 0, Errors: 0, Skipped: 0
typo.yaml - Deployment web is invalid: … additional properties 'replica' not allowed
Summary: 1 resource found in 1 file - Valid: 0, Invalid: 1, Errors: 0, Skipped: 0
kubeconform failed
```

Without `-strict` the mistake goes through. When something fails, kubeconform ends with an error status, so a script or a continuous integration system stops there.

To use the manifests in a cluster, apply them with `kubectl`:

```sh norun
kubectl apply -f k8s/
```

## Resources that Kubernetes does not ship

Extensions add their own kinds of resource, and their schemas are not in the default list. This is a certificate from cert-manager:

```sh
cat > cert.yaml <<'EOF'
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: web
spec:
  secretName: web-tls
  issuerRef:
    name: example
  dnsNames: [example.com]
EOF
kubeconform -summary -ignore-missing-schemas cert.yaml
```

```text
Summary: 1 resource found in 1 file - Valid: 0, Invalid: 0, Errors: 0, Skipped: 1
```

`-ignore-missing-schemas` skips it instead of failing. To really check it, add with `-schema-location` a place that has its schema; `default` keeps the usual ones. This address is a community schema collection:

```sh
kubeconform -summary -schema-location default -schema-location 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json' cert.yaml
```

```text
Summary: 1 resource found in 1 file - Valid: 1, Invalid: 0, Errors: 0, Skipped: 0
```

If you validate often, `-cache` with an existing folder keeps the downloaded schemas.

## Common problems

**The application cannot find another service by name.** Look for the `Service … won't be created` warning and add `ports` or `expose` to that service.

**kubeconform treats an option as a file.** It reports `no such file or directory` with the name of the option. Put all options before the files.

**`missing 'kind' key`.** You passed it a file that is not a manifest, such as `compose.yaml`. Give it the folder with the converted files.

**`--error-on-warning` stops the conversion.** kompose treats any warning as a failure, including the volume one in this example. Leave it out unless your file converts without warnings.

## Next steps

- [kompose documentation](https://kompose.io/), with the labels that adjust the conversion.
- [kubeconform documentation](https://github.com/yannh/kubeconform), with all its options and ways to get schemas.
