---
title: Acorta la salida de tus órdenes para el agente con rtk
description: Ejecuta git, búsquedas, registros y pruebas con rtk, conéctalo a un agente de programación y mide cuánto texto te ahorraste.
packages: [rtk-oss]
tested: {rtk-oss: 1.4.0}
updated: 2026-12-28
---

Un agente de programación lee todo lo que imprime una orden, y ese texto se paga en tokens, las
unidades que cuentan los modelos. `rtk` ejecuta la orden por ti y muestra una versión más corta del
resultado. Sirve tanto si quien lee es el agente como si eres tú.

El paquete se llama `rtk-oss` y la orden, `rtk`. Trae la compilación que upstream publica solo con
código Apache-2.0: los filtros de órdenes y los hooks para agentes, sin el motor de proxy, que tiene
otra licencia. La telemetría está apagada mientras no la aceptes, y `rtk init` la pregunta con `Yes`
ya marcado.

## Prepara un proyecto de ejemplo

Estas órdenes crean un repositorio Git pequeño con un archivo de código, un registro y un cambio sin
confirmar:

```sh
mkdir -p ~/rtk-demo/src
cd ~/rtk-demo
git init -q -b main
git config user.name Ana
git config user.email ana@example.com
for i in $(seq 1 40); do
  printf 'def price%d(x):\n    return x + %d\n\n' "$i" "$i"
done > src/shop.py
for i in $(seq 1 30); do echo "10:00:$i INFO request ok"; done > app.log
echo "10:01:00 ERROR database timeout" >> app.log
echo "10:01:00 ERROR database timeout" >> app.log
git add -A
git commit -qm "Add demo shop"
sed -i 's/return x + 3$/return x * 3/' src/shop.py
echo "call the supplier" > notes.txt
```

## Compara una orden con su versión corta

Pon `rtk` delante de la orden que ya usas:

```sh
git status
rtk git status
```

```text
On branch main
Changes not staged for commit:
  (use "git add <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
	modified:   src/shop.py

Untracked files:
  (use "git add <file>..." to include in what will be committed)
	notes.txt

no changes added to commit (use "git add" and/or "git commit -a")
* main
 M src/shop.py
?? notes.txt
```

El segundo resultado conserva la rama, el archivo cambiado y el archivo nuevo, y quita los consejos.
Pasa lo mismo con los listados y el historial, con `rtk ls` y `rtk git log`.

## Busca sin llenar la pantalla

`rtk grep` acepta las opciones de `grep`. Cuando un archivo tiene muchas coincidencias, muestra las
primeras y dice cuántas dejó fuera:

```sh
rtk grep return src/shop.py
```

```text
40 matches in 1 files:

return x + 1
return x + 2
…
return x + 25
  +15 more in src/shop.py [+15 hidden: rtk recall …]
```

El resto no se pierde: `rtk` guarda la salida completa en tu equipo, 30 días por omisión. Cada salida
guardada tiene un código, que aparece al final de esa última línea y en la lista de
`rtk recall --list`. Aquí `awk` toma el código de la entrada más reciente, y `--from 39` imprime esa
salida desde la línea 39:

```sh
rtk recall --list
hash=$(rtk recall --list | awk 'NR==2 {print $1}')
rtk recall "$hash" --from 39
```

```text
HASH               COMMAND                      LINES  HIDDEN      ORIG  EXIT TRUNC
…   grep_0_src_shop_py              40      15      1.2K     - 
src/shop.py:116:return x + 39
src/shop.py:119:return x + 40
```

Para leer solo el principio de un archivo, usa `rtk read` con `--head-lines`:

```sh
rtk read src/shop.py --head-lines 5
```

## Quédate con lo que falló

En un registro, `rtk log` cuenta los mensajes por nivel y agrupa los errores repetidos:

```sh
rtk log app.log
```

```text
Log Summary
   [error] 2 errors (1 unique)
   [warn] 0 warnings (0 unique)
   [info] 30 info messages

[ERRORS]
   [×2] 10:01:00 ERROR database timeout
```

En las pruebas, `rtk` reconoce ejecutores como pytest. Este bloque instala pytest con APT, escribe
una función con un error y ejecuta sus dos pruebas:

```sh
sudo apt-get install -y python3-pytest
printf 'def add(a, b):\n    return a - b\n' > calc.py
printf 'from calc import add\n\ndef test_add():\n    assert add(2, 3) == 5\n\ndef test_zero():\n    assert add(0, 0) == 0\n' > test_calc.py
rtk pytest -q
```

```text
…
Pytest: 1 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_add
     test_calc.py:4: in test_add
     E   assert -1 == 5
     E    +  where -1 = add(2, 3)
```

El resultado dice qué prueba falló, en qué línea y con qué valores, y omite el resto. Para cualquier
otra orden, `rtk err` imprime solo las líneas de error y conserva el estado de salida:

```sh
rtk err sh -c 'echo building; echo "error: missing config.json" >&2; exit 2'
```

```text
error: missing config.json
```

## Conecta tu agente de programación

Un hook es un programa pequeño que el agente llama antes de ejecutar una orden. El de `rtk` cambia
`git status` por `rtk git status`, así que no escribes el prefijo. `rtk rewrite` muestra en qué se
convierte una orden:

```sh
rtk rewrite 'git status'
echo
rtk rewrite 'cat notes.txt && ls'
echo
```

`rtk init` configura el hook. Con `-g` lo hace para tu usuario, y con `--dry-run` solo enumera los
archivos que cambiaría. Este es el plan para Claude Code:

```sh
rtk init -g --agent claude --dry-run
```

Si estás de acuerdo, aplícalo. `--auto-patch` acepta el cambio en `~/.claude/settings.json` sin
preguntar. En una terminal, después pregunta por la telemetría: pulsa `n` y luego Intro para
rechazarla. Las dos últimas órdenes la apagan y lo confirman:

```sh
rtk init -g --agent claude --auto-patch
rtk telemetry disable
rtk telemetry status
```

Reinicia el agente al terminar. Para otros agentes, `rtk init --help` enumera los nombres que acepta
`--agent` y opciones como `--codex` y `--gemini`. El agente `maki` no necesita configuración: usa
`rtk` cuando está instalado. Para quitar lo que se añadió:

```sh
rtk init -g --uninstall
```

## Mira cuánto ahorraste

`rtk` anota cada orden que ejecuta en una base de datos local:

```sh
rtk gain
```

El informe muestra el número de órdenes, los tokens estimados antes y después, y una tabla por orden.
Si quitaste el hook, avisa además de que no hay ninguno instalado. Añade `--history` para ver las
últimas órdenes, o `--project` para contar solo la carpeta actual.

## Problemas comunes

- **A la salida parece faltarle algo.** Usa el código de la última línea con `rtk recall`, o ejecuta
  la orden sin filtros con `rtk bypass`, por ejemplo `rtk bypass git status`.
- **`rtk rg` o `rtk tree` fallan.** Por debajo, `rtk` ejecuta el programa real. Instálalo con
  `sudo apt-get install ripgrep tree`.
- **`rtk grep return src` dice que `src` es un directorio.** Igual que con `grep`, añade `-r` para
  buscar en una carpeta.
- **`rtk llm-proxy` dice que no encuentra `rtk-proxy`.** Ese proxy es la parte con otra licencia y
  este paquete no lo incluye. Los hooks y los filtros funcionan sin él.

## Para seguir

- [Documentación oficial](https://www.rtk-ai.app/docs/)
- [Código fuente y configuración de agentes](https://github.com/rtk-ai/rtk)
- [Detalles de la telemetría](https://github.com/rtk-ai/rtk/blob/master/docs/TELEMETRY.md)
