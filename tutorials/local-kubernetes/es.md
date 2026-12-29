---
title: Clústeres de Kubernetes locales con k3d y ctlptl
description: Crea un clúster de Kubernetes en tu propio equipo, prueba tus imágenes en él y describe todo el entorno en un solo archivo.
packages: [k3d, ctlptl]
tested: {k3d: 5.9.0, ctlptl: 0.9.6}
updated: 2026-12-28
---
Para probar un manifiesto de Kubernetes hace falta un clúster, y no es necesario alquilar uno. k3d crea uno en tu equipo: ejecuta k3s, una distribución pequeña de Kubernetes, dentro de contenedores de Docker. ctlptl permite escribir en un archivo qué clúster quieres, junto con un registro de imágenes (un almacén al que subes imágenes), para reconstruirlo cuando lo necesites.

Necesitas Docker, un programa que ejecuta contenedores. La primera vez se descargan varias imágenes de internet. ctlptl envía a sus desarrolladores estadísticas de uso anonimizadas si no lo desactivas; esta guía lo hace antes de usarlo.

## Prepara Docker y kubectl

`kubectl` es el programa que habla con el clúster. En Debian viene en el paquete `kubernetes-client`. Ubuntu no lo tiene en sus repositorios: sigue la [guía de instalación de Kubernetes](https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/).

```sh
sudo apt-get update
sudo apt-get install -y docker.io kubernetes-client
sudo usermod -aG docker "$(id -un)"
mkdir -p ~/k3d-demo && cd ~/k3d-demo
```

`usermod` te permite usar Docker sin `sudo`. Pertenecer a ese grupo equivale a tener permisos de administrador. El cambio tiene efecto en el siguiente inicio de sesión: cierra la sesión, vuelve a entrar y regresa a `~/k3d-demo` antes de continuar.

## Crea un clúster

Esta orden crea un clúster llamado `dev` con un solo nodo. Con `-p`, el puerto 8080 de tu equipo lleva al puerto 80 del balanceador del clúster, la pieza que recibe el tráfico de fuera. `--wait` espera a que el clúster haya arrancado.

```sh
k3d cluster create dev -p "8080:80@loadbalancer" --wait
kubectl get nodes
```

```text
NAME               STATUS   ROLES           AGE   VERSION
k3d-dev-server-0   Ready    control-plane   9s   v1.35.5+k3s1
```

k3d además agrega el clúster a la configuración de `kubectl` y lo deja seleccionado, con el nombre `k3d-dev`.

## Publica una aplicación y ábrela

Estas órdenes arrancan un servidor web, le dan un nombre interno (un servicio) y lo publican con una regla de entrada (ingress), que envía las peticiones web a ese servicio:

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

La primera vez, la ruta puede tardar un poco en funcionar; las opciones `--retry` hacen que `curl` vuelva a intentarlo en vez de fallar.

## Prueba una imagen tuya sin publicarla

Construye una imagen con Docker y cópiala al clúster con `k3d image import`; `-c` indica en qué clúster. Después cambia la imagen del despliegue.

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

Usa una etiqueta concreta, como `dev`. Con `latest`, o sin etiqueta, Kubernetes intenta descargar la imagen de internet y no usa la copia que importaste.

## Detén, reanuda y borra

Un clúster detenido conserva su contenido y deja de usar procesador y memoria:

```sh
k3d cluster stop dev
k3d cluster start dev
k3d cluster list
```

```text
NAME   SERVERS   AGENTS   LOADBALANCER
dev    1/1       0/0      true
```

Borrar elimina el clúster y todo lo que desplegaste en él, sin pedir confirmación:

```sh
k3d cluster delete dev
```

## Describe el entorno con ctlptl

Desactiva primero las estadísticas de uso. La elección queda guardada para tu usuario:

```sh
ctlptl analytics opt out
```

Con ctlptl el entorno queda en un archivo que puedes guardar junto a tu código. Este pide un registro en el puerto 5005 y un clúster de k3d conectado a él. Con `product: k3d`, el nombre del clúster debe empezar por `k3d-`.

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

`ctlptl apply` se puede repetir: crea lo que falte y conserva lo que ya existe, aunque siempre escriba `created`. El registro tiene dos direcciones. Desde tu equipo subes a `localhost:5005`; desde el clúster se llama `dev-registry:5000`.

```sh
docker tag hello:dev localhost:5005/hello:1
docker push localhost:5005/hello:1
kubectl create deployment hello --image=dev-registry:5000/hello:1
kubectl rollout status deployment/hello
```

Cuando ya no lo necesites, el mismo archivo elimina el clúster y el registro, sin preguntar:

```sh
ctlptl delete -f cluster.yaml
```

Las imágenes que subiste siguen en el disco, en un volumen de Docker sin nombre. `docker volume prune` borra todos los volúmenes de ese tipo que ningún contenedor use, también los de otros proyectos, y pregunta antes.

## Problemas comunes

**`port is already allocated` o `address already in use` al crear un clúster.** Otro contenedor o programa usa ese puerto. k3d deshace lo que había creado. Elige otro, por ejemplo `-p "8081:80@loadbalancer"`, o borra el clúster anterior.

**El pod se queda en `ErrImagePull` o `ImagePullBackOff` con una imagen de `localhost:5005`.** Dentro del clúster, `localhost` es el propio nodo. Usa `dev-registry:5000` en tus manifiestos.

**El mismo error con una imagen importada.** Comprueba que la etiqueta no sea `latest` y que la importaste en el clúster correcto con `-c`.

**`kubectl version` avisa de la diferencia de versiones.** Debian trae un `kubectl` más antiguo que el clúster. Las órdenes básicas funcionan; si algo falla, instala una versión más cercana siguiendo la guía de Kubernetes.

## Para seguir

- [Documentación de k3d](https://k3d.io/), en inglés, con archivos de configuración, registros y volúmenes.
- [Documentación de ctlptl](https://github.com/tilt-dev/ctlptl), con otros tipos de clúster, como kind o minikube.
