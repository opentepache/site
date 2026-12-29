---
title: Encuentra errores en JavaScript y TypeScript con oxlint
description: Revisa JavaScript y TypeScript con oxlint, aplica correcciones, elige reglas, guárdalas en un archivo y detén una compilación con avisos.
packages: [oxlint]
tested: {oxlint: 1.100.0}
updated: 2026-12-28
---
oxlint es un linter: lee tu código sin ejecutarlo y señala lo que probablemente sea un error, como una variable sin usar o una condición que nunca se cumple. Revisa JavaScript, TypeScript y JSX, y aplica reglas que quizá conozcas de ESLint.

Esta guía es para quien trabaja en proyectos así. oxlint no necesita Node.js ni configuración para empezar.

## Prepara un ejemplo

Dos archivos pequeños con errores a propósito:

```sh
mkdir -p ~/oxlint-demo/src && cd ~/oxlint-demo
cat > src/app.js <<'EOF'
import { readFile } from "node:fs";

export function total(items) {
  const count = items.length;
  let sum = 0;
  for (const item of items) {
    if (!!item.price) sum += item.price;
    if (item.price == null) continue;
  }
  debugger;
  return sum;
}

export function label(value) {
  switch (value) {
    case 1:
      return "one";
    case 1:
      return "uno";
    default:
      return typeof value === "strin" ? value : "?";
  }
}
EOF
cat > src/user.ts <<'EOF'
export function names(users: any[]): string[] {
  return users.map((user) => user.name);
}
EOF
```

## Revisa un proyecto

Sin argumentos, `oxlint` revisa la carpeta actual y salta lo que excluye `.gitignore`. También puedes indicarle archivos o carpetas:

```sh
oxlint
```

```text
…
  ⚠ eslint(no-duplicate-case): Duplicate case label
    ╭─[src/app.js:16:10]
 15 │   switch (value) {
 16 │     case 1:
    ·          ┬
    ·          ╰── This label here
 17 │       return "one";
 18 │     case 1:
    ·          ┬
    ·          ╰── is duplicated here
 19 │       return "uno";
    ╰────
  help: Remove the duplicated case
…
Found 6 warnings and 0 errors.
…
```

Cada aviso nombra la regla, muestra el lugar en el código y, en `help`, sugiere qué hacer. `--format=unix` imprime una línea por problema; es el que se usa de aquí en adelante.

## Aplica correcciones

Hay tres niveles. `--fix` solo aplica cambios que conservan el comportamiento; en este ejemplo no hay ninguno. `--fix-suggestions` aplica además las sugerencias, que pueden cambiar lo que hace el programa. `--fix-dangerously` añade las correcciones marcadas como peligrosas, que pueden romper el código. No hay vista previa, así que trabaja sobre código ya guardado en el repositorio o conserva una copia, y lee las diferencias después:

```sh
cp -r src ../oxlint-before
oxlint --fix-suggestions --format=unix
diff -ru ../oxlint-before src
```

```text
src/app.js:4:9: Variable 'count' is declared but never used. Unused variables should start with a '_'. [Warning/eslint(no-unused-vars)]
src/app.js:16:10: Duplicate case label [Warning/eslint(no-duplicate-case)]
src/app.js:21:31: Invalid `typeof` comparison value. [Warning/eslint(valid-typeof)]

3 problems
…
-import { readFile } from "node:fs";
…
-    if (!!item.price) sum += item.price;
+    if (item.price) sum += item.price;
…
-  debugger;
…
```

Lo que queda necesita una decisión tuya: solo tú sabes cuál de los dos `case 1` es el correcto.

## Activa más reglas

Las reglas se agrupan en categorías. Solo `correctness`, para código incorrecto o inútil, está activa por omisión. `-D` (deny) convierte una categoría o regla en error, `-W` en aviso y `-A` (allow) la apaga. Se aplican de izquierda a derecha, así que `-A all` seguido de `-D` ejecuta solo lo que nombres:

```sh
oxlint -D suspicious -D pedantic --format=unix
oxlint -A all -D eqeqeq -D typescript/no-explicit-any --format=unix
```

```text
src/app.js:3:9: Variable 'count' is declared but never used. Unused variables should start with a '_'. [Warning/eslint(no-unused-vars)]
src/app.js:7:20: Expected === and instead saw == [Error/eslint(eqeqeq)]
src/app.js:15:10: Duplicate case label [Warning/eslint(no-duplicate-case)]
src/app.js:20:31: Invalid `typeof` comparison value. [Warning/eslint(valid-typeof)]

4 problems
src/user.ts:1:30: Unexpected `any`. Specify a different type. [Error/typescript(no-explicit-any)]
src/app.js:7:20: Expected === and instead saw == [Error/eslint(eqeqeq)]

2 problems
```

`suspicious`, `pedantic`, `style`, `perf` y `restriction` son otras categorías. `pedantic` puede señalar cosas que están bien. `oxlint --rules` lista todas las reglas y su categoría.

## Guarda la elección en el proyecto

`.oxlintrc.json` en la raíz conserva las reglas para todos, sin opciones en la orden. `ignorePatterns` salta archivos generados. Si prefieres partir de un archivo ya creado, usa `oxlint --init`.

```sh
cat > .oxlintrc.json <<'EOF'
{
  "categories": { "correctness": "error", "suspicious": "warn" },
  "rules": {
    "eqeqeq": "error",
    "typescript/no-explicit-any": "warn"
  },
  "ignorePatterns": ["dist/**"]
}
EOF
oxlint --format=unix
```

```text
src/user.ts:1:30: Unexpected `any`. Specify a different type. [Warning/typescript(no-explicit-any)]
src/app.js:3:9: Variable 'count' is declared but never used. Unused variables should start with a '_'. [Error/eslint(no-unused-vars)]
src/app.js:7:20: Expected === and instead saw == [Error/eslint(eqeqeq)]
src/app.js:15:10: Duplicate case label [Error/eslint(no-duplicate-case)]
src/app.js:20:31: Invalid `typeof` comparison value. [Error/eslint(valid-typeof)]

5 problems
```

## Detén una compilación por los avisos

Por omisión, oxlint termina con estado 0 cuando solo hay avisos, así que una revisión automática pasaría. `--deny-warnings` cambia eso. Sin el archivo de configuración de la sección anterior:

```sh
rm .oxlintrc.json
oxlint --format=unix; echo "status $?"
oxlint --format=unix --deny-warnings; echo "status $?"
```

```text
…
3 problems
status 0
…
3 problems
status 1
```

En un trabajo de GitHub Actions, `--format=github` escribe los problemas con el formato que GitHub usa para sus anotaciones. Para aceptar un caso concreto, escribe encima un comentario con el nombre de la regla:

```sh
sed -i 's|^  const count = items.length;|  // oxlint-disable-next-line no-unused-vars\n&|' src/app.js
oxlint --format=unix
```

```text
src/app.js:16:10: Duplicate case label [Warning/eslint(no-duplicate-case)]
src/app.js:21:31: Invalid `typeof` comparison value. [Warning/eslint(valid-typeof)]

2 problems
```

## Problemas comunes

**No se revisa ningún archivo.** oxlint termina con estado 1 si la ruta no tiene nada que pueda leer, o si todo está ignorado:

```sh
mkdir -p empty
oxlint empty
```

```text
No files found to lint. Please check your paths and ignore patterns.
…
```

**Una regla que pusiste no hace nada.** oxlint no te avisa de ello. Algunas reglas pertenecen a complementos apagados por omisión, como los de React, import o Jest. Actívalos con opciones como `--react-plugin`, o enuméralos en `plugins`. Esa lista reemplaza a la predeterminada, así que mantén en ella `typescript`, `unicorn` y `oxc`.

**No acepta un archivo de configuración en JavaScript.** El mensaje dice `JS runtime not available`. Los archivos como `oxlint.config.ts` solo funcionan con la edición de oxlint de npm, que se ejecuta sobre Node.js. Con este paquete, usa `.oxlintrc.json`.

## Para seguir

- [Documentación de oxlint](https://oxc.rs/docs/guide/usage/linter), con todas las reglas, la configuración y el soporte en editores.
- `oxlint --help` lista todas las opciones.
