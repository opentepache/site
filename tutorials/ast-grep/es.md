---
title: Busca y reescribe código por su estructura con ast-grep
description: Encuentra código por su forma y no por su texto, reescríbelo con patrones y convierte esos patrones en reglas de revisión con ast-grep.
packages: [ast-grep]
tested: {ast-grep: 0.51.4}
updated: 2026-12-28
---
Una búsqueda de texto no distingue si una palabra está en una llamada a función, en un comentario o en una cadena. ast-grep analiza el código y busca en su árbol sintáctico, la estructura que ve el compilador. Escribes un patrón parecido al código que quieres y también puedes reemplazar lo que encuentre.

Esta guía es para quien mantiene código y necesita encontrar o cambiar la misma construcción en muchos sitios. Los ejemplos usan JavaScript; ast-grep también lee TypeScript, Python, Go, Rust, Java y otros lenguajes. La orden es `ast-grep`. La documentación oficial suele escribir `sg`, que este paquete no instala: en Debian, `sg` es otro programa.

## Prepara un ejemplo

```sh
mkdir -p ~/astgrep-demo/src && cd ~/astgrep-demo
cat > src/app.js <<'EOF'
import { api } from "./api.js";

export async function load(user) {
  console.log("loading", user.id);
  const name = user && user.name;
  // console.log("debug")
  const hint = "use console.log(x) to debug";
  try {
    return await api.get(name);
  } catch (err) {}
}

export function save(data) {
  console.log(data);
  api.post(
    "/save",
    data
  );
  return data && data.id;
}
EOF
```

## Busca una construcción

`-p` indica el patrón y `-l` el lenguaje. `$$$ARGS` representa cualquier cantidad de argumentos. Compara con una búsqueda de texto:

```sh
grep -n 'console.log' src/app.js
ast-grep -p 'console.log($$$ARGS)' -l js src
```

```text
4:  console.log("loading", user.id);
6:  // console.log("debug")
7:  const hint = "use console.log(x) to debug";
14:  console.log(data);
src/app.js
4│  console.log("loading", user.id);
14│  console.log(data);
```

`grep` devuelve también el comentario y la cadena. ast-grep devuelve solo las dos llamadas reales. Si envías su salida a un archivo o a otro programa, cada línea empieza con el nombre del archivo.

## Captura las partes

Un nombre que empieza con `$`, en mayúsculas, representa exactamente un nodo: un argumento, una expresión, un nombre. Por eso `console.log($A)` salta la llamada con dos argumentos. El formato no importa, así que una llamada repartida en varias líneas coincide con un patrón de una:

```sh
ast-grep -p 'console.log($A)' -l js src
ast-grep -p 'api.post($URL, $BODY)' -l js src
```

```text
src/app.js
14│  console.log(data);

src/app.js
15│  api.post(
16│    "/save",
17│    data
18│  );
```

Si repites un nombre dentro de un patrón, los dos sitios deben tener el mismo código. La sección siguiente se apoya en eso.

## Reescribe código

`-r` indica el reemplazo, que puede reutilizar lo capturado. Sin `-U` no se escribe nada: ast-grep muestra los cambios. Aquí `user && user.name` pasa a encadenamiento opcional:

```sh
ast-grep -p '$A && $A.$B' -r '$A?.$B' -l js src
```

Léelos antes de aplicarlos. `?.` solo se detiene con `null` o `undefined`, mientras que `&&` también se detiene con `0` o una cadena vacía, así que no siempre son equivalentes. `-U` aplica todos los cambios de una vez; `-i` pregunta por cada uno. Ten el código en un repositorio o guarda una copia:

```sh
cp src/app.js ../app.js.before
ast-grep -p '$A && $A.$B' -r '$A?.$B' -l js -U src
diff ../app.js.before src/app.js
```

```text
Applied 2 changes
5c5
<   const name = user && user.name;
---
>   const name = user?.name;
19c19
<   return data && data.id;
---
>   return data?.id;
```

## Escribe una regla

Una regla es un archivo YAML con un nombre, un mensaje y lo que debe encontrar. La segunda no se puede expresar con un patrón simple: busca un nodo `catch_clause` cuyo cuerpo solo tiene las llaves y espacios.

```sh
mkdir -p rules
cat > rules/no-console-log.yml <<'EOF'
id: no-console-log
language: javascript
severity: warning
message: console.log left in the code
rule:
  pattern: console.log($$$ARGS)
EOF
cat > rules/no-empty-catch.yml <<'EOF'
id: no-empty-catch
language: javascript
severity: error
message: this catch block hides the error
rule:
  kind: catch_clause
  has:
    field: body
    regex: '^\{\s*\}$'
EOF
ast-grep scan -r rules/no-console-log.yml src
```

```text
warning[no-console-log]: console.log left in the code
  ┌─ src/app.js:4:3
  │
4 │   console.log("loading", user.id);
  │   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^

…
```

## Revisa todo el proyecto

Un archivo `sgconfig.yml` en la raíz dice dónde están las reglas y entonces `ast-grep scan` las ejecuta todas:

```sh
cat > sgconfig.yml <<'EOF'
ruleDirs:
  - rules
EOF
ast-grep scan --report-style short
```

```text
src/app.js:10:5: error[no-empty-catch]: this catch block hides the error
src/app.js:4:3: warning[no-console-log]: console.log left in the code
src/app.js:14:3: warning[no-console-log]: console.log left in the code
Error: 1 error(s) found in code.
…
```

El orden de las líneas puede cambiar de una vez a otra. `scan` termina con estado 1 solo si coincidió alguna regla con severidad `error`, lo que hace fallar un trabajo de integración continua. `--error=no-console-log` sube una regla a ese nivel por una ejecución. Para aceptar una línea concreta, pon encima un comentario con `ast-grep-ignore` y el nombre de la regla:

```sh
sed -i 's|^  console.log(data);|  // ast-grep-ignore: no-console-log\n&|' src/app.js
ast-grep scan --report-style short --error=no-console-log
```

```text
src/app.js:4:3: error[no-console-log]: console.log left in the code
src/app.js:10:5: error[no-empty-catch]: this catch block hides the error
Error: 2 error(s) found in code.
…
```

## Problemas comunes

**No se puede interpretar el patrón.** Un patrón debe ser un fragmento de código completo. Un `catch` suelto no lo es:

```sh
ast-grep -p 'catch ($E) {}' -l js src
```

```text
Error: Cannot parse query as a valid pattern.
…
╰▻ Multiple AST nodes are detected. Please check the pattern source `catch ($E) {}`.
```

Escribe la construcción entera o usa una regla con `kind`, como la de arriba.

**Un patrón no encuentra nada.** Revisa `-l` y mira cómo lee ast-grep tu patrón:

```sh
ast-grep -p 'console.log($$$)' -l js --debug-query=pattern
```

Cuando no encuentra nada, la búsqueda termina con estado 1 y no imprime nada.

**`sg` hace otra cosa.** Es el programa de Debian que ejecuta una orden con otro grupo. Escribe `ast-grep`; si quieres un nombre más corto, define un alias como `alias asg=ast-grep`.

## Para seguir

- [Documentación de ast-grep](https://ast-grep.github.io/), con la sintaxis de los patrones y la referencia de las reglas.
- [Editor de prueba en línea](https://ast-grep.github.io/playground.html), para ensayar patrones en el navegador.
