---
title: Administra tus contenedores de Docker con lazydocker
description: Mira tus contenedores, lee sus logs, reinícialos y libera espacio en disco con lazydocker, sin escribir órdenes largas de Docker.
packages: [lazydocker]
tested: {lazydocker: 0.25.2}
updated: 2026-12-28
---
Trabajar con contenedores suele consistir en repetir `docker ps`, `docker logs` y `docker restart` y copiar nombres a mano. lazydocker reúne contenedores, imágenes, volúmenes y sus logs, es decir, sus mensajes, en una sola pantalla que se maneja con el teclado.

Necesitas Docker en marcha y, para el ejemplo, Docker Compose, que arranca varios contenedores a partir de un archivo y se usa como `docker compose`.

## Prepara un proyecto de ejemplo

Este bloque instala Docker y Compose en Debian 13. En Ubuntu el paquete de Compose se llama `docker-compose-v2`. Si ya tienes Docker funcionando, sáltalo.

```sh
sudo apt-get update
sudo apt-get install -y docker.io docker-compose
sudo usermod -aG docker "$(id -un)"
```

La última línea te permite usar Docker sin `sudo`. Equivale a dar permisos de administrador. Tiene efecto en el siguiente inicio de sesión: cierra la sesión y vuelve a entrar antes de continuar.

Crea un proyecto con un servidor web y un proceso que escribe una línea cada dos segundos:

```sh
mkdir -p ~/lazydocker-demo && cd ~/lazydocker-demo
cat > compose.yaml <<'EOF'
services:
  web:
    image: nginx:1.29-alpine
    ports:
      - "8081:80"
  worker:
    image: busybox:1.37
    init: true
    command: ["sh", "-c", "i=0; while true; do i=$$((i+1)); echo processed job $$i; sleep 2; done"]
EOF
docker compose up -d
```

## Ábrelo y muévete

Ejecútalo desde la carpeta del proyecto:

```sh norun
lazydocker
```

A la izquierda están los paneles de proyecto, servicios, contenedores sueltos, imágenes, volúmenes y redes. A la derecha ves el detalle de lo que tengas seleccionado.

| Tecla | Qué hace |
| --- | --- |
| `1` a `6` | Va a un panel; `2` son los servicios y `4` las imágenes |
| Flechas arriba y abajo | Recorre el panel |
| `[` y `]` | Pestaña anterior o siguiente de la parte derecha |
| Intro | Pasa a la parte derecha para recorrerla |
| `/` | Filtra la lista por texto |
| `+` | Amplía la vista |
| `x` | Menú con las acciones disponibles aquí |
| `q` | Sale |

No hace falta memorizar las teclas: `x` enumera las del panel en el que estás.

## Lee los logs y comprueba el estado

En el panel de servicios, `web` y `worker` aparecen con su estado, el uso de procesador y los puertos publicados. Selecciona `worker` y la parte derecha muestra sus mensajes a medida que llegan:

```text
processed job 1
processed job 2
processed job 3
```

Con `]` pasas a las otras pestañas: estadísticas de uso, variables de entorno, configuración y procesos en marcha. La tecla `m` muestra los logs en toda la terminal. Sal con `Ctrl+C` y después pulsa Intro.

## Detén, reinicia y entra en un contenedor

Con un servicio seleccionado:

| Tecla | Qué hace |
| --- | --- |
| `s` | Lo detiene, después de confirmar con `y` |
| `S` | Lo arranca de nuevo |
| `r` | Lo reinicia |
| `E` | Abre una shell dentro del contenedor; sal con `exit` y después Intro |
| `d` | Elimina los contenedores; pregunta si también los volúmenes |

Si detienes `worker`, su línea pasa a `exited`. Estas acciones son reales y afectan de inmediato a tus contenedores.

La tecla `u` levanta un solo servicio y aplica los cambios que hayas hecho en `compose.yaml` para él. `U` levanta todo el proyecto. `D` abre un menú para eliminarlo, con sus volúmenes o sin ellos.

## Libera espacio en disco

Las imágenes y los volúmenes que no se usan se acumulan. En el panel de imágenes (`4`) o el de volúmenes (`5`), `d` abre un menú para eliminar el elemento seleccionado. Una imagen eliminada se puede descargar o construir de nuevo; los datos de un volumen no se recuperan.

`b` abre las acciones en bloque, donde puedes eliminar lo que ningún contenedor usa, después de confirmar. Abarca solo las imágenes sin etiqueta, como las que quedan al reconstruir, y los volúmenes sin nombre. Para el resto, usa `d`. Mira primero lo que hay:

```sh
docker system df
```

`docker system df` muestra el espacio que ocupan imágenes, contenedores, volúmenes y caché de construcción, y cuánto se puede recuperar.

Cuando termines con el ejemplo, detén el proyecto y elimina sus contenedores:

```sh
docker compose down
```

## Problemas comunes

**Un recuadro de error dice `permission denied` sobre `/var/run/docker.sock`.** Tu usuario no puede hablar con Docker. Agrégalo al grupo `docker` como en la preparación y vuelve a iniciar sesión. `Cannot connect to the Docker daemon` significa que el servicio no está en marcha; `sudo systemctl start docker` lo arranca.

**No aparece el panel de servicios.** Solo se muestra si abres lazydocker en una carpeta con un archivo de Compose. En otro sitio solo ves el panel de contenedores.

**Los logs de un contenedor antiguo salen vacíos.** Por omisión solo se muestran los últimos 60 minutos. Cámbialo en `~/.config/lazydocker/config.yml`:

```yaml
logs:
  since: ""
```

## Para seguir

- [Documentación de lazydocker](https://github.com/jesseduffield/lazydocker), en inglés, con la lista de teclas y su uso.
- [Opciones de configuración](https://github.com/jesseduffield/lazydocker/blob/master/docs/Config.md), con órdenes propias y colores.
