---
title: Configura un prompt útil en tu shell con Starship
description: Activa Starship en Bash, elige símbolos que tu terminal pueda mostrar, ajusta lo que dice el prompt y añade tu propia información.
packages: [starship]
tested: {starship: 1.28.1}
updated: 2026-12-28
---
Starship dibuja el prompt, el texto que aparece antes de que escribas una orden. Muestra lo que importa en la carpeta actual: la rama de Git, si hay cambios sin guardar en un commit, la versión de un proyecto o cuánto tardó la última orden. Lo que no viene al caso no aparece.

Esta guía es para quien usa Bash y quiere esa información sin programar su propio prompt. Usa Git para el proyecto de ejemplo y no necesita ninguna cuenta.

## Actívalo

Crea un proyecto pequeño y carga Starship desde `~/.bashrc`:

```sh
mkdir -p ~/starship-demo && cd ~/starship-demo
git init -q -b main
printf '{"name": "demo", "version": "1.2.3"}\n' > package.json
echo 'write the docs' > TODO.md
echo 'eval "$(starship init bash)"' >> ~/.bashrc
source ~/.bashrc
```

El prompt cambia de inmediato. En Zsh la línea es `eval "$(starship init zsh)"` y en Fish, `starship init fish | source`.

## Usa símbolos que tu terminal pueda mostrar

Algunos de los iconos que Starship dibuja de forma predeterminada solo existen en una Nerd Font, una tipografía con símbolos adicionales. Sin ella puedes ver cuadros vacíos. Un preset es una configuración ya preparada; este usa texto corriente:

```sh
mkdir -p ~/.config
starship preset plain-text-symbols -o ~/.config/starship.toml
```

El archivo `~/.config/starship.toml` guarda tu configuración. Si ya existe, Starship se niega a sobrescribirlo a menos que añadas `--force`, así que haz una copia antes de usarlo. `starship preset --list` muestra los demás presets. Si ya usas una Nerd Font, puedes saltarte este paso.

## Averigua qué significa cada parte

`starship explain` describe cada pieza del prompt en la carpeta donde estás:

```sh
starship explain
```

```text
 Here's a breakdown of your prompt:
 starship-demo   -  The current working directory
 on git main     -  The active branch of the current Git repo
 [?]              -  Symbols representing the state of the current Git repo, filtered to your current directory
 is pkg v1.2.3   -  The package version of the current directory's project
 via nodejs      -  The currently installed version of NodeJS
 >               -  A character (usually an arrow) beside where the text is entered in your terminal
```

`[?]` indica que Git ve archivos que todavía no sigue. `nodejs` aparece por el archivo `package.json`; si Node.js está instalado, se muestra también su versión. Tu lista puede tener más partes, según tu sistema.

## Ajusta lo que muestra

`starship config` cambia un ajuste del archivo. Cada parte del prompt se llama módulo y sus ajustes se escriben como `módulo.opción`:

```sh
starship config cmd_duration.min_time 1000
starship config directory.truncation_length 2
starship config add_newline false
```

La primera línea muestra la duración de las órdenes que tardan 1000 milisegundos (un segundo) o más, en vez de dos segundos. La segunda conserva solo las dos últimas carpetas de la ruta. La tercera quita la línea en blanco anterior a cada prompt. `starship module` imprime un solo módulo, así que puedes comprobar el resultado sin esperar a que una orden tarde:

```sh
mkdir -p a/b/c && cd a/b/c
starship module directory
echo
starship module cmd_duration --cmd-duration 1234
echo
cd ~/starship-demo
```

```text
b/c 
took 1s 
```

Dentro de un repositorio de Git la ruta nunca sube por encima de su carpeta principal: ahí ves `starship-demo` y no `~/starship-demo`.

## Añade tu propia información

Un módulo propio (`custom`) ejecuta una orden y muestra lo que devuelve. Este cuenta las líneas de `TODO.md` que no están vacías y solo aparece en las carpetas que tienen ese archivo:

```sh
cat >> ~/.config/starship.toml <<'EOF'

[custom.todo]
description = "Lines in TODO.md"
command = "grep -c . TODO.md"
detect_files = ["TODO.md"]
format = "[todo $output](bold yellow) "
EOF
starship module custom.todo
echo
```

```text
todo 1 
```

`command` es lo que se ejecuta, `detect_files` decide dónde y `format` define el texto y el color. La orden se ejecuta cada vez que se dibuja el prompt, así que procura que sea rápida y añade solo órdenes en las que confíes.

## Oculta lo que no necesitas

Para apagar un módulo, activa su opción `disabled`:

```sh
starship config package.disabled true
starship explain | grep pkg || echo 'the package module is hidden'
```

```text
the package module is hidden
```

Si el prompt tarda en aparecer, esta orden muestra cuánto necesita cada módulo:

```sh
starship timings
```

Lista los módulos de la carpeta actual con su tiempo en milisegundos, para que sepas cuál conviene apagar.

## Problemas comunes

**El prompt tiene cuadros o caracteres raros.** A la tipografía de la terminal le faltan los iconos. Aplica el preset `plain-text-symbols` como se indica arriba o elige una Nerd Font en tu terminal.

**Nada cambia después de editar `~/.bashrc`.** Ejecuta `source ~/.bashrc` o abre una terminal nueva. Si una línea más abajo define `PROMPT_COMMAND`, la variable con la que Bash actualiza el prompt, sustituye a la de Starship: mueve la de Starship al final del archivo.

**Un aviso dice que una orden agotó el tiempo.** Starship da 500 milisegundos a las órdenes externas. Esto sube el límite a un segundo:

```sh
starship config command_timeout 1000
```

## Para seguir

- [Referencia de configuración](https://starship.rs/config/), con todos los módulos y sus opciones (en inglés).
- [Presets](https://starship.rs/presets/), con una imagen de cada uno.
- [Código fuente y notas de cada versión](https://github.com/starship/starship).
