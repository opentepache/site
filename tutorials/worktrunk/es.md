---
title: Trabaja en varias ramas de Git a la vez con Worktrunk
description: Da a cada rama su propia carpeta, cambia entre ellas por nombre, revisa su estado e intégralas con unas pocas órdenes de git-wt.
packages: [worktrunk]
tested: {worktrunk: 0.85.1}
updated: 2026-12-30
---
Cambiar de rama en una sola carpeta te obliga a apartar el trabajo a medias o a hacer un commit con él. Para eso Git tiene los árboles de trabajo (worktrees): carpetas adicionales del mismo repositorio, cada una con su rama. Worktrunk las maneja por el nombre de la rama, así que no escribes sus rutas.

Esta guía es para ti si llevas más de una tarea abierta en un repositorio o si tienes varios agentes de código trabajando en él. Necesitas Git y saber qué son una rama y un commit. El proyecto llama `wt` al programa; este paquete lo instala como `git-wt`, porque otro paquete de Debian ya usa `wt`. Verás `wt` en su ayuda y en sus mensajes: léelo como `git-wt`.

## Prepara un repositorio de prueba

Crea un repositorio pequeño para practicar. El nombre y el correo solo hacen falta si Git todavía no los tiene; aquí valen únicamente para este repositorio.

```sh
mkdir -p ~/wt-demo/shop && cd ~/wt-demo/shop
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
echo "apple" > items.txt
git add items.txt && git commit -qm "Add item list"
```

Un programa no puede cambiar la carpeta de la terminal que lo ejecutó. Para que Worktrunk te lleve a un árbol de trabajo, instala una vez su función de shell. Esto añade una línea a `~/.bashrc`; `source` la carga en la sesión actual.

```sh
git-wt config shell install bash --yes
source ~/.bashrc
```

En Zsh o Fish, escribe `zsh` o `fish` en lugar de `bash` y abre una terminal nueva. Usa `git-wt` con guion: `git wt` también lo ejecuta, pero así no puede moverte de carpeta.

## Empieza una tarea en su propia carpeta

`switch --create` crea una rama a partir de `main`, le prepara una carpeta junto al repositorio y te lleva a ella.

```sh
git-wt switch --create pears
pwd
echo "pear" >> items.txt
```

```text
✓ Created branch pears from main and worktree @ ~/wt-demo/shop.pears
/home/ana/wt-demo/shop.pears
```

Tu carpeta personal tendrá otro nombre. Para moverte, usa `switch` con el nombre de una rama. `^` es la rama principal y `-`, el árbol de trabajo anterior.

```sh
git-wt switch ^
git-wt switch -
```

```text
○ Switched to worktree for main @ ~/wt-demo/shop
○ Switched to worktree for pears @ ~/wt-demo/shop.pears
```

Si ejecutas `git-wt switch` sin nombre, eliges en una lista interactiva. Las flechas mueven, al escribir filtras, Enter cambia y Esc cancela.

## Revisa el estado de todos

```sh
git-wt list
```

```text
  Branch  Status       @±        ^↕        ^…±     Remote⇅  Path           Commit    Age  Message
@ pears    !  –       +1                                    ../shop.pears  5511381   now  Add item list
^ main        ^                                             .              5511381   now  Add item list
…
```

Los identificadores de commit serán distintos en tu equipo. `@` marca dónde estás. En `Status`, `!` indica archivos modificados sin preparar y `?` indicaría archivos nuevos sin seguimiento. `@±` cuenta las líneas cambiadas que aún no has confirmado, y `^↕` muestra cuántos commits lleva una rama por delante o por detrás de `main`.

## Integra la tarea terminada

`merge` lleva la rama a `main`. Cambia el historial y borra cosas, así que conviene saber qué hace: prepara todos los archivos, incluidos los que Git no sigue, junta los commits de la rama en uno, la reorganiza sobre `main`, avanza `main` y elimina la carpeta y la rama. Mira `git status` antes. Si la rama tiene un solo commit y nada pendiente, conserva tu mensaje; si no, Worktrunk escribe uno genérico, como `Squash commits from pears`.

```sh
git status --short
git add items.txt && git commit -qm "Add pears"
git-wt merge
git log --oneline
```

```text
 M items.txt
…
✓ Merged to main (1 commit, 1 file, +1)
◎ Removing pears worktree & branch in background (same commit as main, _)
○ Switched to worktree for main @ ~/wt-demo/shop
…
```

La última orden muestra `Add pears` encima de `Add item list`. Con `--no-remove` conservas la carpeta, y con `--no-squash` mantienes tus commits separados.

## Deja listo cada árbol nuevo

Un árbol de trabajo nuevo solo tiene lo que Git sigue: faltan dependencias y ajustes locales. Puedes anotar en `.config/wt.toml`, dentro del repositorio, las órdenes que se deben ejecutar. Las de `pre-start` corren al crear un árbol; las de `pre-merge`, antes de integrar, y si fallan detienen la integración. Aquí la primera escribe un archivo de ajustes locales; anotarlo en `.gitignore` evita que `merge` lo confirme.

```sh
mkdir -p .config
echo "local.env" > .gitignore
cat > .config/wt.toml <<'EOT'
[pre-start]
settings = "echo 'PORT=8080' > local.env"

[pre-merge]
check = "grep -q apple items.txt"
EOT
git add .config .gitignore && git commit -qm "Add worktree hooks"
git-wt config approvals add --yes
git-wt switch --create plums
cat local.env
```

```text
…
✓ Created branch plums from main and worktree @ ~/wt-demo/shop.plums
PORT=8080
```

Estas órdenes pueden hacer todo lo que puede tu usuario. Por eso Worktrunk pide que las apruebes antes de la primera ejecución. Aquí `--yes` vale porque acabas de escribir el archivo. En un repositorio ajeno, ejecuta `git-wt config approvals add` sin `--yes` y lee cada orden antes de aceptar.

## Problemas comunes

**La carpeta no cambia.** El mensaje dice `Cannot change directory — shell integration not installed`. Haz el paso de instalación de la función y abre una terminal nueva. Si dice `ran git wt`, escribe la orden con guion.

**La rama no existe.** `switch` solo va a ramas que ya existen.

```sh
git-wt switch cherries
```

```text
✗ No branch named cherries
↳ To create a new branch, run wt switch --create cherries; to list branches, run wt list --branches --remotes
```

**No deja borrar un árbol.** `remove` se niega a eliminar trabajo sin confirmar.

```sh
echo "plum" >> items.txt
git-wt switch ^
git-wt remove plums
```

```text
…
✗ Cannot remove worktree: plums has uncommitted changes
…
```

Confirma los cambios o descártalos con `--force`. La orden siguiente los descarta.

```sh
git-wt remove --force plums
```

```text
…
▲ Discarding uncommitted changes (--force):
   M items.txt
↳ Backup created @ refs/wt-backup/plums (…)
…
```

El mismo mensaje indica la orden para recuperar esa copia.

## Para seguir

- [Documentación de Worktrunk](https://worktrunk.dev), con los hooks, los ajustes y los mensajes de commit escritos por un modelo de lenguaje.
- [El manual de Git sobre worktrees](https://git-scm.com/docs/git-worktree), para entender lo que ocurre por debajo.
