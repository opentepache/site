---
title: Primeros pasos con Neovim 0.13
description: Edita y guarda archivos, sustituye texto, crea tu init.lua y activa un servidor de lenguaje en Neovim sin instalar plugins.
packages: [neovim]
tested: {neovim: 0.13.0}
updated: 2026-12-28
---
Neovim es un editor de texto para la terminal basado en Vim. Se maneja con el teclado y tiene modos: en el modo normal las teclas son órdenes, y en el modo de inserción escriben texto. Esta guía es para quien acaba de instalarlo y quiere usarlo con archivos de configuración y código.

Al final vas a saber editar y guardar, sustituir texto, tener una configuración propia y ver los errores de un programa de Python mientras lo editas. Para esto último se usa un servidor de lenguaje, un programa aparte que analiza el código y que instalarás con APT.

## Prepara una carpeta de práctica

La variable `NVIM_APPNAME` le indica a Neovim qué carpeta de configuración usar. Con ella practicas sin tocar la configuración que ya tengas en `~/.config/nvim`. Vale solo para la terminal donde la defines.

```sh
export NVIM_APPNAME=nvim-guia
mkdir -p ~/nvim-demo && cd ~/nvim-demo
cat > server.conf <<'EOF'
host = old.example.com
port = 8080
backup = old.example.com
EOF
```

## Abre, escribe y guarda

Abre un archivo, exista o no:

```sh norun
nvim notas.txt
```

| Tecla | Qué hace |
|---|---|
| `i` | Entra en el modo de inserción |
| `Esc` | Vuelve al modo normal |
| `u` | Deshace el último cambio |
| `Ctrl+r` | Rehace |
| `/texto` y `Enter` | Busca; `n` salta a la siguiente coincidencia |
| `:w` y `Enter` | Guarda |
| `:q` y `Enter` | Sale |
| `:wq` y `Enter` | Guarda y sale |

Dentro de Neovim, `:Tutor` abre una lección interactiva para practicar los movimientos.

## Cambia un texto en todo el archivo

La orden `:%s/viejo/nuevo/g` sustituye texto: `%` abarca todo el archivo y `g` todas las apariciones de cada línea. Si añades `c` al final, Neovim pregunta antes de cada cambio.

También puedes ejecutarla desde la terminal, sin abrir la pantalla del editor. `--headless` arranca sin interfaz y cada `-c` ejecuta una orden. Esto sobrescribe el archivo:

```sh
nvim --headless server.conf -c '%s/old\.example\.com/new.example.com/g' -c 'wq'
echo
cat server.conf
```

```text
"server.conf" "server.conf" 3L, 60B written
host = new.example.com
port = 8080
backup = new.example.com
```

El punto va precedido de `\` porque en una búsqueda significa «cualquier carácter».

## Guarda tus ajustes en init.lua

`init.lua` es el archivo que Neovim lee al arrancar. Se escribe en el lenguaje Lua. Este ejemplo numera las líneas, ignora mayúsculas al buscar salvo que escribas alguna, sangra con 4 espacios, recuerda el historial de deshacer entre sesiones y guarda con la barra espaciadora seguida de `w`:

```sh
mkdir -p ~/.config/nvim-guia
cat > ~/.config/nvim-guia/init.lua <<'EOF'
vim.g.mapleader = ' '
vim.o.number = true
vim.o.ignorecase = true
vim.o.smartcase = true
vim.o.expandtab = true
vim.o.shiftwidth = 4
vim.o.undofile = true
vim.keymap.set('n', '<leader>w', '<cmd>write<cr>')
EOF
nvim --headless +'set number? shiftwidth? ignorecase?' +q
echo
```

```text
  number  shiftwidth=4  ignorecase
```

`+` es la forma corta de `-c`, y el signo `?` pregunta el valor de una opción. `:help` seguido del nombre explica cada una.

## Trabaja con varios archivos

| Tecla u orden | Qué hace |
|---|---|
| `:e archivo` | Abre otro archivo |
| `:ls` | Muestra los archivos abiertos, cada uno con un número |
| `:b 2` | Cambia al archivo número 2 |
| `:vsplit archivo` | Lo abre en una ventana al lado |
| `Ctrl+w` y luego `w` | Pasa a la siguiente ventana |
| `:terminal` | Abre una shell dentro del editor |
| `Ctrl+\` y luego `Ctrl+n` | Sale del modo de terminal |

## Activa un servidor de lenguaje

Neovim ya sabe hablar con servidores de lenguaje; falta indicarle cuál usar y para qué archivos. Instala el de Python y el analizador que detecta errores, con `sudo` porque es APT:

```sh
sudo apt-get install -y python3-pylsp python3-pyflakes
```

Añade la configuración al final de `init.lua`. `cmd` es el programa, `filetypes` los archivos que atiende y `root_markers` los nombres que señalan la carpeta raíz de un proyecto. La primera línea muestra cada error al lado de su línea:

```sh
cat >> ~/.config/nvim-guia/init.lua <<'EOF'
vim.diagnostic.config({ virtual_text = true })
vim.lsp.config('pylsp', {
  cmd = { 'pylsp' },
  filetypes = { 'python' },
  root_markers = { 'pyproject.toml', '.git' },
})
vim.lsp.enable('pylsp')
EOF
printf 'def double(n):\n    return n * 2\n\n\nprint(double(21))\nprint(total)\n' > main.py
```

Al abrir `main.py` verás el aviso junto a la línea 6. Para comprobarlo desde la terminal, esta orden espera hasta 20 segundos a que llegue el análisis y lo imprime:

```sh
nvim --headless main.py +'lua vim.wait(20000, function() return #vim.diagnostic.get(0) > 0 end) for _, d in ipairs(vim.diagnostic.get(0)) do print(d.lnum + 1, d.message) end' +q
echo
```

```text
6 undefined name 'total'
```

| Tecla | Qué hace |
|---|---|
| `]d` y `[d` | Salta al diagnóstico siguiente o anterior |
| `K` | Muestra la documentación de lo que está bajo el cursor |
| `Ctrl+]` | Va a la definición |
| `grr` | Lista las referencias |
| `grn` | Cambia el nombre en todos los usos |

Cuando quieras usar esta configuración a diario, cópiala a la carpeta normal. `-n` evita sobrescribir un `init.lua` que ya exista:

```sh
mkdir -p ~/.config/nvim
cp -n ~/.config/nvim-guia/init.lua ~/.config/nvim/
unset NVIM_APPNAME
```

## Problemas comunes

**`E37: No write since last change` al salir.** Hay cambios sin guardar. Usa `:wq` para guardarlos o `:q!` para descartarlos.

**No puedes pegar en otro programa lo que copiaste.** `y` copia solo dentro de Neovim; `"+y` copia la selección al portapapeles del sistema. Para eso Neovim usa una herramienta externa, y si no la hay, depende de que tu terminal permita a los programas escribir en el portapapeles. `:checkhealth vim.provider` dice qué herramienta encontró. Si no hay ninguna, instala con APT `wl-clipboard` en un escritorio Wayland o `xclip` en X11.

**No aparece ningún diagnóstico.** Ejecuta `:checkhealth vim.lsp` con el archivo abierto. Ahí se ve qué servidores están activados y si alguno se conectó.

**Tus ajustes no se aplican.** Comprueba `echo $NVIM_APPNAME`. Si tiene un valor, Neovim lee `~/.config/` seguido de ese nombre, no `~/.config/nvim`.

## Para seguir

- [Documentación de Neovim](https://neovim.io/doc/), en inglés; es la misma que abre `:help`.
- [Guía de Lua en Neovim](https://neovim.io/doc/user/lua-guide/), para ampliar tu `init.lua`.
