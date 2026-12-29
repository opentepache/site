---
title: Averigua qué modelos de IA corren en tu equipo con llmfit
description: Revisa tu RAM y la memoria de tu tarjeta gráfica, compara modelos de lenguaje y elige uno antes de descargar varios gigabytes.
packages: [llmfit]
tested: {llmfit: 1.1.28}
updated: 2026-12-28
---
llmfit lee tu procesador, tu memoria y tu tarjeta gráfica, y te dice qué modelos de lenguaje (los programas que hay detrás de los asistentes de conversación y de programación) podrían funcionar ahí. Sirve para saberlo antes de descargar varios gigabytes que quizá no quepan.

No necesita una cuenta. Trae su propia lista de modelos, y las órdenes de esta guía trabajan con esa copia. Algunas acciones sí salen hacia otros servicios: `search` consulta Hugging Face, un sitio público de modelos, cuando no encuentra nada localmente, y también lo hacen las descargas y las actualizaciones de la lista. Además, la vista de pantalla completa arranca una pequeña página web en tu equipo, en `127.0.0.1:8787`; agrega `--no-dashboard` si no la quieres.

## Mira lo que detecta llmfit

```sh
llmfit --version
llmfit system
```

```text
llmfit 1.1.28
…
```

La segunda orden muestra tu CPU, la RAM total y disponible, y tu GPU con su memoria propia, llamada VRAM. Esas dos cantidades deciden casi todas las respuestas. Un modelo que cabe en la VRAM corre en la tarjeta; el que no, se reparte con la RAM o corre en la CPU, y va mucho más lento.

## Pide sugerencias para una tarea

Pide tres modelos para programar:

```sh
llmfit recommend -n 3 --use-case coding --csv | cut -d, -f1,6,13,14
```

`--use-case` también acepta `general`, `reasoning`, `chat`, `multimodal` y `embedding`. `--csv` entrega valores separados por comas, y `cut` deja cuatro columnas: nombre, qué tan bien cabe, tokens por segundo estimados (un token es un trozo de palabra) y memoria necesaria en GB. Sin ellos, la respuesta es un texto largo en JSON.

La lista ordena todo lo que está publicado, incluidas las versiones que suben particulares. Revisa quién publica un modelo antes de confiar en él. Para limitar las licencias, agrega `--license apache-2.0,mit`.

## Compara los modelos que te interesan

Da tu propia lista con `--models`. Para que obtengas en cualquier equipo los mismos números de abajo, este ejemplo simula uno conocido, que se elige con `--profile`:

```sh
M="Qwen/Qwen3-8B,Qwen/Qwen3-14B,Qwen/Qwen3-32B"
llmfit --profile nvidia-rtx-4090 recommend --models "$M" --csv | cut -d, -f1,6,13,14,18
```

```text
name,fit_level,estimated_tps,memory_required_gb,best_quant
Qwen/Qwen3-14B,good,37.5,15.43,Q8_0
Qwen/Qwen3-8B,perfect,67.7,9.03,Q8_0
Qwen/Qwen3-32B,marginal,27.1,22.76,Q5_K_M
```

La última columna es la cuantización: cuánto está comprimido el modelo. Un número menor, como Q4 en lugar de Q8, ocupa menos memoria y pierde algo de calidad. `marginal` quiere decir que cabe con poco margen.

Quita `--profile nvidia-rtx-4090` para evaluar tu equipo. También puedes describir uno que estés pensando comprar:

```sh
llmfit --memory 8G --ram 16G recommend --models "$M" --csv | cut -d, -f1,6,13,14,18
```

`--memory` fija la VRAM y `--ram` la memoria del sistema. `llmfit hardware list` muestra los perfiles que vienen preparados.

## Averigua lo que pide un modelo

`plan` funciona al revés: tú nombras el modelo y te dice qué equipo necesita. El contexto es cuánto texto tiene presente el modelo a la vez, contado en tokens:

```sh
llmfit plan Qwen/Qwen3-8B --quant Q4_K_M --context 8192 | sed -n '/Minimum Hardware/,/CPU Cores/p'
llmfit plan Qwen/Qwen3-8B --quant Q4_K_M --context 32768 | sed -n '/Minimum Hardware/,/CPU Cores/p'
```

```text
Minimum Hardware:
  VRAM: 5.7 GB
  RAM: 8.0 GB
  CPU Cores: 4
Minimum Hardware:
  VRAM: 9.1 GB
  RAM: 8.0 GB
  CPU Cores: 4
```

`sed` muestra solo esa parte del informe. Un contexto cuatro veces más largo pide 3.4 GB más de VRAM, así que solicita solo el que vayas a usar.

## Recorre todos los modelos

Sin suborden, llmfit abre una tabla de pantalla completa:

```sh norun
llmfit --no-dashboard
```

| Tecla | Qué hace |
| --- | --- |
| Arriba y Abajo, o k y j | Recorre la lista |
| / | Busca por nombre; Esc sale de la búsqueda y Ctrl + u la borra |
| Enter | Muestra los detalles de un modelo |
| f | Cambia qué niveles de ajuste se ven |
| s | Cambia el orden |
| p | Abre el plan del modelo elegido |
| S | Simula otra RAM, VRAM y núcleos |
| h | Muestra todas las teclas |
| q | Sale |

La tecla `b` abre una clasificación con velocidades medidas por otras personas. Una parte viene con llmfit y el resto se pide al servicio localmaxxing.com cuando la abres.

## Problemas comunes

**La GPU o su memoria salen mal.** La detección depende de los controladores. Indica tú la cantidad, por ejemplo con `llmfit --memory 8G system`. Con tarjetas NVIDIA, comprueba que `nvidia-smi` funcione.

**`Multiple models match` o `is ambiguous`.** El nombre que diste a `info` o a `plan` forma parte de muchos. Copia el completo, con quien lo publica, como `Qwen/Qwen3-8B`.

**La velocidad real no coincide con la tabla.** Las cifras son estimaciones, y `llmfit info Qwen/Qwen3-8B` declara un error de alrededor del 30 por ciento. Úsalas para comparar modelos, no como promesa.

**Falta un modelo reciente.** `llmfit update` descarga entradas nuevas de Hugging Face, y `llmfit update --status` muestra lo que tienes guardado.

## Para seguir

- [Documentación de llmfit](https://github.com/AlexsJones/llmfit#readme), en inglés, con todas las opciones.
- [Guía de la vista de pantalla completa](https://github.com/AlexsJones/llmfit/blob/main/docs/tui.md), en inglés.
