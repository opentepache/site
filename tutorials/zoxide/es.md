---
title: Salta entre carpetas con zoxide
description: Ve a las carpetas que más usas escribiendo parte de su nombre, elige entre varias coincidencias y decide qué recuerda zoxide.
packages: [zoxide]
tested: {zoxide: 0.11.0}
updated: 2026-12-28
---
Si trabajas en la terminal, seguramente escribes las mismas rutas largas después de `cd` muchas veces al día. zoxide anota qué carpetas visitas y luego te lleva a una de ellas cuando escribes parte de su nombre con la orden `z`.

Guarda esa lista en un archivo de tu equipo y da una puntuación a cada carpeta según cuántas veces y hace cuánto estuviste en ella. Esta guía usa Bash.

## Actívalo

zoxide no hace nada hasta que tu shell lo carga. Agrega esta línea al final de `~/.bashrc` y vuelve a leer el archivo:

```sh
echo 'eval "$(zoxide init bash)"' >> ~/.bashrc
source ~/.bashrc
```

En Zsh la línea es `eval "$(zoxide init zsh)"`, en `~/.zshrc`. En Fish es `zoxide init fish | source`, en `~/.config/fish/config.fish`.

## Enséñale tus carpetas

La lista empieza vacía. Se llena a medida que te mueves con `cd` o con `z`. Crea unas carpetas y visítalas:

```sh
mkdir -p ~/zoxide-demo/work/api/tests ~/zoxide-demo/work/web ~/zoxide-demo/old/api
cd ~/zoxide-demo/old/api
cd ~/zoxide-demo/work/api
cd ~/zoxide-demo/work/web
cd ~/zoxide-demo/work/api
cd
```

## Salta con unas pocas letras

Ahora `z` seguido de una palabra va a la mejor carpeta cuya ruta termine en un nombre que la contenga. Hay dos carpetas llamadas `api`, y gana la que visitaste más. Para llegar a la otra, agrega una palabra de su ruta, en el orden en que aparecen. `z -` vuelve a la carpeta anterior.

```sh
z api
pwd
z web
pwd
z old api
pwd
z -
pwd
cd
```

```text
/home/ana/zoxide-demo/work/api
/home/ana/zoxide-demo/work/web
/home/ana/zoxide-demo/old/api
/home/ana/zoxide-demo/work/web
```

En tus rutas aparece tu nombre de usuario en lugar de `ana`. Da lo mismo escribir en mayúsculas o en minúsculas. `z` también acepta una ruta normal, así que puedes usarlo donde escribirías `cd`.

## Mira lo que recuerda

`zoxide query` muestra la lista sin moverte. `--list` imprime todas las coincidencias y `--score` agrega el número con el que se ordenan:

```sh
zoxide query --list --score
zoxide query --list api
```

```text
  12.0 /home/ana/zoxide-demo/work/api
  12.0 /home/ana/zoxide-demo/work/web
   8.0 /home/ana/zoxide-demo/old/api
/home/ana/zoxide-demo/work/api
/home/ana/zoxide-demo/old/api
```

`zoxide remove` saca una carpeta de la lista. La carpeta en sí no se toca:

```sh
zoxide remove ~/zoxide-demo/old/api
zoxide query --list api
```

```text
/home/ana/zoxide-demo/work/api
```

## Elige entre varias coincidencias

`zi` abre las coincidencias en fzf, un programa que filtra una lista mientras escribes. APT lo instala junto con zoxide, salvo que hayas desactivado los paquetes recomendados.

```sh norun
zi api
```

| Tecla | Qué hace |
| --- | --- |
| Arriba y Abajo | Recorre la lista |
| Enter | Va a la carpeta señalada |
| Esc | Sale sin moverte |

También puedes escribir `z api`, luego un espacio, y pulsar `Tab` para elegir en una lista igual. En Bash hace falta la versión 4.4 o posterior.

## Ajusta lo que se guarda

Hay dos variables útiles. Con `_ZO_ECHO=1`, `z` imprime la carpeta antes de ir. `_ZO_EXCLUDE_DIRS` es una lista de patrones, separados por `:`, de carpetas que no se deben anotar. De forma predeterminada contiene tu carpeta personal, así que déjala en la lista. zoxide lee estos ajustes al cargarse, por eso se vuelve a leer `~/.bashrc` después de definirlos.

```sh
export _ZO_ECHO=1
export _ZO_EXCLUDE_DIRS="$HOME:$HOME/zoxide-demo/private/*"
source ~/.bashrc
mkdir -p ~/zoxide-demo/private/keys
cd ~/zoxide-demo/private/keys
cd
z web
zoxide query --list keys
cd
unset _ZO_ECHO
source ~/.bashrc
```

```text
/home/ana/zoxide-demo/work/web
```

La última búsqueda no imprime nada, porque esa carpeta no se guardó. Las dos últimas líneas vuelven a desactivar la impresión. Para conservar estos ajustes, escribe las dos líneas `export` en `~/.bashrc`, antes de la línea que carga zoxide.

Si prefieres que el propio `cd` funcione así, cambia esa línea por `eval "$(zoxide init bash --cmd cd)"`. Las órdenes pasan a ser `cd` y `cdi`.

## Problemas comunes

**`z` responde que no hay coincidencias.** zoxide solo conoce las carpetas que visitaste desde que lo activaste. Además, la última palabra que escribes tiene que estar en la última parte de la ruta. En el ejemplo, `work` a solas no encuentra nada, mientras que `work /` encuentra una carpeta dentro de `work`:

```sh
z work
z work /
pwd
```

```text
zoxide: no match found
/home/ana/zoxide-demo/work/web
```

**La orden `z` no existe.** Falta la línea `eval`, o no volviste a leer los ajustes. Abre otra terminal o ejecuta `source ~/.bashrc`.

**zoxide muestra un aviso sobre su configuración.** Algo que cambia tu indicador de la shell se carga después. Mueve la línea `eval` al final de `~/.bashrc`.

## Para seguir

- [Documentación de zoxide](https://github.com/ajeetdsouza/zoxide#readme), en inglés, con las opciones de cada shell y cómo importar el historial de herramientas parecidas.
- [Cómo busca y ordena las carpetas](https://github.com/ajeetdsouza/zoxide/wiki/Algorithm), en inglés.
