---
title: Trabaja en tu código desde la terminal con maki
description: Conecta maki a un modelo, pídele cambios desde la terminal, limita lo que puede ejecutar y mira cuántos tokens gastaron tus sesiones.
packages: [maki]
tested: {maki: 0.8.3}
updated: 2026-12-28
---

`maki` es un agente de programación: describes una tarea y un modelo de lenguaje lee tus archivos,
los modifica y ejecuta órdenes para cumplirla. Funciona en la terminal, sobre la carpeta del proyecto
donde lo abres.

Necesitas una de estas cosas: una cuenta o una clave de API de un proveedor de modelos, o un servidor
de modelos en tu equipo. Con un proveedor externo, tus peticiones y las partes del código que el
agente lee se envían a esa empresa, y el uso puede tener costo. Las primeras secciones funcionan sin
ningún modelo.

## Prepara un proyecto de ejemplo

Esto crea un repositorio Git pequeño con un archivo de Python y un archivo de instrucciones:

```sh
mkdir -p ~/maki-demo
cd ~/maki-demo
git init -q
cat > inventory.py <<'EOF_PY'
"""Stock control."""
import json

LIMIT = 5


class Item:
    def __init__(self, name, stock):
        self.name = name
        self.stock = stock

    def is_low(self):
        return self.stock < LIMIT


def load(path):
    with open(path) as f:
        return [Item(**row) for row in json.load(f)]
EOF_PY
cat > AGENTS.md <<'EOF_MD'
# Demo rules
Use only the Python standard library.
EOF_MD
```

## Mira lo que lee el agente

Para ahorrar tokens, las unidades que cuentan los modelos, `maki` puede mirar el esquema de un
archivo antes de leerlo entero. Tú también puedes verlo:

```sh
maki index inventory.py
```

```text
module doc: [1]

imports: [2]
  json

consts:
  LIMIT = 5 [4]

fns:
  load(path) [16-18]

classes:
  Item [7-13]
    __init__(self, name, stock) [8-10]
    is_low(self) [12-13]
```

Los números entre corchetes son números de línea. Además, `maki` añade el `AGENTS.md` del proyecto a
las instrucciones que envía al modelo, así que escribe ahí las reglas que quieres que siga:

```sh
maki prompt | grep -A2 'Project instructions'
```

## Conecta un modelo

Hay dos caminos habituales. El primero es iniciar sesión en un proveedor, o poner su clave en una
variable de entorno como `ANTHROPIC_API_KEY` u `OPENAI_API_KEY`. Esta orden muestra un menú de
proveedores:

```sh norun
maki auth login
```

`maki auth status` dice cuáles están listos. La lista es larga, así que fíltrala por nombre. Una `✗`
roja indica que todavía no hay clave ni sesión iniciada:

```sh
maki auth status | grep openai
```

El segundo es un servidor local. Para Ollama, define `OLLAMA_HOST` con su dirección; para llama.cpp,
`LLAMA_CPP_HOST`:

```sh norun
export OLLAMA_HOST=http://localhost:11434
maki models
```

`maki models` imprime nombres con la forma `proveedor/modelo`. Elige uno con `-m`, o fija el modelo
por omisión en `~/.config/maki/init.lua`:

```lua
maki.setup({
    provider = { default_model = "ollama/your-model" },
})
```

## Pide cambios

El agente puede modificar sin preguntar los archivos de la carpeta donde lo abres. Antes, confirma tu
trabajo en Git: así podrás revisar los cambios con `git diff` y deshacerlos. Después abre `maki` y
escribe lo que necesitas:

```sh norun
cd ~/maki-demo
maki
```

| Tecla | Qué hace |
|---|---|
| Intro | Envía la petición |
| Ctrl+J | Añade una línea sin enviar |
| Tab | Cambia entre el modo de construcción y el modo plan, donde sus herramientas de edición solo pueden escribir el plan |
| Esc dos veces | Detiene la respuesta en curso |
| Ctrl+L | Elige otro modelo |
| Ctrl+C | Borra lo escrito, o sale si no hay nada |

Escribe `/help` y pulsa Intro para ver todas las teclas.

Para una sola pregunta, sin la pantalla completa, usa `-p`. Con `-c` sigues la última sesión de la
carpeta. Las dos usan el modelo por omisión, salvo que añadas `-m`:

```sh norun
maki -p "Explain what inventory.py does"
maki -c -p "Which part has no error handling?"
```

## Decide qué puede ejecutar

Por omisión, `maki` pregunta antes de ejecutar órdenes de la shell: `y` permite la orden una vez y
`n` la rechaza. Puedes escribir reglas fijas en
`~/.config/maki/permissions.toml`. Este ejemplo permite dos órdenes de Git y prohíbe `rm`.
Sobrescribe el archivo, así que si ya tienes uno, añade las líneas a mano:

```sh
mkdir -p ~/.config/maki
cat > ~/.config/maki/permissions.toml <<'EOF_TOML'
[bash]
allow = ["git status *", "git diff *"]
deny = ["rm *"]
EOF_TOML
```

Una regla `deny` se aplica incluso con `--yolo`, la opción que se salta las preguntas. Con `-p` no
hay nadie que responda, así que lo que necesitaría una pregunta se rechaza, salvo que una regla lo
permita. Las reglas comparan el principio de la orden: `rm *` no detiene `find . -delete`.

## Revisa tus sesiones y el consumo

`maki` guarda cada conversación. Estas órdenes listan las de la carpeta actual y suman sus tokens por
mes y modelo:

```sh
maki session list
maki usage
```

```text
No sessions found in this directory (try --global)
No usage found
…
```

Cuando ya hayas usado un modelo, la primera muestra el identificador de cada sesión, que puedes
reabrir con `maki -r` seguido de ese identificador.

## Problemas comunes

**Dice que no hay ningún proveedor disponible.** `maki` no encontró ninguna clave, ninguna sesión
iniciada ni un modelo por omisión. Un servidor local también necesita `-m` o un modelo por omisión.
Así se ve un primer intento:

```sh
maki -p "hello"
```

```text
✖ no provider available - set an API key (e.g. ANTHROPIC_API_KEY), run `maki auth login`, or use -m to specify a model
…
```

**`maki auth status | head` termina con un mensaje de fallo.** `maki` no soporta que la tubería se
cierre antes de tiempo. Muestra la lista completa o fíltrala con `grep`.

**Hay una versión más nueva.** Actualízalo con APT, como el resto del sistema. No uses `maki update`
ni `maki rollback`: están pensadas para reemplazar el programa por su cuenta, fuera de APT.

## Para seguir

- [Documentación oficial](https://maki.sh/docs/)
- [Proveedores de modelos](https://maki.sh/docs/providers/)
- [Reglas de permisos](https://maki.sh/docs/permissions/)
