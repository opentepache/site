---
title: Pasa un archivo de Compose a Kubernetes con kompose
description: Convierte tu compose.yaml en manifiestos de Kubernetes con kompose y revísalos con kubeconform antes de aplicarlos.
packages: [kompose, kubeconform]
tested: {kompose: 1.39.0, kubeconform: 0.8.0}
updated: 2026-12-28
---
Si tu aplicación ya arranca con Docker Compose y quieres llevarla a Kubernetes, tienes que escribir archivos nuevos, llamados manifiestos, que describen cada pieza. kompose escribe una primera versión a partir de tu `compose.yaml`. kubeconform comprueba que esos archivos tengan la forma que Kubernetes espera, sin necesidad de un clúster.

No necesitas Docker ni un clúster. Para validar sí necesitas conexión: kubeconform descarga de repositorios en GitHub los esquemas, que describen cada tipo de recurso. Tus manifiestos no se envían a ningún sitio.

## Prepara un archivo de ejemplo

El ejemplo tiene un servidor web y una caché Redis que guarda sus datos en un volumen.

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

## Convierte el archivo

`-o k8s/` escribe un archivo por recurso en esa carpeta. `--with-kompose-annotation=false` omite las notas sobre el programa y su versión que kompose agregaría a cada manifiesto.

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

Un Deployment mantiene en marcha las copias de un contenedor. Un Service les da un nombre y una dirección fijos. Un PersistentVolumeClaim pide espacio en disco.

La conversión también muestra este aviso:

```text
WARN Service "cache" won't be created because 'ports' is not specified
```

En Compose, los servicios se ven por su nombre sin hacer nada más. En Kubernetes hace falta un Service para eso, y kompose solo lo crea si conoce el puerto. El aviso sobre `:/data` que aparece a continuación se refiere al volumen con nombre y no detiene la conversión.

## Declara los puertos internos

`expose` indica un puerto que usan los demás servicios, sin abrirlo hacia fuera. Agrégalo a `cache` y convierte otra vez. kompose sobrescribe los archivos de `k8s/`, así que haz los cambios a mano cuando hayas terminado de convertir.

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

Ahora existe `cache-service.yaml`, y `web` puede llegar a `cache` por ese nombre. Lee los manifiestos antes de usarlos: kompose elige valores, como un disco de 100Mi, que quizá quieras cambiar.

## Revisa los manifiestos

`-strict` rechaza además los campos que no existen y las claves repetidas. `-summary` agrega un recuento al final. `-kubernetes-version` elige la versión en la que vas a desplegar.

```sh
kubeconform -strict -summary -kubernetes-version 1.35.0 k8s/
```

```text
Summary: 5 resources found in 5 files - Valid: 5, Invalid: 0, Errors: 0, Skipped: 0
```

También puedes revisar sin escribir archivos. `--stdout` envía los manifiestos a la salida, y el guion final indica a kubeconform que los lea de ahí:

```sh
kompose convert --stdout 2>/dev/null | kubeconform -strict -summary -
```

```text
Summary: 5 resources found parsing stdin - Valid: 5, Invalid: 0, Errors: 0, Skipped: 0
```

## Atrapa un error

Escribir mal el nombre de un campo es un descuido habitual. Esta copia cambia `replicas` por `replica`:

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

Sin `-strict` el error pasa. Cuando algo falla, kubeconform termina con estado de error, así que un script o un sistema de integración continua se detiene ahí.

Para usar los manifiestos en un clúster, aplícalos con `kubectl`:

```sh norun
kubectl apply -f k8s/
```

## Recursos que Kubernetes no trae

Las extensiones agregan sus propios tipos de recurso, y sus esquemas no están en la lista de siempre. Este es un certificado de cert-manager:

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

`-ignore-missing-schemas` lo salta en vez de fallar. Para revisarlo de verdad, agrega con `-schema-location` un lugar que tenga su esquema; `default` conserva los habituales. Esta dirección es una colección de esquemas mantenida por la comunidad:

```sh
kubeconform -summary -schema-location default -schema-location 'https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json' cert.yaml
```

```text
Summary: 1 resource found in 1 file - Valid: 1, Invalid: 0, Errors: 0, Skipped: 0
```

Si validas a menudo, `-cache` con una carpeta que ya exista guarda los esquemas descargados.

## Problemas comunes

**La aplicación no encuentra otro servicio por su nombre.** Busca el aviso `Service … won't be created` y agrega `ports` o `expose` a ese servicio.

**kubeconform toma una opción como si fuera un archivo.** Responde `no such file or directory` con el nombre de la opción. Escribe todas las opciones antes de los archivos.

**`missing 'kind' key`.** Le pasaste un archivo que no es un manifiesto, como `compose.yaml`. Indícale la carpeta con los archivos convertidos.

**`--error-on-warning` detiene la conversión.** kompose trata cualquier aviso como fallo, incluido el del volumen de este ejemplo. No la uses si tu archivo no se convierte sin avisos.

## Para seguir

- [Documentación de kompose](https://kompose.io/), en inglés, con las etiquetas que ajustan la conversión.
- [Documentación de kubeconform](https://github.com/yannh/kubeconform), con todas sus opciones y formas de obtener esquemas.
