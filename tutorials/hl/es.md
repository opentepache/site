---
title: Lee registros JSON y logfmt con comodidad usando hl
description: Convierte registros JSON y logfmt en líneas legibles, fíltralos por nivel, campo u hora, une varios archivos y síguelos en vivo.
packages: [hl]
tested: {hl: 0.36.8}
updated: 2026-12-28
---
Muchos programas escriben sus registros como un objeto JSON por línea, o en logfmt, una lista de pares `clave=valor`. Los dos formatos son buenos para las máquinas y cansados para las personas. hl reescribe cada entrada como una línea con la hora, el nivel y el mensaje primero, y los demás campos después.

Esta guía es para quien mantiene servicios y lee sus registros. hl trabaja sobre tus archivos y sobre lo que le envíe otro programa; no necesitas una cuenta ni un servidor.

## Prepara dos registros de ejemplo

Por omisión, hl abre el resultado en un paginador, un programa como `less` que permite desplazarse; con `q` se cierra. Para ver todo directamente en la terminal mientras practicas, apágalo con una variable:

```sh
export HL_PAGING=never
mkdir -p ~/hl-demo
cd ~/hl-demo
cat > api.log <<'EOF'
{"ts":"2026-12-28T09:00:01Z","level":"info","msg":"server started","port":8080}
{"ts":"2026-12-28T09:05:40Z","level":"debug","msg":"cache miss","key":"user:42"}
{"ts":"2026-12-28T09:07:02Z","level":"warn","msg":"request","path":"/orders","status":200,"duration":1.8}
{"ts":"2026-12-28T09:09:13Z","level":"error","msg":"request","path":"/orders","status":500,"duration":0.4}
EOF
cat > worker.log <<'EOF'
ts=2026-12-28T09:01:00Z level=info msg="worker ready" queue=mail
ts=2026-12-28T09:09:12Z level=error msg="job failed" queue=mail error="database timeout"
EOF
hl api.log
```

```text
2026-12-28 09:00:01.000 [INF] server started › port=8080
2026-12-28 09:05:40.000 [DBG] cache miss › key=user:42
2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
2026-12-28 09:09:13.000 [ERR] request › path=/orders status=500 duration=0.4
```

## Quédate con lo que importa

`-l` muestra un nivel y todo lo más grave. Con `w` obtienes advertencias y errores:

```sh
hl -l w api.log
```

```text
2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
2026-12-28 09:09:13.000 [ERR] request › path=/orders status=500 duration=0.4
```

`-f` filtra por el valor de un campo: `=` debe ser igual, `!=` distinto y `~=` contener. Para condiciones con números o varias alternativas, usa `-q`:

```sh
hl -q 'status >= 500 or duration > 1' api.log
```

Salen las mismas dos líneas: una tardó más de un segundo y la otra falló. Para acotar las horas, usa `--since` y `--until`:

```sh
hl --since '2026-12-28 09:05:00' --until '2026-12-28 09:08:00' api.log
```

```text
2026-12-28 09:05:40.000 [DBG] cache miss › key=user:42
2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
```

Con registros recientes también valen formas más cortas, como `--since -1h` o `--since today`.

## Une varios archivos por hora

Dale a hl todos los archivos y agrega `--sort`. Intercala las entradas en el orden en que ocurrieron, aunque un archivo sea JSON y el otro logfmt:

```sh
hl --sort api.log worker.log
```

```text
#0 │ api.log    │ 2026-12-28 09:00:01.000 [INF] server started › port=8080
#1 │ worker.log │ 2026-12-28 09:01:00.000 [INF] worker ready › queue=mail
#0 │ api.log    │ 2026-12-28 09:05:40.000 [DBG] cache miss › key=user:42
#0 │ api.log    │ 2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
#1 │ worker.log │ 2026-12-28 09:09:12.000 [ERR] job failed › queue=mail error="database timeout"
#0 │ api.log    │ 2026-12-28 09:09:13.000 [ERR] request › path=/orders status=500 duration=0.4
```

Las primeras columnas indican de qué archivo viene cada línea. Los archivos comprimidos, por ejemplo `.gz`, se leen igual.

## Elige campos y zona horaria

`-h` oculta un campo. `'*'` significa todos, y con un `!` delante recuperas uno:

```sh
hl -l e -h '*' -h '!status' api.log
```

```text
2026-12-28 09:09:13.000 [ERR] request › status=500 ...
```

Los puntos avisan que hay campos ocultos. Las horas se muestran en UTC, así que pueden no coincidir con tu reloj; `-L` usa tu zona local y `--time-zone` recibe un nombre:

```sh
hl -l e --time-zone America/Mexico_City worker.log
```

```text
2026-12-28 03:09:12.000 [ERR] job failed › queue=mail error="database timeout"
```

Para obtener las líneas originales de lo que filtraste, por ejemplo para otro programa, agrega `-r`.

## Sigue los registros en vivo

`-F` sigue leyendo los archivos y muestra las entradas nuevas conforme llegan, ordenadas por hora. Con `Ctrl + c` se detiene:

```sh norun
hl -F api.log worker.log
```

hl también lee de una tubería, y entiende el JSON que produce el diario del sistema:

```sh norun
journalctl -o json -n 200 | hl
journalctl -o json -f | hl -P
```

La primera muestra las últimas 200 entradas del diario; la segunda lo sigue. `-P` apaga el paginador. Es posible que solo veas tus propias entradas, salvo que tu usuario esté en el grupo que puede leer el diario completo.

## Problemas comunes

**Cada línea trae un prefijo antes del JSON.** Algunas herramientas anteponen un nombre o una fecha, y entonces hl deja la línea como está. Agrega `--allow-prefix`.

**La pantalla se queda en un visor y no vuelve el indicador.** Es el paginador. Pulsa `q`, o usa `-P` cuando no lo quieras.

**Un filtro no devuelve nada.** Compara tu condición con una entrada original, que puedes ver con `-r`. En los nombres de los campos, hl no distingue mayúsculas y trata `-` y `_` como iguales; cualquier otra diferencia cuenta.

**Un filtro con `!=` deja fuera demasiado.** También descarta las entradas que no tienen el campo. Para conservarlas, agrega `?`, como en `-f 'status?!=200'`.

## Para seguir

- [Documentación de hl](https://github.com/pamburus/hl#readme), en inglés, con el lenguaje de consultas completo y la configuración.
