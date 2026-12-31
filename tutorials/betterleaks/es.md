---
title: Encuentra contraseñas y tokens filtrados con betterleaks
description: Busca secretos en carpetas y en el historial de Git, guarda un informe que los oculta y detén el commit que lleve uno, todo en tu equipo.
packages: [betterleaks]
tested: {betterleaks: 2.0.3}
updated: 2026-12-30
---
Un token o una contraseña escritos en un archivo acaban en un commit sin que lo notes y cuesta retirarlos: siguen en el historial de Git aunque borres la línea. `betterleaks` busca texto con forma de secreto en carpetas, en repositorios o en lo que le pases por una tubería.

Esta guía es para ti si escribes código o cuidas repositorios y quieres una revisión antes de que algo salga de tu equipo. Los análisis de abajo trabajan en local. Las opciones `--validate` y `--analyze`, apagadas si no las añades, envían cada secreto encontrado a su proveedor para preguntar si sigue funcionando; no las uses sin permiso para hacerlo. Para la segunda mitad necesitas Git.

## Prepara unos ejemplos

Hace falta algo que encontrar. El token falso de GitHub se arma a partir de dos trozos, así ningún archivo de esta guía lo contiene entero. Lo pones en una carpeta corriente y en un repositorio, donde un segundo commit lo borra.

```sh
mkdir -p ~/leaks-demo/app && cd ~/leaks-demo
part1='ghp_q7Rk2mXv9TzLb4Wn'
part2='Yp3Hc8Jd5Gf1Sa6Ue0Io'
printf 'API_HOST=api.example.com\nGITHUB_TOKEN=%s%s\n' "$part1" "$part2" > app/settings.env
git init -q -b main shop && cd shop
git config user.name "Ana"
git config user.email "ana@example.com"
cp ../app/settings.env .
git add settings.env && git commit -qm "Add settings"
sed -i /GITHUB_TOKEN/d settings.env
git commit -qam "Remove token"
cd ..
```

## Revisa una carpeta

`fs` lee los archivos de una carpeta tal como están ahora. `--no-banner` quita el dibujo del principio.

```sh
betterleaks fs app --no-banner
```

```text
…
┌─github-pat──○
│
│ 2 │ GITHUB_TOKEN=ghp_…
│
│   path ............ app/settings.env
│   confidence ...... HIGH
…
… WRN leaks found: 1
```

Aquí el token aparece recortado; en tu pantalla sale completo. `github-pat` es el nombre de la regla que coincidió, `2` es la línea y `confidence` indica la seguridad de la regla.

## Busca en todo el historial

En el repositorio la línea ya no está en el archivo. `git` lee los commits, no solo los archivos actuales.

```sh
betterleaks git shop --redact --no-banner
```

```text
…
│ 2 │ GITHUB_TOKEN=REDACTED
…
│   path ............ settings.env
…
│   git.message .............. Add settings
│   git.sha .................. …
…
… WRN leaks found: 1
```

`--redact` oculta el secreto en pantalla, algo importante en registros compartidos. Las líneas `git.` dicen qué commit lo añadió y quién lo escribió.

Borrar la línea o reescribir el historial no vuelve seguro un token ya publicado. Revócalo en el servicio que lo emitió y crea otro.

## Guarda un informe

`-o` escribe los hallazgos en un archivo terminado en `.json` o `.jsonl`. Añade `--redact` para que el informe no sea una segunda filtración.

```sh
betterleaks git shop --redact --no-banner --silent -o report.json
grep -E '"(rule_id|path|start_line|value)"' report.json
```

```text
…
  "rule_id": "github-pat",
…
   "value": "REDACTED",
…
   "path": "settings.env",
   "start_line": 2,
…
```

`--silent` evita que los hallazgos se impriman. La orden termina con estado 1 si encuentra algo y con 0 si no, así que un script puede reaccionar.

## Detén un commit que lleve un secreto

Un hook es un script que Git ejecuta en un momento dado. El de `.git/hooks/pre-commit` corre antes de cada commit y lo cancela si falla. Este envía los cambios preparados a `betterleaks stdin`. Las opciones añadidas de `git diff` impiden que tus ajustes de Git cambien el formato.

```sh
cat > shop/.git/hooks/pre-commit <<'EOT'
#!/bin/bash
set -o pipefail
git diff --cached --no-ext-diff --no-textconv --no-color --src-prefix=a/ --dst-prefix=b/ |
  betterleaks stdin --git-diff --redact --no-banner
EOT
chmod +x shop/.git/hooks/pre-commit
cp app/settings.env shop/local.env
cd shop
git add local.env
git commit -m "Add local settings"
git log --oneline
```

```text
…
│   path ............ local.env
…
… WRN leaks found: 1
… Remove token
… Add settings
```

El commit nuevo no aparece en el registro. El hook solo vive en tu copia del repositorio y `git commit --no-verify` se lo salta: tómalo como una ayuda, no como una barrera.

## Ignora un valor que no es secreto

Los datos de prueba pueden parecer secretos. Si puedes editar la línea, añádele el texto `betterleaks:allow`, normalmente como comentario. Si no, guarda la huella del valor, un hash que lo identifica sin almacenarlo, y pasa ese archivo con `--ignore-file`. Nunca se lee por sí solo.

```sh
printf '%s%s' "$part1" "$part2" | betterleaks fingerprint > .betterleaksignore
git commit -m "Add local settings" --no-verify -q
betterleaks git . --ignore-file .betterleaksignore --no-banner
```

```text
…
… INF no leaks found
```

`printf '%s'` importa: un salto de línea al final, como el que añade `echo`, da otra huella. El informe JSON también la incluye, en el campo `fingerprint`. `--no-verify` se usa solo porque el valor es falso; para que el hook también lo acepte, añade la misma opción `--ignore-file` a su última línea.

## Problemas comunes

**`multiple targets must all be existing local paths`.** Escribiste una orden que no existe, como `betterleaks dir .`, y las dos palabras se leyeron como rutas. Para carpetas usa `fs`.

**El mismo secreto sale en archivos raros.** `fs` sobre un repositorio también lee lo que hay dentro de `.git`.

```sh
betterleaks fs . --redact --no-banner
```

```text
…
│   path ............ ./.git/objects/…
…
```

En repositorios usa `git`.

**Tus ajustes no se aplican.** Un archivo de configuración dentro de la carpeta analizada no se carga. Pásalo con `--config`.

## Para seguir

- [Documentación de betterleaks](https://github.com/betterleaks/betterleaks/tree/main/docs), con las opciones de análisis y cómo escribir reglas.
- `betterleaks config show ids` lista las reglas en uso.
- [La guía de GitHub para retirar datos sensibles](https://docs.github.com/es/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository), para el historial.
