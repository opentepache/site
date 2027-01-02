---
title: Encuentra código copiado en tu proyecto con jscpd
description: Localiza fragmentos repetidos, detecta copias con variables renombradas y evita que entre duplicación nueva en tu proyecto.
packages: [jscpd]
tested: {jscpd: 5.5.0}
updated: 2026-12-30
---
Copiar un bloque de código ahorra tiempo al principio, pero después cada corrección hay que hacerla en todas las copias, y es común olvidar alguna. jscpd lee tus archivos, encuentra los fragmentos que se repiten y te dice dónde está cada uno. Sirve para muchos lenguajes y analiza el código sin ejecutarlo.

Esta guía es para ti si mantienes un proyecto y quieres saber qué está duplicado antes de reorganizarlo, o impedir que la cantidad siga creciendo.

## Crea un proyecto pequeño

Bastan tres archivos. Dos tienen la misma función con distinto nombre. El tercero hace el mismo trabajo con otros nombres de variables.

```sh
mkdir -p ~/jscpd-demo/src && cd ~/jscpd-demo
cat > src/invoices.js <<'EOF'
export function summarizeInvoices(records) {
  let total = 0;
  let count = 0;
  for (const record of records) {
    if (record.cancelled) {
      continue;
    }
    total += record.amount;
    count += 1;
  }
  const average = count > 0 ? total / count : 0;
  return { total, count, average };
}
EOF
sed 's/summarizeInvoices/summarizeOrders/' src/invoices.js > src/orders.js
cat > src/refunds.js <<'EOF'
export function summarizeRefunds(refunds) {
  let sum = 0;
  let items = 0;
  for (const refund of refunds) {
    if (refund.cancelled) {
      continue;
    }
    sum += refund.amount;
    items += 1;
  }
  const mean = items > 0 ? sum / items : 0;
  return { sum, items, mean };
}
EOF
```

## Busca los fragmentos repetidos

Indica la carpeta que quieres revisar:

```sh
jscpd src
```

El informe empieza con una entrada por cada par de copias:

```text
Clone found (javascript)
 - invoices.js [1:34 - 13:2] (13 lines, 66 tokens)
   orders.js [1:32 - 13:2]
…
Found 1 clones.
```

Cada posición es una línea y una columna. La coincidencia empieza después del nombre de la función, que es lo único distinto. Un *token* es una palabra o un símbolo del lenguaje, como `let`, `total` o `+=`. Debajo de la lista, una tabla muestra cuántas líneas y tokens están duplicados y qué porcentaje representan.

Por omisión, un fragmento cuenta cuando tiene al menos 5 líneas y 50 tokens. Las opciones `-l` y `-k` cambian esos dos mínimos. En una terminal interactiva, jscpd agrega además al final unas líneas promocionales; `--no-tips` las quita.

## Detecta copias con variables renombradas

`refunds.js` no apareció porque sus nombres son otros. La opción `--ignore-identifiers` compara la forma del código y admite nombres distintos, siempre que cada nombre corresponda a uno solo del otro lado:

```sh
jscpd --ignore-identifiers src
```

```text
Clone found (javascript, renamed)
 - invoices.js [1:1 - 13:2] (13 lines, 69 tokens)
   orders.js [1:1 - 13:2]
Clone found (javascript, renamed)
 - invoices.js [1:1 - 13:2] (13 lines, 69 tokens)
   refunds.js [1:1 - 13:2]
…
Found 2 clones.
```

Revisa estos resultados antes de unificar nada: dos funciones pueden tener la misma forma y significar cosas distintas.

## Guarda los ajustes y pon un límite

En lugar de repetir opciones, escríbelas en un archivo `.jscpd.json` en la raíz del proyecto. Aquí `path` indica qué revisar, `ignore` deja fuera los archivos de pruebas y `threshold` es el porcentaje máximo de líneas duplicadas que aceptas:

```sh
cat > .jscpd.json <<'EOF'
{
  "path": ["src"],
  "ignore": ["**/*.test.js"],
  "threshold": 10
}
EOF
jscpd --silent
```

```text
Using config from .jscpd.json
Duplications detection: Found 1 exact clones with 13(33.33%) duplicated lines in 3 (1 formats) files.
ERROR: jscpd found too many duplicates (33.3%) over threshold (10.0%)
```

`--silent` reduce el informe a una línea. Cuando se supera el límite, jscpd termina con un estado de error, así que un trabajo de integración continua o un gancho de Git se detiene ahí.

## Rechaza solo las copias nuevas

Un proyecto que ya existe suele tener duplicación que no puedes quitar hoy. Una línea base es un archivo que registra las copias que ya tienes:

```sh
jscpd --silent --threshold 100 --baseline .jscpd-baseline.json --update-baseline
```

La opción `--threshold 100` sustituye en esta ejecución el límite del archivo. Guarda `.jscpd-baseline.json` en tu repositorio. A partir de ahí, compara contra él:

```sh
cp src/refunds.js src/credits.js
jscpd --threshold 100 --baseline .jscpd-baseline.json --fail-on-new-clones --new-only
```

```text
…
Clone found (javascript) [NEW]
 - credits.js [1:1 - 13:2] (13 lines, 69 tokens)
   refunds.js [1:1 - 13:2]
…
ERROR: jscpd found 1 new clones not in the baseline (allowed: 0)
```

`--fail-on-new-clones` termina con error cuando hay una copia que no está en la línea base, y `--new-only` quita de la lista las antiguas.

## Genera un informe para leerlo después

El informe `html` escribe una página que puedes abrir en el navegador, y `json` produce datos para otros programas. `--output` indica la carpeta:

```sh
jscpd --reporters html,json --output report --threshold 100
ls report
```

```text
…
jscpd-report.html
jscpd-report.json
```

## Problemas comunes

**No aparece una copia que tú sí ves.** Lo más probable es que no llegue a los mínimos. Bájalos, por ejemplo con `jscpd -l 3 -k 25`. Con valores muy bajos aparecen muchas coincidencias que no vale la pena cambiar.

**El análisis dice que no revisó ningún archivo.** jscpd omite los archivos demasiado pequeños para los mínimos y los que no pasan tus filtros:

```sh
jscpd --silent --min-lines 20 --threshold 100
```

```text
…
Warning: jscpd analyzed no files: check the paths and the --format, --ignore and --pattern filters
```

En los trabajos automáticos, agrega `--fail-on-empty` para que este caso cuente como error.

**Una repetición es intencional.** Escribe `// jscpd:ignore-start` antes del fragmento y `// jscpd:ignore-end` después, con la sintaxis de comentarios de tu lenguaje. jscpd deja fuera esa parte.

## Para seguir

- [Documentación de jscpd](https://jscpd.dev)
- [Código fuente y referencia completa de opciones](https://github.com/kucherenko/jscpd)
