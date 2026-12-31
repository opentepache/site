---
title: Actualiza todas tus herramientas de una vez con topgrade
description: Mira qué se va a actualizar antes de cambiar nada, elige qué partes ejecutar, añade tus propias tareas y guarda esas decisiones en un archivo.
packages: [topgrade]
tested: {topgrade: 18.0.0}
updated: 2026-12-30
---
Un equipo de trabajo recibe programas por varias vías: APT, Flatpak, gestores de paquetes de lenguajes, complementos del editor. `topgrade` busca las que tienes y ejecuta la orden de actualización de cada una, una tras otra.

Esta guía es para ti si mantienes tu equipo al día desde la terminal. Ten presente que son actualizaciones de verdad: también puede traer cambios de repositorios Git de ajustes y actualizar complementos. Empieza por la vista previa de abajo. Para los paquetes del sistema necesitas permisos de `sudo`, pero ejecuta `topgrade` con tu usuario normal: el programa llama a `sudo` cuando un paso lo requiere. Este paquete no se actualiza solo; las versiones nuevas llegan por APT.

## Mira qué haría

`--dry-run` muestra las órdenes sin ejecutarlas.

```sh
topgrade --dry-run
```

```text
―― 02:56:32 - System update ――
Dry running: /usr/bin/sudo /usr/bin/apt update
Dry running: /usr/bin/sudo /usr/bin/apt dist-upgrade
―― 02:56:32 - Summary ――
System update: OK
config-update: OK
```

Cada bloque es un paso. Tu lista depende de lo que tengas instalado. `config-update` está pensado para otras distribuciones y no hace nada en Debian ni en Ubuntu. `apt dist-upgrade` actualiza todo y, si hace falta, también instala o quita paquetes, así que lee lo que propone APT antes de aceptar.

Para saber por qué falta algo, añade `--show-skipped`. Aquí nos quedamos con dos líneas de una lista larga.

```sh
topgrade --dry-run --show-skipped | grep -E '^(Snap|Flatpak):'
```

```text
Snap: SKIPPED: Cannot find "snap" in PATH
Flatpak: SKIPPED: Cannot find "flatpak" in PATH
```

## Ejecuta solo lo que quieres

`--only` limita la ejecución a los pasos que nombres. `system` es el paso de los paquetes de tu distribución. `topgrade --only system` te pide confirmación, igual que APT. Si respondes que no, el paso cuenta como fallido; la pregunta que sale después se explica en los problemas comunes. La opción `--yes system` responde que sí en ese paso, de modo que la orden siguiente instala todas las actualizaciones pendientes sin preguntar.

```sh
topgrade --only system --yes system
```

```text
…
System update: OK
```

Lo contrario es `--disable`, que ejecuta todo menos los pasos que indiques. Para actualizar todo, ejecuta `topgrade` sin opciones. Los nombres de los pasos aparecen en `topgrade --help`.

## Guarda tus decisiones y añade tareas

Los ajustes están en `~/.config/topgrade.toml`, y `topgrade --edit-config` lo abre en tu editor. Para probar sin tocar el tuyo, este ejemplo usa otra carpeta: la variable `XDG_CONFIG_HOME` indica a `topgrade` que lea el archivo de ahí.

El archivo siguiente deja fuera el paso del sistema y añade una tarea tuya, la copia de respaldo de una carpeta de notas.

```sh
mkdir -p ~/topgrade-demo ~/notes
echo "buy coffee" > ~/notes/today.txt
cat > ~/topgrade-demo/topgrade.toml <<'EOT'
[misc]
disable = ["system"]

[commands]
"Back up notes" = "tar -czf ~/notes.tar.gz -C ~ notes"
EOT
XDG_CONFIG_HOME=~/topgrade-demo topgrade --dry-run
```

```text
―― 02:57:19 - Back up notes ――
Dry running: … -c 'tar -czf ~/notes.tar.gz -C ~ notes'
―― 02:57:19 - Summary ――
config-update: OK
Back up notes: OK
```

Tus tareas son órdenes de shell, así que añade solo las que entiendas. Ahora ejecuta esa tarea sola. Sobrescribe `~/notes.tar.gz` si ya existe.

```sh
XDG_CONFIG_HOME=~/topgrade-demo topgrade --only custom_commands
ls ~/notes.tar.gz
```

```text
…
Back up notes: OK
/home/ana/notes.tar.gz
```

Tu carpeta personal tendrá otro nombre. Cuando los ajustes te convenzan, copia en tu archivo las secciones que quieras.

## Limpia después de actualizar

`--cleanup` además retira restos. Míralo antes, porque puede borrar paquetes que APT ya no considera necesarios.

```sh
topgrade --only system --cleanup --dry-run
```

```text
…
Dry running: /usr/bin/sudo /usr/bin/apt clean
Dry running: /usr/bin/sudo /usr/bin/apt autoremove
…
```

`apt clean` vacía la carpeta de paquetes descargados. `apt autoremove` muestra lo que quitaría y pregunta antes de hacerlo, salvo que añadas también `--yes`.

## Problemas comunes

**Avisa sobre el usuario root.** Si lo inicias con `sudo`, aparece `Topgrade should not be run as root` y una pregunta. Responde `n` y ejecútalo sin `sudo`.

**Un paso falla y se queda esperando.** En una terminal pregunta `Retry? (y)es/(N)o/(s)hell/(q)uit`. Pulsa `n` para seguir con los demás pasos. En ejecuciones sin nadie delante, `--no-ask-retry` evita la pregunta.

```sh
printf '[commands]\n"Fails" = "false"\n' > ~/topgrade-demo/topgrade.toml
XDG_CONFIG_HOME=~/topgrade-demo topgrade --only custom_commands --no-ask-retry
```

```text
…
Fails: FAILED
```

La orden termina entonces con estado 1.

**Rechaza el nombre de un paso.** Un error al escribir detiene todo antes de que pase nada.

```sh
topgrade --only systme
```

```text
error: invalid value 'systme' for '--only <STEP>...'
…
  tip: a similar value exists: 'system'
…
```

## Para seguir

- [Documentación de topgrade](https://github.com/topgrade-rs/topgrade), con los pasos y cómo configurarlos.
- `topgrade --config-reference` imprime todos los ajustes con un comentario.
