---
title: Da formato a tus scripts de shell con shfmt
description: Revisa y aplica un mismo formato a tus scripts de shell, guarda tu estilo en el proyecto y compruébalo antes de cada commit.
packages: [shfmt]
tested: {shfmt: 3.15.0}
updated: 2026-12-28
---
Los scripts de shell suelen mezclar estilos de sangría y de espacios, más cuando los edita más de una persona. shfmt los reescribe con un formato único, de modo que las revisiones muestran cambios reales y no espacios. Entiende shell POSIX, Bash y otros dialectos. Cambia el aspecto del código y no lo ejecuta.

Esta guía es para ti si tienes scripts en un proyecto y quieres que todos se vean igual.

## Crea dos scripts desordenados

Uno de los scripts tiene la sangría dispareja. El otro no tiene la extensión `.sh`, solo una primera línea que nombra su shell.

```sh
mkdir -p ~/shfmt-demo/scripts && cd ~/shfmt-demo
cat > scripts/respalda.sh <<'EOF'
#!/usr/bin/env bash
if [ -z "$1" ];then
      echo "falta la carpeta">&2
  exit 1
fi
for f in "$1"/*; do
case $f in
*.log) continue;;
*) echo "$f";   ;;
esac
done
function cuenta {   ls "$1"|wc -l ; }
EOF
printf '#!/bin/sh\necho   hola\n' > scripts/saluda
```

## Mira qué cambiaría

La opción `-d` imprime una diferencia y deja los archivos como están. Si le das una carpeta, shfmt busca dentro los scripts de shell, por la extensión o por esa primera línea.

```sh
shfmt -d scripts
```

```text
diff scripts/respalda.sh.orig scripts/respalda.sh
--- scripts/respalda.sh.orig
+++ scripts/respalda.sh
@@ -1,12 +1,12 @@
 #!/usr/bin/env bash
-if [ -z "$1" ];then
-      echo "falta la carpeta">&2
-  exit 1
+if [ -z "$1" ]; then
+	echo "falta la carpeta" >&2
+	exit 1
 fi
 for f in "$1"/*; do
-case $f in
-*.log) continue;;
-*) echo "$f";   ;;
-esac
+	case $f in
+	*.log) continue ;;
+	*) echo "$f" ;;
+	esac
 done
-function cuenta {   ls "$1"|wc -l ; }
+function cuenta { ls "$1" | wc -l; }
diff scripts/saluda.orig scripts/saluda
--- scripts/saluda.orig
+++ scripts/saluda
@@ -1,2 +1,2 @@
 #!/bin/sh
-echo   hola
+echo hola
```

## Guarda tu estilo en el proyecto

Por omisión shfmt usa tabuladores para la sangría. Para probar otro estilo, `-i 2` usa dos espacios y `-ci` sangra además las ramas de `case`. En lugar de escribirlas cada vez, anótalas en un archivo `.editorconfig`, que también leen muchos editores. La línea `root = true` detiene la búsqueda en las carpetas superiores y `[scripts/**]` aplica los ajustes a todo lo que hay dentro de `scripts`.

```sh
cat > .editorconfig <<'EOF'
root = true

[scripts/**]
indent_style = space
indent_size = 2
case_indent = true
EOF
shfmt -d scripts/respalda.sh
```

```text
diff scripts/respalda.sh.orig scripts/respalda.sh
--- scripts/respalda.sh.orig
+++ scripts/respalda.sh
@@ -1,12 +1,12 @@
 #!/usr/bin/env bash
-if [ -z "$1" ];then
-      echo "falta la carpeta">&2
+if [ -z "$1" ]; then
+  echo "falta la carpeta" >&2
   exit 1
 fi
 for f in "$1"/*; do
-case $f in
-*.log) continue;;
-*) echo "$f";   ;;
-esac
+  case $f in
+    *.log) continue ;;
+    *) echo "$f" ;;
+  esac
 done
-function cuenta {   ls "$1"|wc -l ; }
+function cuenta { ls "$1" | wc -l; }
```

## Aplica el formato

La opción `-w` escribe el resultado en los archivos y sustituye su contenido. Revisa antes la diferencia y, si la carpeta usa Git, ten tu trabajo guardado en un commit para poder volver atrás.

```sh
shfmt -w scripts
cat scripts/respalda.sh
```

```text
#!/usr/bin/env bash
if [ -z "$1" ]; then
  echo "falta la carpeta" >&2
  exit 1
fi
for f in "$1"/*; do
  case $f in
    *.log) continue ;;
    *) echo "$f" ;;
  esac
done
function cuenta { ls "$1" | wc -l; }
```

## Comprueba el formato de forma automática

La opción `-l` lista los archivos que difieren. Termina con un estado de error cuando hay al menos uno, y con éxito cuando no hay ninguno, que es lo que necesita un trabajo de integración continua o un gancho de Git.

```sh
printf 'echo    adios\n' > scripts/adios.sh
shfmt -l scripts || echo "hay archivos sin formato"
shfmt -w scripts
shfmt -l scripts && echo "todo con formato"
```

```text
scripts/adios.sh
hay archivos sin formato
todo con formato
```

Para comprobarlo antes de cada commit, crea el archivo `.git/hooks/pre-commit` con dos líneas, `#!/bin/sh` y `shfmt -d scripts`, y hazlo ejecutable con `chmod +x`. Así Git detiene el commit cuando algo no tiene el formato. El gancho revisa los archivos tal como están en el disco.

## Problemas comunes

**No se respeta el archivo `.editorconfig`.** Si pasas cualquier opción de análisis o de estilo, como `-i`, `-ci`, `-ln` o `-s`, shfmt deja de leer `.editorconfig` por completo. Elige un solo lugar para el estilo. `-d`, `-w` y `-l` no tienen este efecto.

**Un error de sintaxis impide dar formato.** shfmt tiene que entender un script antes de reescribirlo. Informa la línea y la columna y no toca el archivo.

```sh
printf '#!/bin/sh\nif true; then\n  echo\n' > roto.sh
shfmt -d roto.sh
```

```text
roto.sh:2:1: `if` statement must end with `fi`
```

**Sintaxis de Bash en un script de `sh`.** Con `#!/bin/sh` el script se lee como shell POSIX, así que lo que solo existe en Bash, como los arreglos, da error. Cambia la primera línea a Bash si esa es la shell que querías usar.

**El script sigue teniendo fallos.** shfmt da formato; no busca descuidos como las variables sin comillas. Eso lo hace un analizador como ShellCheck.

## Para seguir

- [El manual de shfmt](https://github.com/mvdan/sh/blob/v3.15.0/cmd/shfmt/shfmt.1.scd), con todas las opciones y propiedades de `.editorconfig` (en inglés).
- [EditorConfig](https://editorconfig.org/), para saber cómo se lee ese archivo (en inglés).
