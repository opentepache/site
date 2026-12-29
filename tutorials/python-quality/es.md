---
title: Revisa y formatea código Python con ruff y ty
description: Encuentra errores, corrige y formatea archivos Python con ruff, revisa sus tipos con ty y guarda los ajustes en pyproject.toml.
packages: [ruff, ty]
tested: {ruff: 0.17.8, ty: 1.5.0}
updated: 2026-12-28
---
Python no se queja de un texto donde iba un número, o de un resultado que puede ser `None`, hasta que ejecuta esa línea. De los restos, como una variable sin usar, no avisa nunca. Dos programas de los mismos autores encuentran estos problemas sin ejecutar tu código. ruff es un linter (busca código sospechoso) y un formateador (deja el código con un mismo estilo). ty es un comprobador de tipos: compara los tipos que declaras con los valores que pasas.

Esta guía es para quien escribe Python y quiere las mismas revisiones en su equipo y en su proyecto. Ninguno de los dos necesita Python instalado para funcionar.

## Prepara un ejemplo

Este archivo imita una tienda pequeña y tiene varios problemas a propósito. La copia, `shop.orig`, te permite volver al principio:

```sh
mkdir -p ~/quality-demo && cd ~/quality-demo
cat > shop.py <<'EOF'
import os, sys
from typing import List, Optional


class Item:
    def __init__(self, name: str, price: float) -> None:
        self.name = name
        self.price = price


def total(items: List[Item], discount: Optional[float] = None) -> float:
    result = sum(item.price for item in items)
    unused = len(items)
    if discount != None:
        result -= result * discount
    return result


def find(items: List[Item], name: str) -> Optional[Item]:
    for item in items:
        if item.name == name:
            return item
    return None


cart = [Item('tea', 3.5), Item('bread', "2")]
print(f"Total")
print(total(cart, discount='10%'))
print(find(cart, 'tea').price)
EOF
cp shop.py shop.orig
```

## Encuentra problemas

`ruff check` lee archivos o carpetas enteras; sin ruta revisa la carpeta actual. `--output-format=concise` muestra una línea por problema, en lugar de la vista normal con un fragmento de código y el cambio propuesto:

```sh
ruff check --output-format=concise shop.py
```

```text
shop.py:1:1: I001 [*] Import block is un-sorted or un-formatted
shop.py:1:8: F401 [*] `os` imported but unused
shop.py:1:12: F401 [*] `sys` imported but unused
shop.py:2:1: UP035 `typing.List` is deprecated, use `list` instead
shop.py:11:18: UP006 [*] Use `list` instead of `List` for type annotation
shop.py:11:40: UP045 [*] Use `X | None` for type annotations
shop.py:13:5: F841 Local variable `unused` is assigned to but never used
shop.py:19:17: UP006 [*] Use `list` instead of `List` for type annotation
shop.py:19:43: UP045 [*] Use `X | None` for type annotations
shop.py:27:7: F541 [*] f-string without any placeholders
Found 10 errors.
[*] 8 fixable with `--fix` (1 unsafe fix available with `--fix --unsafe-fixes`).
```

Cada línea tiene el archivo, la línea, la columna, el código de la regla y el mensaje. `[*]` marca lo que ruff puede arreglar solo. Para saber qué significa una regla y por qué importa:

```sh
ruff rule F841
```

## Corrige lo que se puede

`--fix` reescribe tus archivos. Mira antes la salida de `--diff`, que muestra los cambios sin guardarlos:

```sh
ruff check --diff shop.py
ruff check --fix --output-format=concise shop.py
```

```text
…
Would fix 9 errors (1 additional fix available with `--unsafe-fixes`).
shop.py:11:5: F841 Local variable `unused` is assigned to but never used
Found 10 errors (9 fixed, 1 remaining).
1 unsafe fix available with `--fix --unsafe-fixes`.
```

Corrige nueve y no los ocho anunciados, porque al dejar de usarse `List` también sobra su importación.

La corrección que queda se considera insegura: quitar la asignación podría cambiar lo que hace el programa o borrar un comentario. ruff solo aplica esas si agregas `--unsafe-fixes`.

## Da formato al código

`ruff format` cambia espacios, comillas y saltos de línea, no lo que hace el código. `--diff` adelanta el resultado y `--check` solo dice si los archivos ya tienen el formato, útil en una revisión automática:

```sh
ruff format --diff shop.py
ruff format shop.py
ruff format --check shop.py
```

```text
…
-cart = [Item('tea', 3.5), Item('bread', "2")]
+cart = [Item("tea", 3.5), Item("bread", "2")]
 print("Total")
-print(total(cart, discount='10%'))
-print(find(cart, 'tea').price)
+print(total(cart, discount="10%"))
+print(find(cart, "tea").price)

1 file would be reformatted
1 file reformatted
1 file already formatted
```

## Revisa los tipos

El código ya está ordenado, pero sigue fallando al ejecutarse. `ty check` dice dónde:

```sh
ty check --output-format=concise shop.py
```

```text
shop.py:22:41: error[invalid-argument-type] Argument to `Item.__init__` is incorrect: Expected `float`, found `Literal["2"]`
shop.py:24:19: error[invalid-argument-type] Argument to function `total` is incorrect: Expected `float | None`, found `Literal["10%"]`
shop.py:25:7: error[missing-union-attribute] Attribute `price` is not defined on `None` in union `Item | None`
Found 3 diagnostics
```

Los dos primeros pasan un texto donde la firma pide un número. El tercero es distinto: `find` puede devolver `None` y el código usa `.price` sin comprobarlo. Sin `--output-format=concise`, ty muestra además la línea y dónde se declaró el tipo esperado.

## Guarda los ajustes en el proyecto

Los dos programas leen `pyproject.toml`, así todas las personas del proyecto obtienen las mismas revisiones. Aquí `line-length` fija el largo máximo de línea, `extend-select` añade una regla a las que ruff activa por omisión y el último bloque activa una regla de ty que viene apagada, la de las variables que quizá no estén definidas:

```sh
cat > pyproject.toml <<'EOF'
[tool.ruff]
line-length = 100

[tool.ruff.lint]
extend-select = ["E711"]

[tool.ty.rules]
possibly-unresolved-reference = "error"
EOF
ruff check --output-format=concise
```

```text
shop.py:9:5: F841 Local variable `unused` is assigned to but never used
shop.py:10:20: E711 Comparison to `None` should be `cond is not None`
Found 2 errors.
2 unsafe fixes available with `--fix --unsafe-fixes`.
```

La regla nueva, E711, pide `is not None`. Ahora corrige todo a mano (aquí con `sed`, para que puedas copiarlo) y ejecuta las tres revisiones:

```sh
sed -i '/unused = len/d; s/discount != None/discount is not None/' shop.py
sed -i 's/Item("bread", "2")/Item("bread", 2.0)/; s/discount="10%"/discount=0.1/' shop.py
sed -i 's/^print(find(cart, "tea").price)/tea = find(cart, "tea")\nif tea is not None:\n    print(tea.price)/' shop.py
ruff check
ruff format --check
ty check
```

```text
All checks passed!
1 file already formatted
All checks passed!
```

Las tres órdenes terminan con estado 1 cuando encuentran algo, así que un script o un trabajo de integración continua se detiene ahí.

Para silenciar una línea concreta, agrega `# noqa: F841` para ruff, con el código de la regla, o `# ty: ignore[invalid-argument-type]` para ty.

## Problemas comunes

**ty no encuentra un módulo importado.** ty no instala nada: busca las bibliotecas en tu entorno de Python.

```sh
printf 'import requests\n\nprint(requests.__version__)\n' > web.py
ty check --output-format=concise web.py
```

```text
web.py:1:8: error[import-not-found] Cannot resolve imported module `requests`
Found 1 diagnostic
```

Instala la biblioteca donde ty pueda verla. En este ejemplo se usan los paquetes de Debian de Python y requests:

```sh
sudo apt-get install -y python3 python3-requests
ty check web.py
```

Si tu proyecto tiene un entorno virtual en `.venv` en su raíz, ty lo encuentra. Para uno en otro sitio, usa `--python ruta/al/entorno`.

**No aparece una regla que esperabas.** Solo algunas reglas están activas por omisión. Agrega su código a `extend-select`; `select` reemplaza la lista por omisión en vez de sumarle. `ruff check --show-settings` muestra los ajustes en uso y de qué archivo salen.

**ruff informa un error que `--fix` deja ahí.** No todas las reglas tienen corrección y algunas son inseguras. Ejecuta `ruff check --diff --unsafe-fixes` y lee el cambio antes de aplicarlo.

## Para seguir

- [Documentación de ruff](https://docs.astral.sh/ruff/), con todas las reglas y la configuración del editor.
- [Documentación de ty](https://docs.astral.sh/ty/), con sus reglas y ajustes.
