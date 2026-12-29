---
title: Revisa el estilo de tus textos con Vale
description: Detecta palabras repetidas, rodeos y nombres mal escritos en tu documentación, con reglas que tu equipo escribe y guarda en el proyecto.
packages: [vale]
tested: {vale: 3.33.2}
updated: 2026-12-28
---
Un equipo que escribe documentación acaba repitiendo los mismos comentarios al revisar: esa frase da un rodeo, el nombre del producto lleva mayúscula, hay una palabra dos veces. Vale aplica esas reglas por ti. Lee tus archivos, se salta el código y enumera lo que no cumple el estilo que elegiste.

Esta guía es para quien escribe documentación en Markdown o formatos parecidos. Vale revisa el texto en tu equipo. Una sección descarga una guía de estilo pública y necesita conexión a la red. El corrector ortográfico y las guías publicadas que se usan aquí son para inglés, por eso el documento de ejemplo está en ese idioma; las reglas propias sirven en cualquier lengua, y al final se explica cómo revisar texto en español.

## Prepara un documento de ejemplo

Vale necesita dos cosas: un archivo de configuración, `.vale.ini`, y una carpeta para los estilos, que son conjuntos de reglas. El documento de ejemplo tiene errores a propósito:

```sh
mkdir -p ~/vale-demo/styles && cd ~/vale-demo
cat > guide.md <<'EOF'
# Install guide

In order to start, simply run the setup script.
Then utilize the the `utilize` command.

    utilize --help

The server was restarted by the admin.
Zumbra reads the file. Restart zumbra after each change.
EOF
cat > .vale.ini <<'EOF'
StylesPath = styles
MinAlertLevel = suggestion

[*.md]
BasedOnStyles = Vale
EOF
```

En la configuración, `StylesPath` es la carpeta de estilos y `MinAlertLevel` es el tipo de aviso menos grave que se muestra. En `[*.md]`, `BasedOnStyles` enumera los estilos que se aplican a los archivos Markdown. `Vale` es el que viene incluido.

## Revisa un documento

```sh
vale guide.md
```

```text
 guide.md
 4:14  error  'the' is repeated!             Vale.Repetition 
 9:1   error  Did you really mean 'Zumbra'?  Vale.Spelling   
 9:32  error  Did you really mean 'zumbra'?  Vale.Spelling   

✖ 3 errors, 0 warnings and 0 suggestions in 1 file.
```

Cada línea trae la línea y la columna, la gravedad, el mensaje y la regla que lo produjo. El `utilize` entre comillas invertidas y el del bloque sangrado no se revisan, porque Vale sabe que son código.

## Escribe tus propias reglas

Una regla es un archivo YAML pequeño dentro de la carpeta de un estilo. Una regla `existence` señala cualquiera de las palabras de `tokens`. Una regla `substitution` propone un reemplazo para cada entrada de `swap`. En las dos, `%s` en el mensaje se rellena con las palabras del caso.

```sh
mkdir -p styles/Team
cat > styles/Team/Filler.yml <<'EOF'
extends: existence
message: "Remove '%s'."
level: warning
ignorecase: true
tokens:
  - simply
  - obviously
  - very
EOF
cat > styles/Team/Words.yml <<'EOF'
extends: substitution
message: "Use '%s' instead of '%s'."
level: error
ignorecase: true
swap:
  utilize: use
  in order to: to
EOF
sed -i 's/^BasedOnStyles = .*/BasedOnStyles = Vale, Team/' .vale.ini
vale guide.md
```

```text
 guide.md
 3:1   error    Use 'to' instead of 'In order to'.  Team.Words      
 3:20  warning  Remove 'simply'.                    Team.Filler     
 4:6   error    Use 'use' instead of 'utilize'.     Team.Words      
 4:14  error    'the' is repeated!                  Vale.Repetition 
 9:1   error    Did you really mean 'Zumbra'?       Vale.Spelling   
 9:32  error    Did you really mean 'zumbra'?       Vale.Spelling   

✖ 5 errors, 1 warning and 0 suggestions in 1 file.
```

Hay tres niveles: `suggestion` (sugerencia), `warning` (advertencia) y `error`. Deja `error` para lo que se tiene que corregir antes de publicar.

## Acepta los nombres de tu proyecto

El corrector incluido no conoce los nombres de tus productos. Agrégalos a un vocabulario, una lista de palabras aceptadas con una entrada por línea:

```sh
mkdir -p styles/config/vocabularies/Docs
echo 'Zumbra' > styles/config/vocabularies/Docs/accept.txt
sed -i 's/^MinAlertLevel = .*/&\nVocab = Docs/' .vale.ini
vale guide.md
```

```text
 guide.md
…
 4:14  error    'the' is repeated!                  Vale.Repetition 
 9:32  error    Use 'Zumbra' instead of 'zumbra'.   Vale.Terms      

✖ 4 errors, 1 warning and 0 suggestions in 1 file.
```

El nombre ya no aparece como error. Ahora Vale además comprueba que lo escribas como en la lista, así que el `zumbra` en minúscula recibe otro mensaje.

## Usa una guía de estilo publicada

En vez de escribir cada regla, puedes partir de un paquete compartido. `Packages` lo nombra y `vale sync` lo descarga en la carpeta de estilos. Aquí es el estilo basado en la guía que Google publica para documentación técnica:

```sh
sed -i 's/^Vocab = .*/&\nPackages = Google/' .vale.ini
sed -i 's/^BasedOnStyles = .*/&, Google/' .vale.ini
vale sync
vale guide.md
```

```text
…
 SUCCESS  Synced 1 package(s) to '/home/ana/vale-demo/styles'.

 guide.md
…
 8:12  suggestion  In general, use active voice instead of passive voice ('was restarted').  Google.Passive      
 8:33  warning     Use 'administrator' instead of 'admin'.                                   Google.WordListCase 
…
✖ 4 errors, 3 warnings and 1 suggestion in 1 file.
```

Las líneas nuevas vienen de las reglas `Google`. El paquete se actualiza con el tiempo, así que tus resultados pueden variar. Para desactivar una regla con la que no estás de acuerdo, agrega una línea como `Google.Passive = NO` en `[*.md]`.

## Úsalo en un script o en CI

`--output=line` muestra un aviso por línea, que otros programas pueden leer. `--minAlertLevel=error` oculta las advertencias y las sugerencias:

```sh
vale --output=line --minAlertLevel=error guide.md
echo "status: $?"
```

```text
guide.md:3:1:Team.Words:Use 'to' instead of 'In order to'.
guide.md:4:6:Team.Words:Use 'use' instead of 'utilize'.
guide.md:4:14:Vale.Repetition:'the' is repeated!
guide.md:9:32:Vale.Terms:Use 'Zumbra' instead of 'zumbra'.
status: 1
```

El estado es 1 cuando hay al menos un error y 0 cuando solo hay advertencias o sugerencias. El estado 2 indica que Vale no pudo ejecutarse, por ejemplo porque la configuración está mal. Guarda `.vale.ini` y tus estilos en el repositorio para que todos revisen con las mismas reglas.

## Problemas comunes

**Vale no encuentra su configuración.** Busca `.vale.ini` en la carpeta actual y en las que la contienen. Ejecútalo dentro de tu proyecto o pasa `--config`. La opción `--no-global` que se usa aquí ignora una configuración personal, para que veas lo mismo que vería alguien que no la tiene:

```sh
cd /tmp
vale --no-global ~/vale-demo/guide.md
cd ~/vale-demo
```

```text
E200 [.vale.ini not found] Configuration error

no .vale.ini here or in a directory above; add one, or name one with --config
…
```

**Responde `0 files`.** Ninguna sección de `.vale.ini` cubre ese tipo de archivo, así que no revisó nada:

```sh
echo 'We utilize it.' > notes.txt
vale notes.txt
```

```text
✔ 0 errors, 0 warnings and 0 suggestions in 0 files.
```

Agrega una sección para ese tipo:

```sh
printf '\n[*.txt]\nBasedOnStyles = Team\n' >> .vale.ini
vale notes.txt
```

```text
 notes.txt
 1:4  error  Use 'use' instead of 'utilize'.  Team.Words 

✖ 1 error, 0 warnings and 0 suggestions in 1 file.
```

**Palabras correctas aparecen como mal escritas.** El diccionario incluido es de inglés. Un texto en español recibe avisos como estos:

```sh
echo 'El archivo no existe.' > aviso.md
vale aviso.md
```

```text
 aviso.md
 1:4   error  Did you really mean 'archivo'?  Vale.Spelling 
 1:15  error  Did you really mean 'existe'?   Vale.Spelling 

✖ 2 errors, 0 warnings and 0 suggestions in 1 file.
```

Desactiva la regla de ortografía para esos archivos. Tus reglas siguen funcionando en el idioma para el que las escribas:

```sh
printf '\n[aviso.md]\nVale.Spelling = NO\n' >> .vale.ini
vale aviso.md
```

```text
✔ 0 errors, 0 warnings and 0 suggestions in 1 file.
```

## Para seguir

- [Documentación de Vale](https://docs.vale.sh/), en inglés, con todos los tipos de reglas.
- [Código fuente y notas de cada versión](https://github.com/vale-cli/vale).
