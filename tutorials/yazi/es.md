---
title: Administra archivos desde la terminal con yazi
description: Recorre carpetas con vista previa, copia, renombra y borra archivos, busca por nombre o contenido y sigue en la misma carpeta al salir.
packages: [yazi]
tested: {yazi: 26.9.1}
updated: 2026-12-28
---
Yazi es un gestor de archivos que funciona dentro de la terminal. Muestra tres columnas: la carpeta superior, la actual y una vista previa de lo que señala el cursor. Te mueves con el teclado y actúas sobre los archivos sin escribir sus rutas.

Esta guía es para quien pasa tiempo en la terminal, en su equipo o por SSH, y quiere ver lo que está moviendo o borrando. Para buscar, yazi se apoya en otros dos programas, fd y ripgrep, que agregas en la sección siguiente.

## Prepara una carpeta de ejemplo

Instala los dos programas de búsqueda con APT. Hace falta `sudo` porque se instala software del sistema:

```sh
sudo apt-get install -y fd-find ripgrep
```

Crea algunos archivos para practicar:

```sh
mkdir -p ~/yazi-demo/docs ~/yazi-demo/photos ~/yazi-demo/src
cd ~/yazi-demo
cat > README.md <<'EOF'
# Proyecto de ejemplo
EOF
cat > docs/notes.txt <<'EOF'
reunión el lunes
EOF
cat > src/main.py <<'EOF'
print("hola")
EOF
find . -type f | sort
```

```text
./README.md
./docs/notes.txt
./src/main.py
```

## Muévete por las carpetas

Abre yazi en la carpeta de ejemplo:

```sh norun
yazi ~/yazi-demo
```

La línea de abajo muestra el tamaño, el nombre y los permisos del elemento actual.

| Tecla | Qué hace |
| --- | --- |
| Arriba y Abajo, o k y j | Mueve el cursor |
| Derecha o l | Entra en la carpeta |
| Izquierda o h | Sube a la carpeta superior |
| J y K | Desplaza la vista previa hacia abajo y hacia arriba |
| . | Muestra u oculta los archivos ocultos |
| F1 o ~ | Enumera todas las teclas |
| q | Sale |

## Quédate en la última carpeta al salir

Un programa no puede cambiar la carpeta de la shell que lo abrió. Para resolverlo, yazi puede anotar en un archivo la última carpeta que visitaste, y una función pequeña de la shell lo lee. Esto agrega la función, llamada `y`, a los ajustes de Bash:

```sh
cat >> ~/.bashrc <<'EOF'
y() {
    local last dir
    last="$(mktemp)"
    command yazi "$@" --cwd-file="$last"
    IFS= read -r -d '' dir < "$last"
    [ -d "$dir" ] && builtin cd -- "$dir"
    command rm -f -- "$last"
}
EOF
source ~/.bashrc
```

Desde ahora ábrelo con `y`. Si sales con `q`, la terminal queda en la carpeta que estabas mirando. Si sales con `Q`, queda donde estaba.

```sh norun
y
```

En Zsh sirve la misma función, en `~/.zshrc`. Fish necesita otra sintaxis, que está en la documentación oficial.

## Copia, renombra y borra

Pulsa `Space` sobre cada archivo que quieras marcar. Si no hay ninguno marcado, la acción se aplica al que señala el cursor.

| Tecla | Qué hace |
| --- | --- |
| Space | Marca o desmarca |
| y | Copia |
| x | Corta |
| p | Pega en la carpeta actual |
| r | Renombra |
| a | Crea un archivo; si el nombre termina en `/`, crea una carpeta |
| d | Envía a la papelera, después de confirmar con `y` |
| D | Borra definitivamente, después de confirmar |

`D` no pasa por la papelera, así que revisa antes la lista del cuadro de confirmación. Para recuperar algo que quitaste con `d`, pulsa `g` y luego `t` para abrir la papelera, pon el cursor encima, pulsa `O` y elige `Restore selected files` (restaurar los archivos seleccionados). Con `H` vuelves a la carpeta de la que venías.

## Encuentra archivos

Hay dos tipos de búsqueda. La primera trabaja sobre la lista que tienes delante. La segunda recorre también las subcarpetas.

| Tecla | Qué hace |
| --- | --- |
| f | Deja solo los nombres que coinciden con lo que escribes |
| / | Salta a un nombre que coincide; `n` va al siguiente |
| s | Busca por nombre en todas las subcarpetas |
| S | Busca dentro del contenido de los archivos |
| Esc | Sale de la búsqueda o del filtro |

En la carpeta de ejemplo, pulsa `s`, escribe `main` y pulsa `Enter`: aparece `src/main.py`. Con `S` y la palabra `lunes` obtienes `docs/notes.txt`.

## Abre un archivo

`Enter` abre el archivo señalado. Los de texto se abren en el editor que indica la variable `EDITOR`, o en `vi` si no está definida. Para elegir el tuyo, defínela en `~/.bashrc`, por ejemplo con `export EDITOR=nano`. Al cerrar el editor vuelves a yazi.

## Problemas comunes

**Los iconos se ven como cuadros o símbolos raros.** Yazi los dibuja con caracteres de una tipografía Nerd Font. Instala una de ellas en el equipo donde se abre tu terminal y elígela en los ajustes de la terminal.

**`s` o `S` no hacen nada.** Sin fd ni ripgrep, la búsqueda termina sin resultados y sin avisar. Comprueba que `fd-find` y `ripgrep` estén instalados, como en la sección de preparación.

**Las imágenes no se ven, o se ven toscas.** Depende de la terminal, que necesita alguna forma de dibujar imágenes; la documentación enumera las que sirven. Algunas vistas previas requieren además otros programas, por ejemplo `ffmpeg` para los videos y `poppler-utils` para los documentos PDF.

**No aparece un archivo que sabes que está.** Seguramente su nombre empieza con un punto. Pulsa `.` para mostrar los ocultos.

## Para seguir

- [Documentación de yazi](https://yazi-rs.github.io/docs/quick-start), en inglés, con las teclas y los ajustes.
- [Terminales que muestran imágenes](https://yazi-rs.github.io/docs/image-preview), en inglés, y los ajustes que necesita tmux.
- [Código fuente y notas de cada versión](https://github.com/sxyazi/yazi).
