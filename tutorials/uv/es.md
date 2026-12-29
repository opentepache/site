---
title: Gestiona proyectos y herramientas de Python con uv
description: Crea un proyecto de Python, agrega dependencias, reconstruye su entorno, ejecuta scripts y herramientas e instala otras versiones con uv.
packages: [uv]
tested: {uv: 0.14.0}
updated: 2026-12-28
---
uv crea proyectos de Python, instala sus bibliotecas, ejecuta programas de terminal escritos en Python y descarga el propio Python. Hace el trabajo que quizá conozcas de pip, venv, pipx y pyenv, y guarda un registro exacto de lo que instaló.

Esta guía es para quien escribe o ejecuta Python. No necesitas tener Python instalado: si no hay ninguno, uv descarga uno. Por eso necesita conexión a la red y baja archivos de dos sitios: Python, de los servidores de Astral, la empresa que hace uv; las bibliotecas y herramientas, de PyPI, el índice público de paquetes de Python.

## Crea un proyecto

`uv init` crea una carpeta con un `pyproject.toml`, donde se describe el proyecto, un módulo inicial y una orden con el nombre del proyecto. `uv run` ejecuta esa orden dentro del entorno propio del proyecto:

```sh
mkdir -p ~/uv-demo && cd ~/uv-demo
uv init weather
cd weather
cat src/weather/__init__.py
uv run weather
```

```text
Downloading cpython-3.15.3-linux-x86_64-gnu (download) (32.6MiB)
 Downloaded cpython-3.15.3-linux-x86_64-gnu (download)
Initialized project `weather` at `/home/ana/uv-demo/weather`
def main() -> None:
    print("Hello from weather!")
Using CPython 3.15.3
Creating virtual environment at: .venv
…
Hello from weather!
```

El entorno es la carpeta `.venv`: un juego de bibliotecas solo para este proyecto. No hace falta activarlo si usas `uv run`. La versión de Python que recibas puede ser otra.

## Agrega bibliotecas

`uv add` anota la biblioteca en `pyproject.toml` y la instala. `--dev` marca las que solo necesitas mientras desarrollas, como una herramienta de pruebas. `uv tree` muestra qué depende de qué:

```sh
uv add requests
cat > src/weather/__init__.py <<'EOF'
import requests


def main() -> None:
    print("requests", requests.__version__)
EOF
uv run weather
uv add --dev pytest
uv tree
```

```text
…
requests 2.34.2
…
weather v0.1.0
├── requests v2.34.2
│   ├── certifi v2026.11.20
│   ├── charset-normalizer v3.5.3
│   ├── idna v3.22
│   └── urllib3 v2.8.1
└── pytest v9.2.0 (group: dev)
    ├── iniconfig v2.3.1
    ├── packaging v26.4
    ├── pluggy v1.7.0
    └── pygments v2.21.1
```

`uv remove` quita una biblioteca; agrega `--dev` si la añadiste así.

## Reconstruye el entorno

`uv.lock` registra la versión exacta de cada biblioteca. Guárdalo en el repositorio junto al código y no lo edites a mano. Con él, el entorno se puede rehacer en cualquier momento. Esto borra `.venv`, que solo contiene lo que instaló uv, y lo crea de nuevo:

```sh
rm -rf .venv
uv sync
uv lock --check
```

`uv lock --check` falla si `pyproject.toml` cambió y `uv.lock` no, útil en una revisión automática.

## Ejecuta un script suelto

Un script no necesita un proyecto. `uv add --script` escribe sus requisitos como comentarios al inicio del archivo y `uv run` los prepara antes de ejecutarlo:

```sh
cd ~/uv-demo
cat > hello.py <<'EOF'
from rich import print

print("[green]ready[/green]")
EOF
uv add --script hello.py rich
head -6 hello.py
uv run hello.py
```

```text
…
# /// script
# requires-python = ">=3.15"
# dependencies = [
#     "rich>=15.0.0",
# ]
# ///
…
ready
```

Puedes enviar ese archivo a otra persona y `uv run` funciona igual.

## Usa herramientas de terminal

`uvx` descarga una herramienta y la ejecuta una vez, sin añadirla a ningún proyecto. `uv tool install` la conserva, cada una en su propio entorno. Sus órdenes quedan en `~/.local/bin`, así que esa carpeta debe estar en tu `PATH`:

```sh
uvx cowsay -t "hello from uvx"
uv tool install httpie
export PATH="$HOME/.local/bin:$PATH"
http --version
uv tool list
```

```text
  ______________
| hello from uvx |
  ==============
…
Installed 3 executables: http, httpie, https
…
3.2.4
httpie v3.2.4
- http
- httpie
- https
```

La línea con `export` dura hasta que cierras la terminal. Para dejarlo fijo, abre una terminal nueva y ejecuta `uv tool update-shell`, que modifica los archivos de configuración de tu shell. En la actual no cambia nada, porque la carpeta ya está en `PATH`. Quita una herramienta con `uv tool uninstall httpie`.

## Instala otra versión de Python

`uv python install` descarga una versión junto a las que ya tienes, sin tocar el Python del sistema. `--python` la elige para una ejecución:

```sh
uv python install 3.12
uv run --python 3.12 python --version
uv python list --only-installed
```

```text
…
Python 3.12.16
cpython-3.15.3-linux-x86_64-gnu     /home/ana/.local/share/uv/python/cpython-3.15-linux-x86_64-gnu/bin/python3.15
cpython-3.12.16-linux-x86_64-gnu    /home/ana/.local/bin/python3.12 -> /home/ana/.local/share/uv/python/cpython-3.12-linux-x86_64-gnu/bin/python3.12
cpython-3.12.16-linux-x86_64-gnu    /home/ana/.local/share/uv/python/cpython-3.12-linux-x86_64-gnu/bin/python3.12
```

Dentro de un proyecto, `requires-python` en `pyproject.toml` limita las versiones que puedes elegir, así que ejecuta esto desde la carpeta de arriba.

## Problemas comunes

**`uv pip install` no encuentra un entorno.** `uv pip` imita a pip y, fuera de un proyecto, no instala en el Python del sistema:

```sh
uv pip install six
```

```text
error: No virtual environment found; run `uv venv` to create an environment, or pass `--system` to install into a non-virtual environment
```

Crea antes uno en la carpeta actual:

```sh
uv venv
uv pip install six
```

**`uv self update` no funciona.** El paquete se actualiza con APT, junto con el resto del sistema:

```sh
uv self update
```

```text
error: Self-update is only available for uv binaries installed via the standalone installation scripts.
…
```

**El disco se llena.** uv guarda las descargas en una caché para no bajarlas dos veces. `uv cache dir` muestra dónde está, `uv cache prune` borra lo que no se usa y `uv cache clean` la vacía.

## Para seguir

- [Documentación de uv](https://docs.astral.sh/uv/), con guías de proyectos, scripts y herramientas.
- `uv help` seguido de una orden muestra su manual completo, por ejemplo `uv help add`.
