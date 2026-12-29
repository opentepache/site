---
title: Lee y modifica archivos YAML con yq
description: Consulta, cambia, convierte y combina YAML desde la terminal, con ejemplos que puedes copiar y comparar con su resultado real.
packages: [yq]
tested: {yq: 4.55.1}
updated: 2026-12-28
---
Muchos archivos de configuración usan YAML. Editarlos a mano sirve hasta que un script necesita leer un valor o cambiarlo en cada ejecución. yq hace eso desde la terminal: escribes una expresión corta que indica qué parte del archivo te interesa, y yq la muestra o la cambia.

Esta guía es para quien trabaja con archivos de configuración y quiere dejar de tratarlos con `grep` y `sed`. El yq que se describe aquí es el de Mike Farah. Debian y Ubuntu tienen otro programa con el mismo nombre, así que un ejemplo escrito para uno no siempre sirve en el otro.

## Prepara un archivo de ejemplo

Crea una carpeta con un archivo pequeño para practicar:

```sh
mkdir -p ~/yq-demo && cd ~/yq-demo
cat > app.yaml <<'EOF'
# Configuración del servicio de ejemplo
name: demo
replicas: 2
image:
  repo: registry.example.com/demo
  tag: "1.4.0"

servers:
  - name: web-1
    address: 192.0.2.10
    enabled: true
  - name: web-2
    address: 192.0.2.11
    enabled: false
EOF
```

## Lee valores

Una expresión es un camino dentro del archivo. Empieza con un punto y cada punto adicional baja un nivel. Los corchetes después de una lista, `[]`, recorren todos sus elementos. El signo `|` pasa el resultado al paso siguiente, y `length` cuenta elementos.

```sh
yq '.image.tag' app.yaml
yq '.servers[].name' app.yaml
yq '.servers | length' app.yaml
```

```text
1.4.0
web-1
web-2
2
```

Para quedarte con los elementos que cumplen una condición, usa `select`. Esto muestra la dirección de los servidores activos:

```sh
yq '.servers[] | select(.enabled == true) | .address' app.yaml
```

```text
192.0.2.10
```

Escribe la expresión entre comillas simples. Así la shell no interpreta caracteres como `|`, `[` o `*`.

## Cambia un valor

Si no dices otra cosa, yq muestra el resultado completo y deja el archivo como estaba. Eso permite revisar un cambio con `diff`, que compara el archivo con lo que yq escribiría:

```sh
yq '.replicas = 3' app.yaml | diff app.yaml -
```

```text
3c3
< replicas: 2
---
> replicas: 3
7d6
< 
```

Además del valor, la comparación muestra que desaparece una línea en blanco. yq conserva los comentarios, pero las líneas en blanco pueden perderse al escribir un archivo.

La opción `-i` (in place) sobrescribe el archivo, así que revisa antes o tenlo bajo control de versiones. Para usar un valor guardado en una variable, `strenv` lo lee como texto, sin pegarlo dentro de la expresión:

```sh
yq -i '.replicas = 3' app.yaml
TAG=1.5.0 yq -i '.image.tag = strenv(TAG)' app.yaml
yq '.replicas, .image.tag' app.yaml
```

```text
3
1.5.0
```

## Agrega y quita elementos de una lista

`+=` añade al final de una lista y `del` elimina lo que la expresión seleccione. Las dos órdenes modifican `app.yaml`: la primera agrega un servidor y la segunda quita los desactivados.

```sh
yq -i '.servers += [{"name": "web-3", "address": "192.0.2.12", "enabled": true}]' app.yaml
yq -i 'del(.servers[] | select(.enabled == false))' app.yaml
yq '.servers[].name' app.yaml
```

```text
web-1
web-3
```

## Convierte entre formatos

`-o` fija el formato de salida. JSON sirve para otros programas, y CSV para una hoja de cálculo cuando los datos son una lista de elementos con los mismos campos.

```sh
yq -o=json '.image' app.yaml
yq -o=csv '.servers' app.yaml
```

```text
{
  "repo": "registry.example.com/demo",
  "tag": "1.5.0"
}
name,address,enabled
web-1,192.0.2.10,true
web-3,192.0.2.12,true
```

El camino contrario usa `-p`, que fija el formato de entrada:

```sh
echo '{"service": {"ports": [8080, 8443]}}' > ports.json
yq -p=json -o=yaml ports.json
```

```text
service:
  ports:
    - 8080
    - 8443
```

yq puede deducir el formato de entrada por la extensión del archivo, así que aquí `-p` es opcional. `-o=yaml` no lo es: `yq ports.json` vuelve a mostrar JSON. Usa `-p` cuando los datos lleguen desde otra orden, porque entonces no hay extensión que mirar.

yq también maneja XML, TOML y otros formatos. `yq --help` los enumera junto a estas dos opciones.

## Combina dos archivos

Un caso habitual es tener un archivo base y otro que solo contiene lo que cambia en producción. `load` lee el segundo, y `*=` lo aplica sobre el primero: los mapas se combinan clave por clave y ganan los valores del segundo archivo. Las listas no se combinan: la del segundo archivo sustituye a la del primero. Aquí el resultado va a un archivo nuevo, de modo que los dos originales quedan intactos.

```sh
cat > prod.yaml <<'EOF'
replicas: 5
image:
  tag: "2.0.0"
EOF
yq '. *= load("prod.yaml")' app.yaml > final.yaml
yq '.replicas, .image' final.yaml
```

```text
5
repo: registry.example.com/demo
tag: "2.0.0"
```

## Problemas comunes

**Una clave con puntos en el nombre devuelve `null`.** yq lee cada punto como un nivel más. Escribe la clave entre corchetes y comillas dobles:

```sh
echo '"app.kubernetes.io/name": demo' > labels.yaml
yq '.["app.kubernetes.io/name"]' labels.yaml
```

```text
demo
```

**Un valor que no existe aparece como `null` y el script sigue.** Con `-e`, yq avisa del error y termina con estado de fallo cuando no hay coincidencias, o cuando el resultado es `null` o `false`. Aquí `> /dev/null` oculta el valor, porque solo interesa la comprobación:

```sh
yq '.image.version' app.yaml
yq -e '.image.version' app.yaml > /dev/null || echo "no hay campo version"
```

```text
null
Error: no matches found
no hay campo version
```

**Falla una expresión copiada de otro sitio.** Comprueba qué programa estás usando con `yq --version`. El de esta guía menciona `mikefarah` en la respuesta. Su paquete se llama igual que el de Debian y Ubuntu, así que ocupa su lugar: no puedes tener los dos instalados.

## Para seguir

- [Documentación de yq](https://mikefarah.gitbook.io/yq/), en inglés, con todos los operadores y ejemplos de cada uno.
- [Código fuente y notas de cada versión](https://github.com/mikefarah/yq).
