---
title: Valida y genera configuración con CUE
description: Comprueba archivos YAML y JSON contra reglas, completa valores por omisión y genera configuración desde una sola fuente.
packages: [cue]
tested: {cue: 0.18.1}
updated: 2026-12-30
---
Un archivo de configuración puede ser YAML válido y aun así estar mal: un puerto fuera de rango, un número escrito como texto, un ajuste que nadie lee. CUE es un lenguaje en el que escribes las reglas que deben cumplir los datos. Su orden `cue` comprueba tus archivos contra ellas y también produce JSON, YAML o TOML.

Esta guía es para ti si mantienes archivos de configuración y quieres que los errores aparezcan antes de llegar al programa que los lee.

## Crea los datos y las reglas

Los datos están en un archivo YAML. Las reglas, lo que se llama un esquema, van en un archivo `.cue`. Un nombre que empieza con `#` es una definición: la forma que deben tener los datos. `string` e `int` son tipos (texto y número entero) y `>1024` es un límite. `&` une condiciones que se cumplen a la vez y `|` separa las opciones permitidas.

```sh
mkdir -p ~/cue-demo && cd ~/cue-demo
cat > service.yaml <<'EOF'
name: web
port: 8080
replicas: 2
env: production
EOF
cat > schema.cue <<'EOF'
#Service: {
    name:     string
    port:     int & >1024 & <65536
    replicas: int & >=1 & <=10
    env:      "staging" | "production"
}
EOF
```

## Valida un archivo YAML

`cue vet` revisa los datos, y `-d` elige la definición con la que se comparan. No imprime nada cuando todo está bien, así que el ejemplo agrega un mensaje:

```sh
cue vet -d '#Service' schema.cue service.yaml && echo "valid"
```

```text
valid
```

Funciona igual con archivos JSON y TOML, y puedes indicar varios archivos de datos en una sola orden.

## Lee los errores

Este archivo tiene tres fallos:

```sh
cat > broken.yaml <<'EOF'
name: web
port: 80
replicas: "2"
env: production
timeout: 30
EOF
cue vet -d '#Service' schema.cue broken.yaml
```

```text
replicas: conflicting values "2" and int (mismatched types string and int):
    ./broken.yaml:3:11
    ./schema.cue:4:15
timeout: field not allowed:
    ./broken.yaml:5:1
port: invalid value 80 (out of bound >1024):
    ./schema.cue:3:21
    ./broken.yaml:2:7
```

Cada error nombra el campo y los lugares que intervienen, como archivo, línea y columna. El campo `timeout` se rechaza porque una definición es cerrada: solo admite los campos que declara, y así se detectan los nombres mal escritos. Si esperas campos adicionales, agrega `...` en una línea propia dentro de la definición.

## Genera configuración con valores por omisión

Un valor marcado con `*` es el que se usa por omisión. El texto entre `\(` y `)` inserta otro campo. La línea con `[string]~(key,_)` aplica `#Service` a cada entrada de `services`. `key` contiene el nombre de la entrada, que pasa al campo `name`.

```sh
cat > services.cue <<'EOF'
#Service: {
    name:     string
    port:     *8080 | int & >1024 & <65536
    replicas: *1 | int & >=1 & <=10
    env:      *"staging" | "production"
    url:      "http://\(name).example.com:\(port)"
}

services: [string]~(key,_): #Service & {name: key}

services: web: {env: "production", replicas: 3}
services: api: port: 9000
EOF
cue export services.cue --out yaml
```

```text
services:
  web:
    name: web
    port: 8080
    replicas: 3
    env: production
    url: http://web.example.com:8080
  api:
    name: api
    port: 9000
    replicas: 1
    env: staging
    url: http://api.example.com:9000
```

Solo escribiste lo que cambia respecto de los valores habituales. `cue export` falla si algún campo del resultado queda sin un valor concreto, así que no genera archivos a medias.

## Exporta una parte a un archivo

`-e` selecciona una expresión, `--out` elige el formato y `-o` escribe en un archivo, con el formato que indica su extensión:

```sh
cue export services.cue -e services.api --out toml
cue export services.cue -o services.json
head -n 5 services.json
```

```text
env = 'staging'
name = 'api'
port = 9000
replicas = 1
url = 'http://api.example.com:9000'
{
    "services": {
        "web": {
            "name": "web",
            "port": 8080,
```

## Parte de un archivo que ya tienes

`cue import` convierte JSON o YAML a CUE, y después puedes editarlo para cambiar valores fijos por reglas:

```sh
cat > worker.json <<'EOF'
{"name": "worker", "port": 7000, "tags": ["batch", "nightly"]}
EOF
cue import worker.json
cat worker.cue
```

```text
name: "worker"
port: 7000
tags: ["batch", "nightly"]
```

Crea un archivo nuevo junto al original y deja el original como está. Si el archivo `.cue` ya existe, `cue import` lo omite, salvo que agregues `-f` para sobrescribirlo.

## Mantén ordenados tus archivos CUE

`cue fmt` reescribe los archivos con el formato estándar. Con `--check --diff` solo muestra los cambios y termina con un estado de error, algo útil en los trabajos automáticos:

```sh
printf 'limits:   {cpu:2}\n' > limits.cue
cue fmt --check --diff limits.cue
cue fmt limits.cue
cat limits.cue
```

```text
diff limits.cue.orig limits.cue
--- limits.cue.orig
+++ limits.cue
@@ -1,1 +1,1 @@
-limits:   {cpu:2}
+limits: {cpu: 2}

limits: {cpu: 2}
```

## Problemas comunes

**El mensaje dice `incomplete value`.** Falta en los datos un campo obligatorio, así que el resultado no tiene un valor concreto:

```sh
printf 'name: web\nport: 8080\n' > partial.yaml
cue vet -d '#Service' schema.cue partial.yaml
```

```text
env: incomplete value "staging" | "production":
    ./schema.cue:5:15
replicas: incomplete value >=1 & <=10 & int:
    ./schema.cue:4:15
```

Agrega los campos al archivo o dales un valor por omisión en el esquema.

**La exportación no sobrescribe un archivo.** `cue export -o` protege los archivos que ya existen:

```sh
cue export services.cue -o services.json
```

```text
error writing "services.json": file already exists
```

Agrega `-f` para sustituirlo, después de comprobar que ya no necesitas su contenido.

**Un ejemplo antiguo falla con `old-style alias syntax (=) is not allowed`.** La versión 0.18 cambió la forma de obtener el nombre de un campo en un patrón. Donde el ejemplo diga `[Name=string]`, escribe `[string]~(Name,_)`. La forma antigua sigue funcionando dentro de un módulo de CUE cuyo `cue.mod/module.cue` declara una versión anterior del lenguaje.

## Para seguir

- [Documentación de CUE](https://cuelang.org/docs/)
- [Recorrido guiado por el lenguaje](https://cuelang.org/docs/tour/)
