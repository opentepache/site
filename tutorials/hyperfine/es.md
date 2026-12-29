---
title: Compara la velocidad de tus órdenes con hyperfine
description: Mide una orden muchas veces, compara alternativas lado a lado, prueba varios valores y guarda los resultados como tabla.
packages: [hyperfine]
tested: {hyperfine: 2.0.0}
updated: 2026-12-28
---
Cronometrar una orden una sola vez dice poco: la siguiente puede salir distinta, porque otros programas compiten por el procesador y los archivos pueden estar o no en memoria. hyperfine ejecuta la orden muchas veces e informa del promedio, la dispersión y la memoria usada. También compara varias órdenes.

Esta guía es para ti si quieres elegir entre dos órdenes o saber si un cambio volvió más lento tu programa. Cada orden se ejecuta muchas veces, así que no midas una que borre datos, envíe mensajes o cambie algo que te importe.

## Crea datos para trabajar

```sh
mkdir -p ~/hyperfine-demo && cd ~/hyperfine-demo
seq 1 200000 | rev > numeros.txt
```

## Mide una orden

Pon la orden entre comillas para que llegue como un solo argumento.

```sh
hyperfine 'sort numeros.txt'
```

```text
Benchmark 1: sort numeros.txt (39 runs)
                mean     ±       σ          min     …     max
  Wall Time     73.1 ms  ±     8.5 ms      60.0 ms  …    91.4 ms
  Memory        16.9 MiB ±     1.1 MiB     15.7 MiB …    18.6 MiB
```

Tus números serán distintos, aquí y en el resto de la página. `mean` es el promedio y `σ` la desviación estándar, que indica cuánto difieren las ejecuciones entre sí. `Wall Time` es el tiempo que esperas y `Memory`, la memoria máxima que usó la orden. La cantidad de ejecuciones se elige sola.

## Compara dos órdenes

Si das varias órdenes, hyperfine compara cada una con la primera. `-n` le pone a cada una un nombre corto. A la derecha muestra el cambio respecto de la primera como porcentaje y, cuando la diferencia es grande, cuántas veces es más rápida o más lenta.

```sh
hyperfine -n texto 'sort numeros.txt' -n números 'sort -n numeros.txt'
```

```text
Benchmark 1: texto (43 runs)
                mean     ±       σ          min     …     max
  Wall Time     77.5 ms  ±     7.5 ms      64.7 ms  …    89.9 ms
  Memory        17.0 MiB ±     1.1 MiB     15.3 MiB …    18.7 MiB

Benchmark 2: números (38 runs)
                mean     ±       σ          min     …     max
  Wall Time     65.6 ms  ±     5.5 ms      54.7 ms  …    77.2 ms           -15.3%
  Memory        17.5 MiB ±     1.2 MiB     15.9 MiB …    18.7 MiB           +2.7%
```

Cuando dos resultados difieren menos que su dispersión, no concluyas que uno es más rápido.

## Reduce las variaciones

La primera ejecución de una orden que lee archivos suele ser más lenta. `--warmup 3` la ejecuta tres veces antes de medir. `-r 20` pide exactamente 20 ejecuciones. Si hay que restablecer algo antes de cada una, usa `--prepare`. Aquí borra el archivo comprimido que crea este mismo ejemplo, porque `gzip` se niega a sobrescribirlo.

```sh
hyperfine --warmup 3 -r 20 --prepare 'rm -f numeros.txt.gz' 'gzip -k numeros.txt'
```

```text
Benchmark 1: gzip -k numeros.txt (20 runs)
                mean     ±       σ          min     …     max
  Wall Time     74.6 ms  ±     2.9 ms      70.3 ms  …    80.3 ms
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB
```

## Prueba varios valores

`-L` recibe un nombre y una lista de valores separados por comas. hyperfine reemplaza `{nivel}` en la orden por cada valor y los mide todos. Para un rango de números, `-P nombre 1 8` hace lo mismo.

```sh
hyperfine -L nivel 1,6,9 'gzip -{nivel} -c numeros.txt'
```

```text
Benchmark 1: gzip -1 -c numeros.txt (140 runs)
                mean     ±       σ          min     …     max
  Wall Time     20.2 ms  ±     2.1 ms      16.2 ms  …    28.5 ms
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB

Benchmark 2: gzip -6 -c numeros.txt (38 runs)
                mean     ±       σ          min     …     max
  Wall Time     75.0 ms  ±     3.4 ms      68.1 ms  …    82.6 ms          +270.9%  (3.7x slower)
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB            0.0%

Benchmark 3: gzip -9 -c numeros.txt (13 runs)
                mean     ±       σ          min     …     max
  Wall Time    221.8 ms  ±    12.5 ms     204.8 ms  …   239.4 ms          +996.8%  (11.0x slower)
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB            0.0%
```

## Mide tuberías y guarda una tabla

hyperfine ejecuta las órdenes directamente, sin una shell. Para usar tuberías, redirecciones o `*`, añade `-S` y las ejecutará con `sh`. `--export-markdown` escribe además el resumen como una tabla de Markdown, lista para un informe. Si el archivo existe, lo sobrescribe.

```sh
hyperfine -S --export-markdown resultados.md 'sort numeros.txt | uniq' 'sort -u numeros.txt'
cat resultados.md
```

```text
| Command | Mean Wall Time [ms] | Change | Factor |
|:---|---:|---:|:---|
| `sort numeros.txt \| uniq` | 73.4 ± 5.4 |  |  |
| `sort -u numeros.txt` | 77.0 ± 5.7 | +4.9% |  |
```

El bloque anterior es la tabla que imprime `cat`, sin el informe habitual. Para analizar cada ejecución con otro programa, usa `--export-json`.

## Problemas comunes

**`contains unquoted shell syntax`.** La orden tiene una tubería u otro símbolo de la shell y hyperfine no adivina qué quisiste hacer. Añade `-S`.

```sh
hyperfine 'sort numeros.txt | uniq'
```

```text
Error: Command 'sort numeros.txt | uniq' contains unquoted shell syntax ('|').
Explicitly choose how to execute it:
  -S / --shell=default  Interpret shell syntax.
  -N / --shell=none     Run directly, passing '|' as a literal argument.
```

**La medición se detiene con `terminated with non-zero exit code`.** hyperfine se detiene cuando una orden falla. Ejecútala a mano o añade `--show-output` para ver por qué. Si el fallo es esperable, como en un `grep` que no encuentra nada, añade `-i`.

**Un aviso dice que la primera ejecución fue mucho más lenta (`significantly slower`).** Es probable que los archivos aún no estuvieran en memoria. Repite con `--warmup` para que esa ejecución lenta no se mida.

**Las órdenes muy cortas dan resultados irregulares.** Cuando una orden tarda pocos milisegundos, las pequeñas alteraciones pesan mucho. Dale más datos o haz más trabajo en cada ejecución.

## Para seguir

- [La documentación de hyperfine](https://github.com/sharkdp/hyperfine), con más ejemplos (en inglés).
- Ejecuta `man hyperfine` para ver todas las opciones y formatos de exportación.
