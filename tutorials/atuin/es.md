---
title: Busca en el historial de tu shell con Atuin
description: Guarda cada orden con su carpeta y su resultado, búscala desde Bash, deja fuera lo privado y sincroniza el historial entre equipos.
packages: [atuin]
tested: {atuin: 18.29.0}
updated: 2026-12-28
---
Atuin guarda tu historial de órdenes en una base de datos local. De cada una anota además la carpeta donde la ejecutaste, cuánto tardó y si falló, y puedes buscar por cualquiera de esos datos.

Esta guía es para quien suele buscar una orden que ejecutó hace días. Usa Bash. Todo funciona en tu equipo sin cuenta; solo la última tarea, sincronizar entre equipos, la necesita. De forma predeterminada Atuin además se conecta a su servidor para ver si hay una versión nueva. La preparación de abajo lo desactiva, porque de las actualizaciones ya se ocupa APT.

## Prepara Atuin

Crea una carpeta de práctica, desactiva la comprobación de versiones y carga Atuin desde `~/.bashrc`:

```sh
mkdir -p ~/atuin-demo/project && cd ~/atuin-demo
atuin config set update_check false
echo 'eval "$(atuin init bash)"' >> ~/.bashrc
source ~/.bashrc
```

En Zsh la línea es `eval "$(atuin init zsh)"` y en Fish, `atuin init fish | source`. Tus ajustes quedan en `~/.atuin/config.toml`, un archivo que explica cada opción en un comentario.

Para traer órdenes anteriores, Atuin puede importar el archivo de historial de tu shell; `atuin import auto` lo hace con el tuyo. Aquí, para que los resultados sean predecibles, ocupa su lugar un archivo pequeño de ejemplo. `HISTFILE` indica a la importación qué archivo leer:

```sh
cat > sample_history <<'EOF'
sudo apt update
git status
docker compose up -d
git log --oneline
ssh ana@192.0.2.10
git status
EOF
HISTFILE=~/atuin-demo/sample_history atuin import bash
```

Las órdenes importadas no tienen carpeta ni resultado, porque el historial de Bash no los guarda.

## Busca mientras escribes

En la línea de órdenes, pulsa Ctrl-R. Atuin abre la lista de tus órdenes, con la más reciente abajo. Escribe unas letras para acortarla.

| Tecla | Qué hace |
|---|---|
| Ctrl-R | Abre la búsqueda; dentro, alterna entre todo el historial, este equipo, esta sesión y otros |
| Arriba, Abajo | Recorre los resultados |
| Enter | Ejecuta la orden marcada |
| Tab | La deja en la línea para que la corrijas antes |
| Esc | Cierra la búsqueda |

Ten presente que Enter ejecuta la orden de inmediato. Usa Tab cuando quieras revisarla. Atuin también abre esta búsqueda con la flecha Arriba; si prefieres el comportamiento de siempre, ejecuta `atuin config set bind_up_arrow false` y abre una terminal nueva.

La misma búsqueda funciona como una orden más, de modo que puedes usar el resultado en otra parte. `--cmd-only` imprime solo las órdenes, de la más antigua a la más reciente, y `--search-mode prefix` conserva las que empiezan por el texto:

```sh
atuin search --search-mode prefix --cmd-only "git "
```

```text
git log --oneline
git status
```

Para ver qué órdenes usas más, pide las estadísticas. Imprime una barra por cada una de las más usadas y después el total y cuántas son distintas:

```sh
atuin stats
```

## Encuentra órdenes por carpeta y resultado

Desde ahora Atuin registra lo que ejecutas, con su carpeta y su estado de salida. Pruébalo en una terminal; la línea de `ls` falla a propósito:

```sh norun
cd project
ls missing-file
echo build finished
cd ..
```

`--cwd` conserva lo que ejecutaste en una carpeta y `--exit`, lo que terminó con cierto estado. Un estado distinto de 0 significa que la orden falló.

```sh norun
atuin search --cwd ~/atuin-demo/project --cmd-only
atuin search --exit 2 --cmd-only
```

```text
ls missing-file
echo build finished
cd ..
ls missing-file
```

Las tres primeras líneas salen de la primera búsqueda y la última, de la segunda.

## Deja fuera las órdenes privadas

Atuin ya descarta las órdenes que contienen algunos tipos conocidos de claves de acceso. Puedes añadir tus propios patrones en `history_filter`. Supón que no quieres direcciones de servidores en el historial. El `sed` de abajo escribe el ajuste en la primera línea del archivo de configuración, así que las órdenes nuevas que empiecen por `ssh` ya no se guardan. `prune` quita además las que se guardaron antes, y `--dry-run` muestra primero cuáles, sin tocar nada:

```sh
sed -i '1i history_filter = ["^ssh "]' ~/.atuin/config.toml
atuin history prune --dry-run
```

```text
Found 1 entry to prune.
… ssh ana@192.0.2.10	0s
```

La línea empieza por la fecha, recortada aquí. Si la lista es la que esperas, bórralas:

```sh
atuin history prune
```

Los patrones son expresiones regulares. No cambian el archivo de historial de Bash. Para una sola orden no hace falta un patrón: escribe un espacio delante y Atuin no la guarda.

Para quitar algo una sola vez, sin añadir un patrón, búscalo primero:

```sh
atuin search --search-mode prefix --cmd-only "docker "
```

```text
docker compose up -d
```

La misma búsqueda con `--delete` borra todas las coincidencias y no se puede deshacer:

```sh
atuin search --search-mode prefix --delete "docker "
atuin search --search-mode prefix --cmd-only "docker "
```

La última búsqueda no imprime nada.

## Sincroniza entre equipos

Sincronizar es opcional. Sube tu historial, cifrado en tu equipo, al servidor de Atuin o a uno propio. Crea la cuenta en el primer equipo, imprime tu clave de cifrado y guárdala en un lugar seguro:

```sh norun
atuin register -u <username> -e <email>
atuin key
atuin sync
```

En el otro equipo, entra con el mismo usuario. Atuin pide la contraseña y la clave:

```sh norun
atuin login -u <username>
atuin sync
```

Sin la clave no se puede leer el historial sincronizado.

## Problemas comunes

**La búsqueda muestra muy pocas órdenes.** Atuin solo registra lo que ejecutas después de cargar su línea. Importa el historial anterior con `atuin import auto` y comprueba que la línea esté en `~/.bashrc`.

**No se guardan las órdenes de dentro de un script.** Atuin guarda la línea que escribes, como `bash build.sh`, y no lo que ejecuta el script. Tampoco registra nada en una shell cuya propia salida está redirigida a un archivo.

**Falta una orden en los resultados.** Mira el filtro que aparece abajo a la izquierda de la búsqueda. Con cualquier filtro distinto de `GLOBAL` solo ves una parte del historial; pulsa Ctrl-R hasta que diga `GLOBAL`.

## Para seguir

- [Documentación de Atuin](https://docs.atuin.sh/), con todas las opciones de la búsqueda y la configuración (en inglés).
- [Código fuente y notas de cada versión](https://github.com/atuinsh/atuin).
