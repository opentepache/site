---
title: Busca archivos y texto en la terminal con television
description: Filtra archivos, líneas con TODO y ramas de Git con tv, con vista previa, canales propios y atajos para Bash.
packages: [television]
tested: {television: 0.15.9}
updated: 2026-12-30
---
`television`, cuya orden es `tv`, es un buscador interactivo: muestra una lista, la filtra mientras escribes, enseña una vista previa y, al pulsar Enter, imprime lo que elegiste. Cada lista se llama canal: hay uno de archivos, otro de ramas de Git y los que tú definas.

Esta guía es para quien busca cosas en la terminal y quiere pasarlas a otra orden.

## Prepara los programas y unos archivos de prueba

Los canales usan otros programas para listar y mostrar. Instala con APT `fdfind` (paquete `fd-find`), que lista archivos; `batcat` (paquete `bat`), que los muestra con colores, y `rg` (paquete `ripgrep`), que busca texto.

```sh
sudo apt-get install -y fd-find bat ripgrep
```

Crea una carpeta con dos archivos pequeños.

```sh
mkdir -p ~/tv-demo/src ~/tv-demo/docs && cd ~/tv-demo
printf 'def login(user):\n    # TODO: revisar la clave\n    return True\n' > src/app.py
printf '# Notes\nTODO: escribir el manual\n' > docs/notes.md
```

## Adapta el canal de archivos a Debian

El canal `files` incluido llama a `fd` y `bat`, pero en Debian y Ubuntu esas órdenes se llaman `fdfind` y `batcat`. Define un canal con el mismo nombre y se usará el tuyo. `source` produce la lista, `preview` muestra el elemento marcado y `{}` se sustituye por él.

```sh
mkdir -p ~/.config/television/cable
cat > ~/.config/television/cable/files.toml <<'EOF'
[metadata]
name = "files"
description = "Archivos de la carpeta actual"
requirements = ["fdfind", "batcat"]

[source]
command = "fdfind --type f"

[preview]
command = "batcat --color=always --style=numbers '{}'"
EOF
```

Ahora abre `tv`, que usa `files` si no nombras otro canal, o entrega el archivo elegido a otra orden. En el segundo caso elige un solo archivo: `less` tomaría varios como un único nombre. Si sales sin elegir, recibe un nombre vacío y avisa de que el archivo no existe.

```sh norun
tv
less "$(tv files)"
```

| Tecla | Qué hace |
| --- | --- |
| Escribir | Filtra la lista sin exigir las letras seguidas |
| ↑ y ↓ | Cambia el elemento marcado |
| Enter | Elige y sale |
| Tab | Marca el elemento y pasa al siguiente, para elegir varios |
| Ctrl+T | Abre la lista de canales |
| Ctrl+O | Oculta o muestra la vista previa |
| Ctrl+H | Muestra la ayuda de teclas |
| Esc | Sale sin elegir |

## Filtra cualquier lista

`tv` también acepta lo que le llega por una tubería, o la salida de la orden que indiques con `--source-command`. La opción `--take-1` elige el primer elemento sin abrir la pantalla, útil para probar. En un script, si no le pasas nada por una tubería, añade `< /dev/null`: así `tv` no lee la entrada del propio script.

```sh
printf 'staging\nproduction\n' | tv --take-1
tv --source-command 'fdfind -e md' --take-1 < /dev/null
```

```text
staging
docs/notes.md
```

Sin esa opción eliges tú. Con `--preview-command` añades la vista previa.

```sh norun
printf 'staging\nproduction\n' | tv
tv --source-command 'fdfind -e md' --preview-command "batcat --color=always '{}'"
```

## Crea un canal para tus pendientes

Este canal junta las líneas con `TODO` de la carpeta. `rg` entrega cada una como `archivo:línea:texto`. La plantilla `{split:\::0}` toma el primer trozo separado por `:`, y `{split:\::1}` el segundo. `output` decide qué se imprime al elegir, y `offset` lleva la vista previa a esa línea.

```sh
cat > ~/.config/television/cable/todo.toml <<'EOF'
[metadata]
name = "todo"
description = "Líneas con TODO"
requirements = ["rg", "batcat"]

[source]
command = "rg --sort path --line-number --no-heading TODO"
output = "{split:\\::0}:{split:\\::1}"

[preview]
command = "batcat --color=always --style=numbers --highlight-line '{split:\\::1}' '{split:\\::0}'"
offset = "{split:\\::1}"
EOF
tv todo --take-1 < /dev/null
```

```text
docs/notes.md:2
```

Con eso puedes abrir el archivo justo en la línea elegida. `${choice%:*}` es el nombre y `${choice##*:}` el número.

```sh norun
choice=$(tv todo)
less "+${choice##*:}" "${choice%:*}"
```

## Llámalo desde la línea de órdenes

`tv init bash` genera los atajos para Bash. Añádelo al final de `~/.bashrc` y abre una terminal nueva.

```sh
echo 'eval "$(tv init bash)"' >> ~/.bashrc
```

En Zsh es `eval "$(tv init zsh)"` en `~/.zshrc`, y en Fish, `tv init fish | source` en `config.fish`.

| Tecla | Qué hace |
| --- | --- |
| Ctrl+T | Busca con el canal que corresponde a lo que ya escribiste |
| Ctrl+R | Busca en el historial, en lugar de la búsqueda de Bash |

Escribe `cat ` y pulsa Ctrl+T para elegir un archivo. En un repositorio de Git, `git switch ` seguido de Ctrl+T ofrece las ramas. Lo elegido se escribe en la línea y no se ejecuta hasta que pulses Enter.

## Problemas comunes

**Se cierra con «television had a problem and crashed» al escribir.** Le ocurría a la primera revisión de este paquete (`0.15.9-0~tepache1`) en equipos con 3 procesadores o menos. Comprueba la tuya con `dpkg -s television` y actualiza el paquete con APT.

**La lista o la vista previa muestran `fd: command not found` o `bat: command not found`.** El canal usa los nombres originales de esos programas. Redefínelo como el canal `files` de arriba, con `fdfind` y `batcat`.

**Ctrl+R no muestra lo que acabas de ejecutar.** El canal lee `~/.bash_history`, y Bash suele escribir ahí al cerrar la sesión. Ejecuta `history -a` para guardarlo antes.

**APT propone quitar `treeviewx`.** Ese paquete también instala una orden `tv`, así que no pueden estar los dos a la vez.

## Para seguir

- [La documentación de television](https://alexpasmantier.github.io/television/), con los canales y los ajustes (en inglés).
- Ejecuta `tv list-channels` para ver los canales disponibles y `tv --help` para las opciones.
