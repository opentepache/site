---
title: Genera tu changelog a partir de los commits con git-cliff
description: Convierte los mensajes de commit en un registro de cambios, calcula el siguiente número de versión y saca las notas de cada publicación.
packages: [git-cliff]
tested: {git-cliff: 2.14.2}
updated: 2026-12-30
---
Un registro de cambios (changelog) cuenta qué cambió entre una versión y la siguiente. Escribirlo a mano el día de publicar obliga a releer todo el historial. `git-cliff` lo arma a partir de tus mensajes de commit y de las etiquetas de Git.

Esta guía es para ti si publicas versiones de un proyecto guardado en Git. Funciona mejor cuando los mensajes siguen el estilo Conventional Commits: un tipo, dos puntos y un texto corto, como `feat: add search` para una función nueva o `fix: handle empty files` para un arreglo. Una etiqueta como `v0.1.0` marca cada versión. Todo se ejecuta en tu equipo, y la orden se puede escribir `git cliff` o `git-cliff`.

## Prepara un repositorio con historial

Crea un repositorio de prueba con una versión etiquetada y cuatro commits posteriores, uno de ellos sin ese estilo. El nombre y el correo valen solo para este repositorio.

```sh
mkdir -p ~/cliff-demo && cd ~/cliff-demo
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
git commit -q --allow-empty -m 'feat: add item list'
git commit -q --allow-empty -m 'fix: ignore empty lines'
git tag v0.1.0
git commit -q --allow-empty -m 'feat(export): save the list as CSV'
git commit -q --allow-empty -m 'fix: keep the order of items'
git commit -q --allow-empty -m 'docs: explain the export'
git commit -q --allow-empty -m 'update stuff'
```

Los commits van vacíos para acortar el ejemplo: `git-cliff` lee los mensajes, no los archivos.

## Mira qué cambió desde la última versión

Primero crea el archivo de ajustes, `cliff.toml`, que indica cómo leer los mensajes y qué forma tiene el registro. `--init` sobrescribe sin preguntar un `cliff.toml` que ya exista, así que úsalo una vez por proyecto. Después pide los commits que todavía no tienen etiqueta.

```sh
git cliff --init
git cliff --unreleased
```

```text
## [unreleased]

### 🚀 Features

- *(export)* Save the list as CSV

### 🐛 Bug Fixes

- Keep the order of items

### 📚 Documentation

- Explain the export
```

También aparecen avisos que empiezan por `INFO` o `WARN`. Salen por la salida de errores, así que no acaban en tu archivo. La palabra entre paréntesis, aquí `export`, es el ámbito: la parte del proyecto que cambió.

## Escribe el archivo de cambios

`-o` guarda el resultado en un archivo. Lo reemplaza entero, así que si ya tienes un `CHANGELOG.md` con texto escrito a mano, haz antes una copia.

```sh
git cliff -o CHANGELOG.md
head -n 3 CHANGELOG.md
```

```text
## [unreleased]

### 🚀 Features
```

## Elige el siguiente número de versión

`git-cliff` puede leer los tipos de los commits nuevos y proponer un número. Un `fix` sube la última cifra; un `feat`, la del medio; un cambio marcado como incompatible con `!`, como `feat!: change the file format`, sube la primera.

```sh
git cliff --bumped-version
```

```text
v0.2.0
```

Usa ese número para dar nombre a la sección pendiente. `--prepend` la añade al principio de un archivo existente y deja el resto como está. Aquí partimos de un archivo que solo tiene la versión ya publicada.

```sh
git cliff --latest -o CHANGELOG.md
git cliff --unreleased --tag v0.2.0 --prepend CHANGELOG.md
grep '^## ' CHANGELOG.md
```

```text
## [0.2.0] - 2026-12-31
## [0.1.0] - 2026-12-31
```

Tus fechas serán otras. Usa `--prepend` una sola vez por versión: si lo repites, la sección se duplica. Cuando el archivo esté bien, confírmalo y crea la etiqueta.

```sh
git add cliff.toml CHANGELOG.md
git commit -qm 'chore(release): prepare for v0.2.0'
git tag v0.2.0
```

Los ajustes iniciales dejan fuera del registro los commits que empiezan así.

## Saca las notas de una publicación

Para el texto de la página de una versión, pide solo la última etiquetada. `--strip all` quita el encabezado y el pie generales, si los hay.

```sh
git cliff --latest --strip all > notes.md
cat notes.md
```

```text
## [0.2.0] - 2026-12-31

### 🚀 Features

- *(export)* Save the list as CSV

### 🐛 Bug Fixes

- Keep the order of items

### 📚 Documentation

- Explain the export
```

## Conserva los commits sin ese estilo

`update stuff` no apareció: de entrada, los mensajes sin tipo se descartan. Para listarlos en `Other`, cambia un ajuste en `cliff.toml`.

```sh
sed -i 's/^filter_unconventional = true/filter_unconventional = false/' cliff.toml
git cliff --latest --strip all | tail -n 3
```

```text
### 💼 Other

- Update stuff
```

En el mismo archivo está `commit_parsers`, la lista que asigna un título de sección a cada tipo. Edítala para renombrar secciones u omitir tipos.

## Problemas comunes

**Falta un commit.** El aviso dice `1 commit(s) were skipped due to parse error(s)`. Añade `-vv` y busca la línea con `did not match conventional format` para ver cuál es, o consérvalos como se explica arriba.

**La versión no cambia.** Si no hay commits nuevos después de la última etiqueta, no hay nada que proponer.

```sh
git cliff --bumped-version
```

```text
v0.2.0
```

Además avisa `There is nothing to bump`. En ese caso no uses `--prepend`: añadiría un título sin cambios.

**No encuentra el repositorio.** Ejecuta la orden dentro de un repositorio de Git o indica uno con `--repository`. El error dice `could not find repository`.

## Para seguir

- [Documentación de git-cliff](https://git-cliff.org/docs/), con todos los ajustes y el lenguaje de las plantillas.
- `git cliff --list-templates` muestra los formatos incluidos; con `--init keepachangelog` partes de uno de ellos.
- [Conventional Commits](https://www.conventionalcommits.org), las reglas de los mensajes.
