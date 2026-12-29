---
title: Local Kubernetes clusters with k3d and ctlptl
description: Create a Kubernetes cluster on your own machine, try your images in it and describe the whole environment in a single file.
packages: [k3d, ctlptl]
tested: {k3d: 5.9.0, ctlptl: 0.9.6}
updated: 2026-12-28
---
To try a Kubernetes manifest you need a cluster, and you do not need to rent one. k3d creates one on your machine: it runs k3s, a small Kubernetes distribution, inside Docker containers. ctlptl adds a way to write in a file which cluster you want, together with an image registry (a store you push images to), so that you can rebuild it whenever you need.

You need Docker, a program that runs containers. The first run downloads several images from the internet. ctlptl sends anonymized usage statistics to its developers unless you turn them off; this guide does so before using it.

## Prepare Docker and kubectl

`kubectl` is the program that talks to the cluster. In Debian it comes in the `kubernetes-client` package. Ubuntu does not have it in its repositories: follow the [Kubernetes installation guide](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/).

```sh
sudo apt-get update
sudo apt-get install -y docker.io kubernetes-client
sudo usermod -aG docker "$(id -un)"
mkdir -p ~/k3d-demo && cd ~/k3d-demo
```

`usermod` lets you use Docker without `sudo`. Being in that group amounts to having administrator permissions. The change takes effect at the next login: log out, log back in and return to `~/k3d-demo` before you continue.

## Create a cluster

This command creates a cluster named `dev` with a single node. With `-p`, port 8080 on your machine leads to port 80 of the cluster's load balancer, the piece that receives traffic from outside. `--wait` makes the command wait until the cluster has started.

```sh
k3d cluster create dev -p "8080:80@loadbalancer" --wait
kubectl get nodes
```

```text
NAME               STATUS   ROLES           AGE   VERSION
k3d-dev-server-0   Ready    control-plane   9s   v1.35.5+k3s1
```

k3d also adds the cluster to your `kubectl` configuration and selects it, under the name `k3d-dev`.

## Publish an application and open it

These commands start a web server, give it an internal name (a service) and publish it with an ingress rule, which sends web requests to that service:

```sh
kubectl create deployment web --image=nginx:1.29-alpine
kubectl create service clusterip web --tcp=80:80
kubectl create ingress web --rule="/*=web:80"
kubectl rollout status deployment/web
curl -sf --retry 90 --retry-delay 2 --retry-all-errors http://localhost:8080 | grep '<title>'
```

```text
<title>Welcome to nginx!</title>
```

The first time, the route can take a while to work; the `--retry` options make `curl` try again instead of failing.

## Try an image of your own without publishing it

Build an image with Docker and copy it into the cluster with `k3d image import`; `-c` says which cluster. Then change the image of the deployment.

```sh
mkdir -p hello
echo "hello from my image" > hello/index.html
cat > hello/Dockerfile <<'EOF'
FROM nginx:1.29-alpine
COPY index.html /usr/share/nginx/html/index.html
EOF
docker build -t hello:dev hello
k3d image import hello:dev -c dev
kubectl set image deployment/web nginx=hello:dev
kubectl rollout status deployment/web
sleep 5
curl -s http://localhost:8080
```

```text
hello from my image
```

Use a specific tag such as `dev`. With `latest`, or no tag, Kubernetes tries to download the image from the internet and ignores the copy you imported.

## Stop, resume and delete

A stopped cluster keeps its content and stops using processor and memory:

```sh
k3d cluster stop dev
k3d cluster start dev
k3d cluster list
```

```text
NAME   SERVERS   AGENTS   LOADBALANCER
dev    1/1       0/0      true
```

Deleting removes the cluster and everything you deployed in it, with no confirmation:

```sh
k3d cluster delete dev
```

## Describe the environment with ctlptl

First turn off the usage statistics. The choice is saved for your user:

```sh
ctlptl analytics opt out
```

With ctlptl the environment lives in a file that you can keep next to your code. This one asks for a registry on port 5005 and a k3d cluster connected to it. With `product: k3d`, the cluster name must start with `k3d-`.

```sh
cat > cluster.yaml <<'EOF'
apiVersion: ctlptl.dev/v1alpha1
kind: Registry
name: dev-registry
port: 5005
---
apiVersion: ctlptl.dev/v1alpha1
kind: Cluster
product: k3d
name: k3d-lab
registry: dev-registry
EOF
ctlptl apply -f cluster.yaml
ctlptl get
```

```text
CURRENT   NAME      PRODUCT   AGE   REGISTRY
*         k3d-lab   k3d       10s   127.0.0.1:5005
```

`ctlptl apply` can be repeated: it creates what is missing and keeps what exists, although it prints `created` every time. The registry has two addresses. From your machine you push to `localhost:5005`; from the cluster it is called `dev-registry:5000`.

```sh
docker tag hello:dev localhost:5005/hello:1
docker push localhost:5005/hello:1
kubectl create deployment hello --image=dev-registry:5000/hello:1
kubectl rollout status deployment/hello
```

When you no longer need it, the same file removes the cluster and the registry, without asking:

```sh
ctlptl delete -f cluster.yaml
```

The images you pushed stay on disk in a Docker volume without a name. `docker volume prune` deletes all the volumes of that kind that no container uses, including those of other projects, and asks first.

## Common problems

**`port is already allocated` or `address already in use` when creating a cluster.** Another container or program is using that port. k3d undoes what it had created. Pick another one, for example `-p "8081:80@loadbalancer"`, or delete the previous cluster.

**The pod stays in `ErrImagePull` or `ImagePullBackOff` with an image from `localhost:5005`.** Inside the cluster, `localhost` is the node itself. Use `dev-registry:5000` in your manifests.

**The same error with an imported image.** Check that the tag is not `latest` and that you imported it into the right cluster with `-c`.

**`kubectl version` warns about the version difference.** Debian ships an older `kubectl` than the cluster. Basic commands work; if something fails, install a closer version following the Kubernetes guide.

## Next steps

- [k3d documentation](https://k3d.io/), with configuration files, registries and volumes.
- [ctlptl documentation](https://github.com/tilt-dev/ctlptl), with other kinds of cluster, such as kind or minikube.
