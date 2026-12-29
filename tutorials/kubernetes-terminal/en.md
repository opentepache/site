---
title: Watch Kubernetes from the terminal with k9s and stern
description: Browse a Kubernetes cluster with k9s and follow the logs of several pods with stern, practising on a small local cluster.
packages: [k9s, stern]
tested: {k9s: 0.60.0, stern: 1.35.0}
updated: 2026-12-28
---
When an application runs on Kubernetes, finding out what is wrong often means chaining `kubectl` commands and copying pod names that change after every deployment. A pod is the smallest unit Kubernetes runs: one or more containers. k9s shows the cluster on a full screen that you drive with the keyboard. stern prints the logs of several pods together, chosen by name or by label.

Both use the same configuration as `kubectl` (the kubeconfig file) and talk to whichever cluster is selected there. To practise without touching a real one, this guide creates a cluster on your machine with k3d. That needs Docker, a program that runs containers.

## Prepare a practice cluster

If you already have a test cluster, skip the k3d lines. The block installs Docker, k3d and `kubectl` with APT. The `kubernetes-client` package, which provides `kubectl`, exists in Debian. Ubuntu does not have it in its repositories, so follow the [Kubernetes installation guide](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/) there.

```sh
sudo apt-get update
sudo apt-get install -y docker.io k3d kubernetes-client
sudo usermod -aG docker "$(id -un)"
```

The last line lets your user talk to Docker without `sudo`. It grants permissions equivalent to administrator, so do it only on your own machine. It takes effect at the next login: log out and back in before you continue.

Now create the cluster and two applications that write made-up messages: `api`, with two copies, and `worker`, with one. A namespace, here `shop`, groups related resources. `--wait` makes the command wait until the cluster has started, and the final `sleep` gives the applications time to write something.

```sh
k3d cluster create demo --wait
mkdir -p ~/k8s-demo && cd ~/k8s-demo
cat > shop.yaml <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: shop
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: shop
spec:
  replicas: 2
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      containers:
        - name: server
          image: busybox:1.37
          command: ["sh", "-c"]
          args:
            - |
              i=0
              while true; do
                i=$((i+1))
                echo "GET /health 200 request=$i"
                if [ $((i % 5)) -eq 0 ]; then echo "ERROR payment timeout request=$i"; fi
                sleep 1
              done
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: worker
  namespace: shop
spec:
  replicas: 1
  selector:
    matchLabels: {app: worker}
  template:
    metadata:
      labels: {app: worker}
    spec:
      containers:
        - name: worker
          image: busybox:1.37
          command: ["sh", "-c", "while true; do echo job done; sleep 3; done"]
EOF
kubectl apply -f shop.yaml
kubectl -n shop rollout status deployment/api
kubectl -n shop rollout status deployment/worker
sleep 10
```

## Read the logs of several pods at once

The text after `stern` is a regular expression matched against pod names, so `api` covers both copies. `-n` picks the namespace. By default stern keeps waiting for new lines. With `--no-follow` it prints what exists and exits, and `--tail 2` keeps the last two lines of each container.

```sh
stern -n shop api --no-follow --tail 2
```

```text
+ api-684495cb47-wh28q › server
+ api-684495cb47-qwxk8 › server
api-684495cb47-wh28q server GET /health 200 request=11
api-684495cb47-wh28q server GET /health 200 request=12
api-684495cb47-qwxk8 server GET /health 200 request=11
api-684495cb47-qwxk8 server GET /health 200 request=12
…
```

Each line starts with the pod and the container. The lines with `+` and `-` say which ones stern started and stopped reading. Your names and numbers will differ.

To watch live, leave out `--no-follow` and stop with `Ctrl+C`. stern adds the new pods of a deployment as they appear.

```sh norun
stern -n shop api --tail 5
```

## Filter what you see

`--include` keeps the lines that match an expression, and `--exclude` removes them:

```sh
stern -n shop api --no-follow --include ERROR
```

To choose pods by label instead of by name, use `-l`. `--timestamps=short` adds date and time, and `--since 10s` limits the output to the last ten seconds:

```sh
stern -n shop -l app=worker --no-follow --since 10s --timestamps=short
```

With `-o raw` only the message remains, which is useful for sending it to another program. Here a dot selects every pod in the namespace, and `sort | uniq -c` counts repeated messages:

```sh
stern -n shop . --no-follow --since 10s -o raw 2>/dev/null | sed 's/ request=.*//' | sort | uniq -c
```

```text
      4 ERROR payment timeout
     20 GET /health 200
      3 job done
```

The `2>/dev/null` part hides the `+` and `-` notices, which travel on the error output.

## Browse the cluster with k9s

Open k9s on the sample namespace. It takes over the whole terminal and refreshes by itself.

```sh norun
k9s -n shop
```

| Key | What it does |
| --- | --- |
| `:deploy`, `:pod`, `:ctx` and Enter | Show deployments, pods or configured clusters |
| Up and down arrows | Move through the list |
| Enter | Open the selected item |
| `0` | Show every namespace |
| `/` | Filter the list or the logs by text |
| `d` / `y` | Describe the resource / show its YAML |
| `l` / `p` | See the logs / those of the previous container, if it restarted |
| `Esc` | Go back |
| `?` | Help with the keys of the current view |
| `:q` and Enter | Quit |

## Investigate and act from k9s

A typical path: type `:deploy`, select `api` and press Enter to see its pods. On one of them press `l` for the logs, type `/ERROR` and Enter to keep only the failures. The first `Esc` removes the filter and the second goes back to the pods.

Other keys change the cluster, so check first which one you are on: the top of the screen shows it.

| Key | What it does |
| --- | --- |
| `s` on a deployment | Change the number of copies |
| `s` on a pod | Open a shell inside the container; `exit` returns to k9s |
| `Ctrl+D` | Delete the resource, after asking for confirmation |
| `Ctrl+K` on a pod | Delete it at once, without asking |

A deleted pod that belongs to a deployment is created again. To look around without the risk of changing anything, start in read-only mode. `-c` sets the first view:

```sh norun
k9s -n shop --readonly -c deploy
```

When you finish practising, delete the cluster. This erases it with everything inside; do not run it if the cluster was one you already had.

```sh
k3d cluster delete demo
```

## Common problems

**stern prints nothing.** With `--no-follow` it exits without a message; without it, it keeps waiting. It is usually looking at another namespace. Without `-n` it uses the one in your kubeconfig, and it gives no warning if no pod matches. Add `-n shop`, or `-A` to search all of them.

**`--include` returns fewer lines than `--tail` asks for.** The limit counts the last lines of the log before filtering. Raise it, or use `--since` to set the range by time.

**k9s says `No API server connection`, or stern repeats `connection refused`.** There is no reachable cluster. Stop with `Ctrl+C` and check the selected one and whether it answers:

```sh norun
kubectl config current-context
kubectl get nodes
```

## Next steps

- [k9s documentation](https://k9scli.io/), with its configuration, shortcuts and plugins.
- [stern documentation](https://github.com/stern/stern), with line templates and a configuration file.
