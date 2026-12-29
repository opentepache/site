---
title: Guarda secretos cifrados en tu repositorio con sops
description: Cifra archivos YAML y .env con sops y una llave age, lee o cambia un solo valor y pasa los secretos a un programa sin guardarlos en claro.
packages: [sops]
tested: {sops: 3.13.3}
updated: 2026-12-28
---
Las contraseñas y los tokens suelen acabar en un archivo de configuración que no puede entrar al control de versiones. sops cifra los valores de ese archivo y deja legibles los nombres. Así puedes subirlo al repositorio, ver en un diff qué entrada cambió y descifrarlo solo donde esté la llave privada.

Esta guía usa age, un programa de cifrado pequeño que Debian y Ubuntu incluyen, así que no necesitas cuenta en ningún servicio. sops también funciona con PGP y con los servicios de llaves de varios proveedores de nube. Conviene saber algo desde el principio: `sops --version` pregunta a GitHub si hay una versión más reciente. Si no quieres esa consulta, agrega `--disable-version-check`.

## Crea una llave y una regla

Instala age con APT, crea una carpeta de práctica y genera un par de llaves:

```sh
sudo apt-get install -y age
mkdir -p ~/sops-demo && cd ~/sops-demo
mkdir -p ~/.config/sops/age
age-keygen -o ~/.config/sops/age/keys.txt
```

El archivo `keys.txt` contiene la llave privada, y sops la busca en ese lugar sin que se lo indiques. Quien la tenga puede leer tus secretos, y sin ella tú no puedes. Guarda una copia en un lugar seguro y no la subas al repositorio. Si el archivo ya existe, `age-keygen` se niega a sobrescribirlo y puedes seguir con la tuya.

Un archivo `.sops.yaml` en el proyecto indica qué llave pública se usa con qué archivos. `age-keygen -y` imprime la llave pública que corresponde a la privada. `path_regex` es un patrón para los nombres: este abarca `secrets.yaml` y `secrets.env`.

```sh
PUBLIC_KEY=$(age-keygen -y ~/.config/sops/age/keys.txt)
cat > .sops.yaml <<EOF
creation_rules:
  - path_regex: secrets\.(yaml|env)\$
    age: $PUBLIC_KEY
EOF
cat > secrets.yaml <<'EOF'
# Credentials for the demo service
db:
  host: db.example.com
  user: demo
  password: change-me-please
EOF
```

## Cifra el archivo

`--in-place` reemplaza el archivo por su versión cifrada. Sin esa opción, sops imprime el resultado y deja el original como estaba.

```sh
sops encrypt --in-place secrets.yaml
grep -A 3 '^db:' secrets.yaml | cut -c 1-60
sops filestatus secrets.yaml
```

`cut` solo acorta las líneas para la pantalla. Tu texto cifrado será distinto:

```text
db:
    host: ENC[AES256_GCM,data:roSMkppcCSBxMOfokyQ=,iv:q9+vtI
    user: ENC[AES256_GCM,data:PvR2FA==,iv:NtercU7MuJYsaUJ732
    password: ENC[AES256_GCM,data:S/o8t6F5gP1HsO+andVNqg==,i
{"encrypted":true}
```

Los nombres `host`, `user` y `password` quedan a la vista, así que no pongas secretos en ellos. Los comentarios también se cifran. Al final del archivo, sops agrega un bloque `sops`: contiene la llave que cifra los valores, protegida a su vez con tu llave pública, y una suma de comprobación del contenido.

## Lee los secretos

`decrypt` muestra el texto en claro sin tocar el archivo. `--extract` devuelve un solo valor, que se señala con la ruta de nombres entre corchetes:

```sh
sops decrypt secrets.yaml
sops decrypt --extract '["db"]["password"]' secrets.yaml
```

```text
# Credentials for the demo service
db:
    host: db.example.com
    user: demo
    password: change-me-please
change-me-please
```

La última línea es el valor solo. sops no agrega un salto de línea después, así que el indicador de la terminal puede quedar pegado a él. sops reescribe el YAML con sangría de cuatro espacios.

## Cambia un valor

Para editar a mano, `sops edit` abre el archivo descifrado en el editor que indique la variable `SOPS_EDITOR` o `EDITOR`, y lo vuelve a cifrar cuando lo cierras:

```sh norun
sops edit secrets.yaml
```

En un script, `set` cambia o agrega una entrada. El valor nuevo se escribe en JSON, por lo que un texto va entre comillas dobles. Con `--value-stdin` llega por una tubería y no aparece en la lista de procesos. Con un secreto de verdad, tómalo de un archivo o de otro programa, porque un `echo` con el valor escrito queda en el historial de la terminal.

```sh
echo '"new-value-for-db"' | sops set --value-stdin secrets.yaml '["db"]["password"]'
sops set secrets.yaml '["db"]["port"]' 5432
sops decrypt secrets.yaml
```

```text
# Credentials for the demo service
db:
    host: db.example.com
    user: demo
    password: new-value-for-db
    port: 5432
```

## Entrega los secretos a un programa

`exec-env` descifra un archivo y ejecuta una orden con cada entrada como variable de entorno. El texto en claro no llega a escribirse en el disco. Funciona con archivos planos, como los `.env`; uno con entradas anidadas, como `secrets.yaml`, lo rechaza:

```sh
echo 'API_TOKEN=demo-token-value' > secrets.env
sops encrypt --in-place secrets.env
sops exec-env secrets.env 'echo "The token is $API_TOKEN"'
```

```text
The token is demo-token-value
```

Las comillas simples importan: hacen que la variable la lea la orden que arranca sops y no tu terminal actual. Si el programa espera un archivo de configuración, `sops exec-file` le entrega uno temporal; escribe `{}` en la orden donde va la ruta.

## Da acceso a otra persona

Cada quien tiene su propia llave, y tú solo necesitas la pública. Aquí una segunda llave hace el papel de tu colega. Agrégala a la regla, separada por una coma, y ejecuta `updatekeys` para aplicar la regla a un archivo ya cifrado. `--yes` omite la pregunta de confirmación; quítala si quieres revisar antes el cambio. Repite la orden con `secrets.env` si esa persona también lo necesita.

```sh
age-keygen -o colleague.key
SECOND_KEY=$(age-keygen -y colleague.key)
sed -i "s/age: .*/age: $PUBLIC_KEY,$SECOND_KEY/" .sops.yaml
sops updatekeys --yes secrets.yaml
SOPS_AGE_KEY_FILE=colleague.key sops decrypt --extract '["db"]["host"]' secrets.yaml
```

La última orden descifra solo con la segunda llave:

```text
db.example.com
```

Quitar una llave de la regla no borra el acceso que ya hubo: esa persona pudo guardar los valores o una copia anterior del archivo. Cambia las contraseñas.

## Problemas comunes

**`no matching creation rules found`.** El nombre del archivo no coincide con ningún `path_regex` de `.sops.yaml`. Cambia el nombre o amplía el patrón.

```sh
echo 'token: demo' > other.yaml
sops encrypt other.yaml
```

```text
error loading config: no matching creation rules found
```

**`MAC mismatch`.** Alguien modificó el archivo cifrado sin sops, por ejemplo al borrar una línea o al resolver un conflicto de git. Recupera la versión anterior del control de versiones y haz el cambio con `sops edit` o `sops set`. Para verlo en una copia:

```sh
cp secrets.yaml broken.yaml
sed -i '/^ *user:/d' broken.yaml
sops decrypt broken.yaml 2>&1 | cut -c 1-40
```

```text
MAC mismatch. File has D1C26B84180590494
```

**`Failed to get the data key required to decrypt the SOPS file`.** sops no encontró una llave privada que sirva para ese archivo. Comprueba que `keys.txt` esté en `~/.config/sops/age/`, o señala otro archivo con la variable `SOPS_AGE_KEY_FILE`.

## Para seguir

- [Documentación de sops](https://getsops.io/docs/), con los demás tipos de llave y formatos.
- [age](https://github.com/FiloSottile/age), incluido el uso de llaves SSH.
