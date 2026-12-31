---
title: Escribe y prueba políticas con OPA
description: Define reglas en Rego, evalúalas contra un JSON, pruébalas y consúltalas por HTTP, con ejemplos que puedes copiar.
packages: [opa]
tested: {opa: 1.23.3}
updated: 2026-12-30
---
Open Policy Agent (OPA) responde preguntas del tipo «¿se permite esto?». Tú escribes las reglas en un lenguaje llamado Rego, le pasas los datos en JSON y OPA devuelve la decisión. Las reglas viven en archivos aparte, así que las cambias sin tocar el programa que pregunta.

Esta guía es para quien quiere revisar configuraciones o peticiones con reglas propias. No necesitas cuentas ni otros servicios. Ten presente un detalle: `opa run` consulta en internet cuál es la última versión al arrancar, y la opción `--skip-version-check` lo evita.

## Prepara una política y un archivo que revisar

La política rechaza un servicio si tiene menos réplicas de las pedidas o si su imagen usa la etiqueta `latest`, que no dice qué versión se despliega. El número mínimo está en `data.json`, separado de las reglas.

```sh
mkdir -p ~/opa-demo/policy && cd ~/opa-demo
cat > policy/deploy.rego <<'EOF'
package deploy

deny contains msg if {
    input.replicas < data.settings.min_replicas
    msg := sprintf("usa al menos %d réplicas", [data.settings.min_replicas])
}

deny contains msg if {
    endswith(input.image, ":latest")
    msg := sprintf("la imagen %s usa la etiqueta latest", [input.image])
}

default allow := false

allow if count(deny) == 0
EOF
cat > policy/data.json <<'EOF'
{"settings": {"min_replicas": 2}}
EOF
cat > service.json <<'EOF'
{"name": "shop", "image": "registry.example.com/shop:latest", "replicas": 1}
EOF
```

Cada bloque `deny contains msg if` añade un mensaje al conjunto `deny` cuando se cumplen todas sus condiciones. `input` es el JSON que revisas y `data` son los datos cargados junto a las reglas. `allow` vale `true` solo si no hay ningún mensaje.

## Pregunta por qué se rechaza

`opa eval` evalúa una consulta. `--data` carga la carpeta de la política, `--input` indica el JSON a revisar y `--format pretty` muestra solo el resultado.

```sh
opa eval --format pretty --data policy --input service.json 'data.deploy.deny'
opa eval --format pretty --data policy --input service.json 'data.deploy.allow'
```

```text
[
  "la imagen registry.example.com/shop:latest usa la etiqueta latest",
  "usa al menos 2 réplicas"
]
false
```

Corrige las dos cosas en una copia y vuelve a preguntar. Con `--format raw`, la salida es el valor sin adornos.

```sh
cat > fixed.json <<'EOF'
{"name": "shop", "image": "registry.example.com/shop:1.4.0", "replicas": 3}
EOF
opa eval --format raw --data policy --input fixed.json 'data.deploy.allow'
```

```text
true
```

## Úsalo como filtro en un script

Para detener un script o una integración continua necesitas un código de salida. `--fail-defined` hace que `opa eval` termine con error cuando la consulta encuentra algo. Aquí, `deny[msg]` encuentra algo si hay al menos un mensaje.

```sh
for file in service.json fixed.json; do
  if opa eval --format raw --data policy --input "$file" \
      --fail-defined 'data.deploy.deny[msg]'; then
    echo "$file: pasa"
  else
    echo "$file: rechazado"
  fi
done
```

```text
la imagen registry.example.com/shop:latest usa la etiqueta latest
usa al menos 2 réplicas
service.json: rechazado
fixed.json: pasa
```

Los mensajes salen antes del veredicto del archivo rechazado. Comprueba la ruta de la consulta: si está mal escrita, no encuentra nada y todo pasa.

## Escribe pruebas para las reglas

Una prueba es una regla cuyo nombre empieza por `test_`. `with input as` sustituye la entrada solo para esa línea, y `object.union` copia un objeto cambiando algunos campos.

```sh
cat > policy/deploy_test.rego <<'EOF'
package deploy_test

import data.deploy

good := {"image": "registry.example.com/shop:1.4.0", "replicas": 3}

test_good_service_is_allowed if {
    deploy.allow with input as good
}

test_one_replica_is_denied if {
    not deploy.allow with input as object.union(good, {"replicas": 1})
}

test_latest_tag_is_denied if {
    not deploy.allow with input as object.union(good, {"image": "shop:latest"})
}
EOF
opa test policy
```

```text
PASS: 3/3
```

Para saber cuánto de la política ejecutan las pruebas, añade `--coverage`. Esta orden muestra el porcentaje total, que aparece al final del informe.

```sh
opa test policy --coverage --format json | grep '"coverage"' | tail -n 1
```

Con `opa test -v policy` verás el nombre de cada prueba y cuánto tarda.

## Revisa y ordena el código

`opa check --strict` busca errores sin evaluar nada, como variables que no se usan, y no escribe nada si todo está bien. `opa fmt` da un formato único al código: `--list` nombra los archivos que cambiarían y `--diff` muestra los cambios sin guardarlos. Rego se indenta con tabuladores, por eso los archivos de arriba aparecen en la lista.

```sh
opa check --strict policy
opa fmt --list policy
opa fmt --diff policy
```

Cuando estés conforme, `--write` sobrescribe los archivos con el formato nuevo.

```sh
opa fmt --write policy
opa fmt --list policy
```

## Consulta la política por HTTP

Con `--server`, OPA queda a la espera de peticiones. `--addr localhost:8181` limita las conexiones a tu equipo; es el valor por omisión, pero conviene verlo escrito. El servidor no pide autenticación salvo que la configures, así que no lo expongas en una red.

La ruta `/v1/data/deploy/allow` corresponde al paquete `deploy` y a la regla `allow`. La petición envía el JSON dentro del campo `input`. El registro del servidor va a `opa.log`.

```sh
opa run --server --skip-version-check --addr localhost:8181 policy 2> opa.log &
server=$!
sleep 2
printf '{"input": %s}' "$(cat service.json)" |
  curl -s -H 'Content-Type: application/json' --data-binary @- \
  http://localhost:8181/v1/data/deploy/allow
echo
kill "$server"
```

```text
{"result":false}
```

## Problemas comunes

**La respuesta es `undefined`.** La consulta apunta a una regla que no existe o que no tiene valor. Revisa el nombre del paquete y de la regla, y que `--data` señale la carpeta correcta.

```sh
opa eval --format pretty --data policy 'data.deploy.alow'
```

```text
undefined
```

**El error dice «`if` keyword is required before rule body».** La regla usa la sintaxis anterior a OPA 1.0, habitual en ejemplos antiguos. Añade `if` antes de la llave: `allow if {`.

```sh
cat > old.rego <<'EOF'
package old

allow {
    input.user == "ana"
}
EOF
opa check old.rego
```

**Un archivo al que le falta un campo pasa.** Si `input.replicas` no existe, la comparación no tiene valor, el bloque no añade ningún mensaje y el archivo se permite. Añade una regla que exija el campo.

```sh
echo '{"name": "shop", "image": "registry.example.com/shop:1.4.0"}' > partial.json
opa eval --format raw --data policy --input partial.json 'data.deploy.allow'
cat > policy/required.rego <<'EOF'
package deploy

deny contains "falta replicas" if not input.replicas
EOF
opa eval --format raw --data policy --input partial.json 'data.deploy.allow'
```

```text
true
false
```

**Falla con `merge error`.** Al recibir una carpeta, OPA carga todos sus archivos `.rego`, `.json` y `.yaml`, y dos de ellos dan valores distintos al mismo campo. Deja en la carpeta de la política solo las reglas, las pruebas y los datos, y guarda fuera los JSON que revisas, como en este ejemplo.

## Para seguir

- [La documentación de OPA](https://www.openpolicyagent.org/docs) (en inglés).
- [La referencia de Rego](https://www.openpolicyagent.org/docs/policy-language), el lenguaje de las políticas (en inglés).
- Ejecuta `opa eval --help` para ver los formatos de salida y las demás opciones.
