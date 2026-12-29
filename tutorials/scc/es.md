---
title: Mide un proyecto de código con scc
description: Cuenta líneas por lenguaje, deja fuera el código de terceros, encuentra los archivos difíciles de cambiar y exporta las cifras a CSV o HTML.
packages: [scc]
tested: {scc: 4.1.0}
updated: 2026-12-28
---
Cuando heredas un proyecto, las primeras preguntas son qué tamaño tiene, en qué está escrito y qué partes costará cambiar. scc las responde desde la terminal: cuenta líneas de código, comentarios y líneas en blanco por lenguaje, y estima lo complejo que es cada archivo. Uno de sus informes lee el historial de Git para mostrar qué cambia más.

La orden que instala este paquete es `scc-cli`, porque en Debian el nombre `scc` es de `sc-controller`, un programa para mandos de juego. La documentación de scc dice `scc`; si no tienes `sc-controller`, puedes agregar `alias scc=scc-cli` a `~/.bashrc`.

## Prepara un proyecto de ejemplo

Una sección usa Git, que aquí se instala con APT; hace falta `sudo` porque APT modifica el sistema. El resto crea una tienda pequeña en Python y JavaScript, más una carpeta `third_party` que hace las veces de código copiado de otra parte:

```sh
sudo apt-get install -y git
mkdir -p ~/scc-demo/src ~/scc-demo/third_party && cd ~/scc-demo
cat > src/shop.py <<'EOF'
"""Order totals for a small shop."""

PRICES = {"tea": 3, "coffee": 4, "cake": 5}


def total(order, member=False):
    # Sum the price of every line of the order
    result = 0
    for name, quantity in order.items():
        if name not in PRICES:
            raise KeyError(name)
        if quantity > 10 and name != "cake":
            result += PRICES[name] * quantity * 0.9
        else:
            result += PRICES[name] * quantity
    if member:
        result *= 0.95
    return result
EOF
cat > src/report.py <<'EOF'
from shop import total


def report(orders):
    for order in orders:
        print(total(order))
EOF
cat > web.js <<'EOF'
// Show the total on the page
const output = document.querySelector("#total");

export function show(value) {
  if (value > 0) {
    output.textContent = value.toFixed(2);
  }
}
EOF
for i in $(seq 1 200); do
  echo "function f$i(a) { if (a) { return $i; } }"
done > third_party/lib.js
```

## Cuenta todo el proyecto

Ejecútalo en la carpeta que quieras medir:

```sh
scc-cli
```

```text
───────────────────────────────────────────────────────────────────────────────
Language            Files       Lines    Blanks  Comments       Code Complexity
───────────────────────────────────────────────────────────────────────────────
JavaScript              2         208         1         1        206        201
Python                  2          24         5         2         17          7
───────────────────────────────────────────────────────────────────────────────
Total                   4         232         6         3        223        208
───────────────────────────────────────────────────────────────────────────────
Estimated Cost to Develop (organic) $5,589
Estimated Schedule Effort (organic) 1.92 months
Estimated People Required (organic) 0.26
───────────────────────────────────────────────────────────────────────────────
Processed 9,356 bytes, 0.009 megabytes (SI)
───────────────────────────────────────────────────────────────────────────────
```

`Lines` es el total; `Code` es lo que queda al quitar líneas en blanco y comentarios. `Complexity` cuenta las bifurcaciones y los bucles del código. Es una aproximación que sirve para comparar archivos de un mismo lenguaje, no lenguajes distintos.

Las tres líneas `Estimated` aplican COCOMO, un modelo antiguo que convierte líneas de código en dinero y meses. Tómalo como una curiosidad, no como un presupuesto.

## Deja fuera el código que no es tuyo

El código copiado distorsiona el resultado: tiene casi todas las líneas. Escribe las carpetas que quieres saltar en un archivo `.sccignore`, con la misma sintaxis que `.gitignore`. `--no-cocomo` y `--no-size` ocultan la estimación y el tamaño del final:

```sh
echo 'third_party/' > .sccignore
scc-cli --no-cocomo --no-size
```

```text
───────────────────────────────────────────────────────────────────────────────
Language            Files       Lines    Blanks  Comments       Code Complexity
───────────────────────────────────────────────────────────────────────────────
Python                  2          24         5         2         17          7
JavaScript              1           8         1         1          6          1
───────────────────────────────────────────────────────────────────────────────
Total                   3          32         6         3         23          8
───────────────────────────────────────────────────────────────────────────────
```

Para una sola vez, `--exclude-dir third_party` hace lo mismo sin archivo. Para contar solo algunos lenguajes, `-i py,js` recibe una lista de extensiones.

## Encuentra los archivos más complicados

`--by-file` agrega una fila por archivo y `--sort complexity` pone primero los más complejos:

```sh
scc-cli --by-file --sort complexity --no-cocomo --no-size
```

```text
───────────────────────────────────────────────────────────────────────────────
Language            Files       Lines    Blanks  Comments       Code Complexity
───────────────────────────────────────────────────────────────────────────────
Python                  2          24         5         2         17          7
───────────────────────────────────────────────────────────────────────────────
src/shop.py                        18         3         2         13          6
src/report.py                       6         2         0          4          1
───────────────────────────────────────────────────────────────────────────────
JavaScript              1           8         1         1          6          1
───────────────────────────────────────────────────────────────────────────────
web.js                              8         1         1          6          1
───────────────────────────────────────────────────────────────────────────────
Total                   3          32         6         3         23          8
───────────────────────────────────────────────────────────────────────────────
```

En un proyecto real, las primeras filas son buenas candidatas para añadir pruebas o dividirlas en partes más pequeñas.

## Mira qué cambia más a menudo

Un archivo complejo que nadie toca causa pocos problemas. `--hotspots` combina la complejidad con la cantidad de commits que cambiaron cada archivo. Necesita un repositorio de Git, así que crea uno con algunos commits:

```sh
git init -q -b main
git add .
git -c user.name=ana -c user.email=ana@example.com commit -qm "first version"
for i in 1 2 3; do
  echo "# change $i" >> src/shop.py
  git -c user.name=ana -c user.email=ana@example.com commit -qam "change $i"
done
scc-cli --hotspots
```

```text
───────────────────────────────────────────────────────────────────────────────
Hotspots · last 4 commits · 2026-12-29 → 2026-12-29
───────────────────────────────────────────────────────────────────────────────
File                            Lang   Cmplx  Commits   Lines±  Authrs  Hotspot
───────────────────────────────────────────────────────────────────────────────
src/shop.py                   Python       6        4       21       1    100.0
…
```

La puntuación 100 es la del archivo que más destaca: aquí `src/shop.py`, complejo y modificado en todos los commits. Las fechas serán las tuyas. `--by-author` da un informe parecido por persona.

## Exporta las cifras

`--format` cambia la salida y `-o` la escribe en un archivo, que sobrescribe sin preguntar. CSV se abre en una hoja de cálculo; `json` conviene para scripts. `--report` crea una página web con gráficas:

```sh
scc-cli --by-file --sort code --format csv -o counts.csv
head -n 3 counts.csv
scc-cli --report=report.html
```

```text
results written to counts.csv
Language,Provider,Filename,Lines,Code,Comments,Blanks,Complexity,Bytes,ULOC
Python,src/shop.py,shop.py,21,13,5,3,6,529,0
JavaScript,web.js,web.js,8,6,1,1,1,178,0
Report written to report.html
```

Abre `report.html` en un navegador. Igual que `-o`, `--report=nombre.html` sobrescribe un archivo existente sin preguntar. Las líneas de `shop.py` ya incluyen los tres comentarios que añadieron los commits.

## Problemas comunes

**`scc: command not found`.** La orden es `scc-cli`.

**Falta un archivo o una carpeta en el recuento.** De entrada, scc salta lo que indican `.gitignore`, `.ignore` y `.sccignore`, y los archivos de bloqueo como `package-lock.json`. Para saber si la causa es un archivo de exclusión, desactívalo con `--no-gitignore`, `--no-ignore` o `--no-scc-ignore`, en ese orden. En el ejemplo, así vuelve `third_party`:

```sh
scc-cli --no-scc-ignore --no-cocomo --no-size
```

**El mismo código se cuenta dos veces.** `--no-duplicates` cuenta una sola vez los archivos idénticos. `--dryness` agrega la proporción de líneas distintas, de 0 a 1: cuanto más baja la cifra, más repetición.

**No aparece un lenguaje.** `scc-cli --languages` enumera las extensiones que conoce. `--count-as jsp:html` trata una extensión como el lenguaje que indiques.

## Para seguir

- [Documentación de scc](https://github.com/boyter/scc), con todos los informes y opciones.
- [Notas de cada versión](https://github.com/boyter/scc/releases).
