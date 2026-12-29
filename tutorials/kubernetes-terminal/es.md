---
title: Vigila Kubernetes desde la terminal con k9s y stern
description: Recorre un clúster de Kubernetes con k9s y sigue los logs de varios pods con stern, practicando en un clúster local pequeño.
packages: [k9s, stern]
tested: {k9s: 0.60.0, stern: 1.35.0}
updated: 2026-12-28
---
Cuando una aplicación corre en Kubernetes, averiguar qué falla suele obligar a encadenar órdenes de `kubectl` y a copiar nombres de pods que cambian con cada despliegue. Un pod es la unidad más pequeña que ejecuta Kubernetes: uno o varios contenedores. k9s muestra el clúster en una pantalla completa que se maneja con el teclado. stern imprime juntos los logs, es decir, los mensajes, de varios pods elegidos por nombre o por etiqueta.

Los dos usan la misma configuración que `kubectl` (el archivo kubeconfig) y hablan con el clúster que esté seleccionado allí. Para practicar sin tocar uno real, esta guía crea un clúster en tu equipo con k3d. Para eso hace falta Docker, un programa que ejecuta contenedores.

## Prepara un clúster de práctica

Si ya tienes un clúster de pruebas, sáltate las líneas de k3d. El bloque instala con APT Docker, k3d y `kubectl`. El paquete `kubernetes-client`, que trae `kubectl`, existe en Debian. Ubuntu no lo tiene en sus repositorios; allí sigue la [guía de instalación de Kubernetes](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/).

```sh
sudo apt-get update
sudo apt-get install -y docker.io k3d kubernetes-client
sudo usermod -aG docker "$(id -un)"
```

La última línea permite que tu usuario hable con Docker sin `sudo`. Equivale a dar permisos de administrador, así que hazlo solo en tu propio equipo. Tiene efecto en el siguiente inicio de sesión: cierra la sesión y vuelve a entrar antes de continuar.

Ahora crea el clúster y dos aplicaciones que escriben mensajes inventados: `api`, con dos copias, y `worker`, con una. Un espacio de nombres (namespace), aquí `shop`, agrupa recursos relacionados. `--wait` espera a que el clúster haya arrancado, y el `sleep` final da tiempo a que las aplicaciones escriban algo.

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

## Lee los logs de varios pods a la vez

El texto que sigue a `stern` es una expresión regular que se compara con los nombres de los pods, así que `api` abarca las dos copias. `-n` elige el espacio de nombres. Si no dices otra cosa, stern se queda esperando líneas nuevas. Con `--no-follow` muestra lo que hay y termina, y `--tail 2` deja las dos últimas líneas de cada contenedor.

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

Cada línea empieza con el pod y el contenedor. Las líneas con `+` y `-` indican cuáles empezó y dejó de leer stern. Tus nombres y números serán distintos.

Para mirar en directo, quita `--no-follow` y detenlo con `Ctrl+C`. stern incorpora los pods nuevos de un despliegue a medida que aparecen.

```sh norun
stern -n shop api --tail 5
```

## Filtra lo que ves

`--include` deja las líneas que coinciden con una expresión y `--exclude` las quita:

```sh
stern -n shop api --no-follow --include ERROR
```

Para elegir pods por etiqueta en vez de por nombre, usa `-l`. `--timestamps=short` agrega fecha y hora, y `--since 10s` limita la salida a los últimos diez segundos:

```sh
stern -n shop -l app=worker --no-follow --since 10s --timestamps=short
```

Con `-o raw` queda solo el mensaje, útil para pasarlo a otro programa. Aquí un punto selecciona todos los pods del espacio de nombres, y `sort | uniq -c` cuenta los mensajes repetidos:

```sh
stern -n shop . --no-follow --since 10s -o raw 2>/dev/null | sed 's/ request=.*//' | sort | uniq -c
```

```text
      4 ERROR payment timeout
     20 GET /health 200
      3 job done
```

La parte `2>/dev/null` oculta los avisos `+` y `-`, que salen por la salida de errores.

## Recorre el clúster con k9s

Abre k9s en el espacio de nombres de ejemplo. Ocupa toda la terminal y se actualiza solo.

```sh norun
k9s -n shop
```

| Tecla | Qué hace |
| --- | --- |
| `:deploy`, `:pod`, `:ctx` e Intro | Muestra despliegues, pods o los clústeres configurados |
| Flechas arriba y abajo | Recorre la lista |
| Intro | Entra en el elemento seleccionado |
| `0` | Muestra todos los espacios de nombres |
| `/` | Filtra la lista o los logs por texto |
| `d` / `y` | Describe el recurso / muestra su YAML |
| `l` / `p` | Ve los logs / los del contenedor anterior, si se reinició |
| `Esc` | Vuelve atrás |
| `?` | Ayuda con las teclas de la vista actual |
| `:q` e Intro | Sale |

## Investiga y actúa desde k9s

Un recorrido habitual: escribe `:deploy`, selecciona `api` y pulsa Intro para ver sus pods. Sobre uno de ellos pulsa `l` para ver los logs, escribe `/ERROR` e Intro para dejar solo los fallos. El primer `Esc` quita el filtro y el segundo vuelve a los pods.

Otras teclas cambian el clúster, así que comprueba antes en cuál estás: aparece en la parte superior de la pantalla.

| Tecla | Qué hace |
| --- | --- |
| `s` sobre un despliegue | Cambia el número de copias |
| `s` sobre un pod | Abre una shell dentro del contenedor; `exit` vuelve a k9s |
| `Ctrl+D` | Borra el recurso, después de pedir confirmación |
| `Ctrl+K` sobre un pod | Lo borra al momento, sin preguntar |

Un pod borrado que pertenece a un despliegue se vuelve a crear. Para mirar sin riesgo de cambiar nada, arranca en modo de solo lectura. `-c` fija la primera vista:

```sh norun
k9s -n shop --readonly -c deploy
```

Cuando termines de practicar, borra el clúster. Desaparece con todo lo que contiene; no lo hagas si era un clúster que ya tenías.

```sh
k3d cluster delete demo
```

## Problemas comunes

**stern no muestra nada.** Con `--no-follow` termina sin ningún mensaje; sin esa opción, se queda esperando. Suele estar mirando otro espacio de nombres. Sin `-n` usa el de tu kubeconfig, y no avisa si ningún pod coincide. Agrega `-n shop`, o `-A` para buscar en todos.

**`--include` devuelve menos líneas de las que pide `--tail`.** El límite cuenta las últimas líneas del log antes de filtrar. Súbelo, o usa `--since` para fijar el intervalo por tiempo.

**k9s dice `No API server connection`, o stern repite `connection refused`.** No hay un clúster al que llegar. Detén el programa con `Ctrl+C` y comprueba cuál está seleccionado y si responde:

```sh norun
kubectl config current-context
kubectl get nodes
```

## Para seguir

- [Documentación de k9s](https://k9scli.io/), en inglés, con su configuración, atajos y complementos.
- [Documentación de stern](https://github.com/stern/stern), con plantillas para las líneas y archivo de configuración.
