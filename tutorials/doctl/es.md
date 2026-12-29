---
title: Gestiona DigitalOcean desde la terminal con doctl
description: Revisa la definición de una app, conecta tu cuenta, lista recursos con las columnas que quieras y crea o borra un servidor.
packages: [doctl]
tested: {doctl: 2.20.0}
updated: 2026-12-28
---
doctl es el cliente de terminal de DigitalOcean, un proveedor de nube. Sirve para crear servidores, desplegar aplicaciones y ver lo que tienes en marcha sin abrir el panel web, y permite poner esos pasos en un script.

Esta guía es para quien empieza a usarlo. Puedes revisar la definición de una app sin cuenta. Para todo lo demás necesitas una cuenta de DigitalOcean y conexión a internet: las órdenes envían tus peticiones a DigitalOcean, y los recursos que creas se te cobran.

## Prepara un ejemplo

App Platform es el servicio de DigitalOcean que construye y ejecuta una aplicación a partir de un repositorio. Se describe en un archivo llamado especificación (spec). Crea uno en una carpeta nueva:

```sh
mkdir -p ~/doctl-demo && cd ~/doctl-demo
cat > app.yaml <<'EOF'
name: web-demo
region: fra
services:
  - name: web
    git:
      repo_clone_url: https://example.com/demo.git
      branch: main
    instance_count: 1
    http_port: 8080
EOF
```

## Revisa una especificación sin cuenta

`apps spec validate` con `--schema-only` comprueba que los campos existen y tienen el tipo correcto. No se comunica con DigitalOcean, así que funciona antes de iniciar sesión. Si el archivo está bien, lo devuelve con las claves ordenadas:

```sh
doctl version
doctl apps spec validate app.yaml --schema-only
```

```text
doctl version 2.20.0-release
API endpoint: https://api.digitalocean.com/
name: web-demo
region: fra
services:
- git:
    branch: main
    repo_clone_url: https://example.com/demo.git
  http_port: 8080
  instance_count: 1
  name: web
```

Una clave mal escrita aparece con su nombre:

```sh
sed 's/http_port/http_prot/' app.yaml > typo.yaml
doctl apps spec validate typo.yaml --schema-only
```

```text
Error: parsing app spec: json: unknown field "http_prot"
→ run doctl apps spec validate --help
```

Esta revisión no confirma que el repositorio exista ni que los valores tengan sentido para el servicio.

## Conecta tu cuenta

Crea un token de API en el panel de control de DigitalOcean. Un token es una contraseña larga para programas: dale solo los permisos que necesites y no lo pegues dentro de una orden, donde quedaría en el historial de la shell. `auth init` lo pide y oculta lo que escribes.

Un contexto es una cuenta guardada con el nombre que elijas, aquí `work`. `switch` lo deja como predeterminado y `account get` confirma que el token funciona:

```sh norun
doctl auth init --context work
doctl auth switch --context work
doctl auth list
doctl account get
```

El token se guarda como texto sin cifrar en `~/.config/doctl/config.yaml`, que solo tu usuario puede leer. No copies ese archivo a un repositorio. Para iniciar sesión desde el navegador, sin crear un token, usa `doctl auth login --context work` en lugar de `auth init`.

## Lista lo que tienes

Los servidores se llaman Droplets. `--format` elige las columnas, `--no-header` quita los títulos para que otro programa lea las líneas y `-o json` devuelve todos los campos:

```sh norun
doctl compute droplet list
doctl compute droplet list --format ID,Name,PublicIPv4,Status
doctl compute droplet list --format Name,PublicIPv4 --no-header
doctl compute droplet list -o json
```

Los demás recursos se usan de forma parecida: el nombre del recurso y después una acción, como `doctl kubernetes cluster list` o `doctl databases list`. Añade `--help` en cualquier nivel para ver lo que sigue.

## Crea y borra un Droplet

Un Droplet necesita un tamaño y una imagen, y conviene elegir la región y una clave SSH. Estas órdenes muestran los valores válidos:

```sh norun
doctl compute region list
doctl compute size list --format Slug,Memory,VCPUs,PriceMonthly
doctl compute image list-distribution --format Slug,Name
doctl compute ssh-key list
```

Al crear un Droplet empieza un cobro que dura hasta que lo borras, no hasta que lo apagas. Sustituye `12345678` por el ID o la huella de tu clave. `--wait` retiene la terminal hasta que el servidor esté listo:

```sh norun
doctl compute droplet create demo-1 --region fra1 --size s-1vcpu-1gb \
  --image debian-13-x64 --ssh-keys 12345678 --wait
```

Borrar destruye el servidor y su disco, y no se puede deshacer. Mira antes la lista. doctl pide confirmación antes de hacerlo:

```sh norun
doctl compute droplet delete demo-1
```

`--force` salta la pregunta. Resérvalo para scripts que ya hayas probado.

## Despliega la aplicación

`propose` pide a DigitalOcean que revise la especificación y estime el coste mensual sin crear nada. `create` sí crea la aplicación, y puede generar cobros. Antes cambia `repo_clone_url` por tu repositorio:

```sh norun
doctl apps propose --spec app.yaml
doctl apps create --spec app.yaml --wait
```

Para un repositorio privado, o uno de GitHub o GitLab conectado a tu cuenta, la especificación usa otros campos. La documentación enlazada abajo los describe.

## Problemas comunes

**Dice que hace falta un token de acceso.** No has iniciado sesión o el contexto actual no tiene token:

```sh
doctl compute droplet list
```

```text
Error: Unable to initialize DigitalOcean API client: access token is required. (hint: run 'doctl auth init')
```

Ejecuta `doctl auth init` o mira cuál es el contexto elegido con `doctl auth list`.

**Un script no puede responder a las preguntas.** La petición del token en `auth init` y la confirmación de `delete` necesitan una terminal. En un script, toma el token del almacén de secretos de tu sistema, ponlo en la variable `DIGITALOCEAN_ACCESS_TOKEN` y añade `--context default` a cada orden. Con cualquier otro contexto, como `work`, doctl ignora la variable y usa el token guardado. Añade `--force` solo a los borrados que quieras hacer.

**La orden actúa en una cuenta distinta de la que esperabas.** Manda el contexto predeterminado. Compruébalo con `doctl auth list` o añade `--context` con el nombre a una orden concreta.

## Para seguir

- [Documentación de doctl](https://docs.digitalocean.com/reference/doctl/), en inglés, con la referencia de cada orden.
- [Referencia de la especificación de apps](https://docs.digitalocean.com/products/app-platform/reference/app-spec/), en inglés.
- [Código fuente y notas de cada versión](https://github.com/digitalocean/doctl).
