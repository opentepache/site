---
title: Encuentra contraseñas y llaves en tu código con gitleaks
description: Busca secretos en carpetas y en el historial de git con gitleaks, frénalos antes del commit, descarta falsos positivos y agrega reglas.
packages: [gitleaks]
tested: {gitleaks: 8.30.1}
updated: 2026-12-28
---
Una contraseña o una llave de API escrita en un archivo se sube por descuido con facilidad, y sigue en el historial aunque borres la línea. gitleaks revisa archivos y commits en busca de texto que parezca un secreto. Trabaja en tu equipo: necesitas git y ninguna cuenta.

Esta guía es para quien guarda código en git. Vas a revisar una carpeta y su historial, frenar un commit que lleva un secreto e indicar a gitleaks qué debe pasar por alto.

## Prepara un repositorio de práctica

Estas órdenes crean un repositorio pequeño con una llave inventada. La llave es aleatoria y se genera en el momento, así que no abre nada. Sigue toda la guía en la misma terminal, porque más adelante se usa de nuevo la variable `TOKEN`.

```sh
mkdir -p ~/gitleaks-demo && cd ~/gitleaks-demo
git init -q -b main
git config user.name "Demo"
git config user.email demo@example.com
TOKEN=$(head -c 24 /dev/urandom | base64 | tr -d '+/=')
printf 'host = "db.example.com"\napi_key = "%s"\n' "$TOKEN" > settings.py
git add settings.py
git commit -qm "Add settings"
```

## Revisa una carpeta

`gitleaks dir` lee los archivos tal como están ahora. `--verbose` muestra cada hallazgo y `--redact` tapa el secreto para que no quede en la pantalla ni en los registros. `--no-banner` y `--no-color` dejan la salida limpia.

```sh
gitleaks dir --no-banner --no-color --redact --verbose .
```

```text
Finding:     api_key = "REDACTED"
Secret:      REDACTED
RuleID:      generic-api-key
Entropy:     4.481728
File:        settings.py
Line:        2
Fingerprint: settings.py:generic-api-key:2

…
```

`RuleID` es el patrón que coincidió, en este caso el genérico para llaves. `Entropy` mide qué tan aleatorio es el texto. `Fingerprint` identifica el hallazgo y sirve más adelante. Cuando hay hallazgos, gitleaks termina con estado 1, de modo que un script o una tarea de CI se detiene.

Corrige el archivo, como harías en un proyecto real, y revisa otra vez:

```sh
sed -i 's/^api_key.*/api_key = os.environ["API_KEY"]/' settings.py
git commit -qam "Read the key from the environment"
gitleaks dir --no-banner --no-color .
```

```text
…
5:33AM INF no leaks found
```

## Busca en el historial

La carpeta está limpia, pero el primer commit conserva la llave. `gitleaks git` lee los cambios de todos los commits, en todas las ramas:

```sh
gitleaks git --no-banner --no-color --redact --verbose .
```

```text
Finding:     api_key = "REDACTED"
…
File:        settings.py
Line:        2
Commit:      5189f932cb785a43dcd70d3492d0aa18ee7c82dc
Author:      Demo
…
5:33AM WRN leaks found: 1
```

Tus hashes y fechas serán distintos. Si el secreto es real, lo primero es anularlo y crear otro: reescribir el historial no alcanza las copias que otras personas ya tienen.

Para obtener un archivo que lea otro programa, usa `--report-path`. El formato es JSON si no eliges otro con `--report-format`, como `csv` o `sarif`. Mantén `--redact`, o el informe guardará los secretos en claro.

```sh
gitleaks git --no-banner --no-color --redact --report-path report.json .
grep -E '"(RuleID|File|Commit)"' report.json
```

```text
…
  "RuleID": "generic-api-key",
  "File": "settings.py",
  "Commit": "5189f932cb785a43dcd70d3492d0aa18ee7c82dc",
```

Para revisar solo los commits de una rama, pasa un rango de git, por ejemplo `--log-opts="main..HEAD"`.

## Frena un secreto antes del commit

Un hook de git es un script que git ejecuta en un momento determinado. El de `pre-commit` corre gitleaks sobre lo que preparaste con `git add`. Si encuentra algo, git no crea el commit. La orden sobrescribe el hook `pre-commit` que ya exista, así que míralo antes en un proyecto tuyo.

```sh
cat > .git/hooks/pre-commit <<'EOF'
#!/bin/sh
exec gitleaks git --pre-commit --staged --no-banner --no-color --redact --verbose
EOF
chmod +x .git/hooks/pre-commit
echo "api_key = \"$TOKEN\"" > test_settings.py
git add test_settings.py
git commit -m "Add test settings"
git log --oneline
```

```text
…
File:        test_settings.py
Line:        1
…
d60d817 Read the key from the environment
5189f93 Add settings
```

El historial sigue con dos commits: el tercero fue rechazado. El hook vive solo en tu copia del repositorio, así que cada persona tiene que agregarlo.

## Indica qué pasar por alto

Algunos hallazgos no hacen daño, como una llave que solo existe para las pruebas. Con un comentario `gitleaks:allow` en la misma línea, gitleaks la omite:

```sh
sed -i 's/$/  # gitleaks:allow/' test_settings.py
git add test_settings.py
git commit -qm "Add test settings"
git log --oneline -1
```

```text
…
12c992e Add test settings
```

A la llave que ya está en el historial no puedes agregarle un comentario. Anota su huella en un archivo `.gitleaksignore` en la raíz del proyecto. Lee cada línea antes de agregarla; aquí el único hallazgo es el que ya conocemos.

```sh
gitleaks git --no-banner --no-color --redact --verbose . | grep Fingerprint
gitleaks git --no-banner --no-color --redact --verbose . | grep Fingerprint | awk '{print $2}' >> .gitleaksignore
gitleaks git --no-banner --no-color .
```

```text
…
Fingerprint: 5189f932cb785a43dcd70d3492d0aa18ee7c82dc:settings.py:generic-api-key:2
…
5:33AM INF no leaks found
```

## Agrega tu propia regla

Tu empresa puede usar un formato de token que gitleaks no conoce. Un archivo `.gitleaks.toml` suma reglas; `useDefault` conserva las que trae el programa. `regex` es el patrón del token y `keywords` enumera un texto que el archivo debe contener para que el patrón se pruebe.

```sh
echo "acme_$(head -c 8 /dev/urandom | od -An -tx1 | tr -d ' \n')" > deploy.txt
cat > .gitleaks.toml <<'EOF'
[extend]
useDefault = true

[[rules]]
id = "acme-token"
description = "Acme internal token"
regex = '''acme_[0-9a-f]{16}'''
keywords = ["acme_"]
EOF
gitleaks dir --no-banner --no-color --redact --verbose .
```

```text
Finding:     REDACTED
Secret:      REDACTED
RuleID:      acme-token
…
File:        deploy.txt
…
```

## Problemas comunes

**Dice `no leaks found` pero no revisó nada.** `gitleaks git` necesita un repositorio. Fuera de uno muestra un error y aun así termina con estado 0, así que en un script comprueba dónde lo ejecutas:

```sh
mkdir -p ~/no-repo && cd ~/no-repo
gitleaks git --no-banner --no-color .
cd ~/gitleaks-demo
```

```text
5:33AM ERR [git] fatal: not a git repository (or any of the parent directories): .git
…
5:33AM INF no leaks found
```

**Un secreto sin commit no aparece al revisar el historial.** `gitleaks git` lee commits. Usa `gitleaks dir` para los archivos en disco, o agrega `--pre-commit` para revisar los cambios que aún no preparas con `git add`; si sumas `--staged`, revisa los ya preparados.

**Un hallazgo ignorado vuelve a salir con `gitleaks dir`.** La huella de un hallazgo del historial empieza con el hash del commit, y la de una carpeta no. Una línea sin el hash sirve para las dos revisiones, pero también calla ese hallazgo en todos los commits.

## Para seguir

- [Documentación de gitleaks](https://github.com/gitleaks/gitleaks#readme), con el formato de configuración y las listas de excepciones.
- [Reglas incluidas](https://github.com/gitleaks/gitleaks/blob/master/config/gitleaks.toml), para ver qué busca.
