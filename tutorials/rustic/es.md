---
title: Haz copias de seguridad con rustic y recupéralas
description: Crea copias cifradas y sin duplicados con rustic, compara instantáneas, recupera un archivo perdido y elimina las copias antiguas.
packages: [rustic]
tested: {rustic: 0.12.0}
updated: 2026-12-28
---
rustic guarda copias de tus carpetas en un repositorio, una carpeta con un formato propio. El contenido queda cifrado con tu contraseña. Los datos que no cambiaron se guardan una sola vez, así que una copia nueva ocupa poco. Cada copia se llama instantánea, y puedes volver a cualquiera de ellas.

Esta guía es para quien quiere copias que pueda automatizar, en una laptop o un servidor. Usa un repositorio en una carpeta local, de modo que no necesitas cuenta. El formato del repositorio es el mismo que el de restic.

## Prepara una carpeta de ejemplo y un perfil

Estas órdenes crean unos archivos, una contraseña aleatoria y un perfil. Un perfil es un archivo de configuración pequeño: dice dónde está el repositorio, dónde está la contraseña y qué copiar, para no escribirlo cada vez.

```sh
mkdir -p ~/rustic-demo/docs/notes && cd ~/rustic-demo
echo "first version" > docs/notes/todo.txt
echo "annual report" > docs/report.txt
(umask 077; head -c 24 /dev/urandom | base64 > password.txt)
cat > demo.toml <<EOF
[repository]
repository = "$PWD/repo"
password-file = "$PWD/password.txt"

[[backup.snapshots]]
sources = ["docs"]
EOF
```

`umask 077` hace que solo tú puedas leer el archivo de la contraseña. Si la pierdes, nada puede abrir las copias: guarda la contraseña también en otro lugar. Un repositorio en el mismo disco que los archivos no te protege si el disco falla. En el uso real, ponlo en otro disco o en otro equipo.

## Haz la primera copia

`-P demo` carga `demo.toml` de la carpeta actual. rustic también busca perfiles en `~/.config/rustic/`, que sirve desde cualquier carpeta. `init` crea el repositorio, una sola vez. `backup` guarda los orígenes que indica el perfil.

```sh
rustic -P demo init
rustic -P demo backup
```

```text
…
[INFO] repository 12fab1e1 successfully created.
…
[INFO] Files:       2 new, 0 changed, 0 unchanged
[INFO] Dirs:        3 new, 0 changed, 0 unchanged
…
[INFO] backup of docs done.
```

## Mira qué guarda cada instantánea

Cambia algo, haz otra copia y lista las instantáneas. `--log-level warn` oculta los mensajes de avance.

```sh
echo "second version" > docs/notes/todo.txt
echo "new file" > docs/new.txt
rustic -P demo --log-level warn backup
rustic -P demo --log-level warn snapshots
```

```text
…
| ID       | Time                | Host         | Label | Tags | Paths | Files | Dirs | Size |
|----------|---------------------|--------------|-------|------|-------|-------|------|------|
| a8e7945e | 2026-12-29 05:44:20 | bda1c822f661 |       |      | docs  |     2 |    3 | 28 B |
| b7369187 | 2026-12-29 05:44:21 | bda1c822f661 |       |      | docs  |     3 |    3 | 38 B |
…
```

Tus identificadores, fechas y nombre de equipo serán distintos. `latest` es la instantánea más reciente y `latest~1` la anterior. `diff` compara dos: `+` señala un archivo nuevo y `M` uno modificado.

```sh
rustic -P demo --log-level warn diff latest~1 latest
```

```text
+    "docs/new.txt"
M    "docs/notes/todo.txt"
Files   : 1 =, 1 +, 0 -, 1 M, 0 U
…
```

Para listar los archivos de una instantánea, usa `rustic -P demo ls latest`.

## Recupera un archivo

Borra un archivo como si fuera por accidente. Una restauración sobrescribe los archivos que difieren de la instantánea, así que primero usa `--dry-run`: informa lo que haría y no cambia nada.

```sh
rm docs/report.txt
rustic -P demo --log-level warn restore --dry-run latest:docs docs
```

Lo que va después de los dos puntos es una ruta dentro de la instantánea, y el último argumento es el destino.

```text
…
Files:  1 to restore, 2 unchanged, 0 verified, 0 to modify, 0 additional
Dirs:   0 to restore, 1 to modify, 0 additional
```

Ejecútala sin `--dry-run`:

```sh
rustic -P demo --log-level warn restore latest:docs docs
cat docs/report.txt
```

```text
…
restore done.
annual report
```

Para ver una versión anterior sin escribirla en ningún sitio, `dump` imprime un archivo:

```sh
rustic -P demo --log-level warn dump latest~1:docs/notes/todo.txt
```

```text
first version
```

## Elimina instantáneas antiguas

`forget` quita instantáneas según unas reglas, y `--keep-last 1` conserva solo la más reciente. No se puede deshacer, así que mira antes qué quitaría:

```sh
rustic -P demo --log-level warn forget --keep-last 1 --dry-run
```

```text
…
| ID       | Time                | Host         | Label | Tags | Paths | Action | Reason |
|----------|---------------------|--------------|-------|------|-------|--------|--------|
| b7369187 | 2026-12-29 05:44:21 | bda1c822f661 |       |      | docs  | keep   | last   |
| a8e7945e | 2026-12-29 05:44:20 | bda1c822f661 |       |      | docs  | remove |        |
[INFO] would have removed 1 snapshots.
```

`--prune` descarta además los datos que ya no usa ninguna instantánea. rustic no los borra en el momento: los marca, y una limpieza posterior los elimina pasadas 23 horas.

```sh
rustic -P demo --log-level warn forget --keep-last 1 --prune
rustic -P demo --log-level warn snapshots
```

```text
…
1 snapshot(s)
…
```

En el día a día sirven más reglas como `--keep-daily 7 --keep-weekly 4`, que conservan copias recientes por día y por semana. Puedes escribirlas en el perfil, bajo `[forget]`, como `keep-daily = 7`.

## Comprueba el repositorio

`check` verifica que la estructura del repositorio sea coherente. Ejecútalo cada cierto tiempo, y prueba también a restaurar. Con `--read-data` lee además todos los datos guardados, lo que tarda más.

```sh
rustic -P demo check && echo "check passed"
```

```text
…
check passed
```

## Problemas comunes

**`Node ... not found in tree`.** La ruta que va después de los dos puntos no existe en la instantánea. Se escribe como la muestra `ls`, aquí empezando por `docs`:

```sh
rustic -P demo --log-level warn dump latest:notes/todo.txt
```

```text
error: `rustic_core` experienced an error related to `internal operations`.

Message:
Node `notes` not found in tree.
…
```

**`No repository given`.** rustic no encontró el perfil. Un aviso antes del error enumera los lugares donde buscó. Cambia a la carpeta correcta o mueve el archivo a `~/.config/rustic/`.

**El perfil copia otra carpeta, o nada.** Un origen relativo como `docs` depende de la carpeta desde la que ejecutas rustic. Si no existe ahí, rustic avisa y guarda una instantánea vacía. En tareas programadas, escribe rutas completas.

## Para seguir

- [Documentación de rustic](https://rustic.cli.rs/docs/), con repositorios remotos y copias programadas.
- [Perfiles de ejemplo](https://github.com/rustic-rs/rustic/tree/main/config).
