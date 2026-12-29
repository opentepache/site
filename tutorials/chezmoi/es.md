---
title: Administra tus dotfiles con chezmoi
description: Guarda tus archivos de configuración en una carpeta con Git, revisa cada cambio antes de aplicarlo y úsalos en varios equipos.
packages: [chezmoi]
tested: {chezmoi: 2.75.0}
updated: 2026-12-28
---
Los dotfiles son los archivos de configuración de tu carpeta personal, como `.gitconfig` o `.bashrc`. chezmoi guarda una copia de los que elijas en una carpeta aparte, la carpeta de origen, que es un repositorio de Git. Editas la copia, revisas la diferencia y la aplicas. Con el mismo repositorio puedes preparar otro equipo, aunque allí cambien algunos valores.

Esta guía es para ti si tienes ajustes que no quieres perder o si trabajas en más de un equipo.

## Prepara una carpeta personal de práctica

Para no tocar tus archivos reales, los ejemplos se ejecutan con `HOME` apuntando a una carpeta nueva. El cambio dura hasta que cierres esa terminal. Las dos variables que se quitan con `unset` podrían llevar a chezmoi a otro lugar.

```sh
mkdir -p ~/chezmoi-demo
export HOME=~/chezmoi-demo
unset XDG_CONFIG_HOME XDG_DATA_HOME
cd
cat > .gitconfig <<'EOF'
[user]
    name = Ana Ejemplo
    email = ana@example.com
[alias]
    st = status
EOF
```

## Pon tu primer archivo bajo chezmoi

`init` crea la carpeta de origen y `add` copia un archivo en ella. `managed` lista lo que chezmoi tiene a su cargo y `source-path` dice dónde está la copia.

```sh
chezmoi init
chezmoi add ~/.gitconfig
chezmoi managed
chezmoi source-path ~/.gitconfig
```

```text
.gitconfig
/home/ana/chezmoi-demo/.local/share/chezmoi/dot_gitconfig
```

La ruta empieza por tu propia carpeta personal. En la carpeta de origen, el punto inicial se convierte en `dot_`, así que allí el archivo no está oculto.

## Cambia un archivo y revisa antes de aplicar

Lo habitual es `chezmoi edit ~/.gitconfig`, que abre la copia en el editor que indica tu variable `EDITOR`. Aquí la edición la hace `sed` para que el ejemplo se pueda repetir. Tu carpeta personal todavía no cambia: `diff` muestra qué cambiaría y `apply` lo escribe. La opción `-v` imprime los cambios a medida que los hace. Si la salida se abre en un paginador, sal con `q`.

```sh
sed -i 's/st = status/st = status --short/' "$(chezmoi source-path ~/.gitconfig)"
chezmoi diff
chezmoi apply -v
```

`diff` y `apply -v` imprimen lo mismo:

```text
diff --git a/.gitconfig b/.gitconfig
index 4d4e9440a9fe78912cc201e9b04c65d1e4be7493..c7e7bd4e2a57b3e80054c491987e840d917f730b 100644
--- a/.gitconfig
+++ b/.gitconfig
@@ -2,4 +2,4 @@ [user]
     name = Ana Ejemplo
     email = ana@example.com
 [alias]
-    st = status
+    st = status --short
```

## Conserva un cambio que hiciste directamente

A veces editas el archivo directamente en tu carpeta personal, o lo hace otro programa. `status` lo muestra con dos letras: aquí `MM` indica que el archivo cambió desde la última vez que chezmoi lo escribió y que `apply` lo volvería a cambiar. `re-add` copia el contenido nuevo a la carpeta de origen.

```sh
printf '    co = checkout\n' >> ~/.gitconfig
chezmoi status
chezmoi re-add
chezmoi status
```

```text
MM .gitconfig
```

El segundo `status` no imprime nada porque los dos lados vuelven a coincidir.

## Usa un valor distinto en cada equipo

Una plantilla es un archivo con huecos que chezmoi rellena. Imagina que tu dirección de correo cambia de un equipo a otro. Escribe el valor local en el archivo de configuración de chezmoi, que se queda en ese equipo. Después convierte el archivo en plantilla con `chattr +template` y cambia la dirección por `{{ .email }}`.

```sh
mkdir -p ~/.config/chezmoi
cat > ~/.config/chezmoi/chezmoi.toml <<'EOF'
[data]
    email = "ana@example.com"
EOF
chezmoi chattr +template ~/.gitconfig
sed -i 's/email = .*/email = {{ .email }}/' "$(chezmoi source-path ~/.gitconfig)"
cat "$(chezmoi source-path ~/.gitconfig)"
```

```text
[user]
    name = Ana Ejemplo
    email = {{ .email }}
[alias]
    st = status --short
    co = checkout
```

`chezmoi cat ~/.gitconfig` imprime el archivo con los valores puestos, sin escribirlo. `chezmoi data` lista todos los valores que puedes usar, entre ellos `.chezmoi.os` y `.chezmoi.hostname`.

## Lleva los archivos a otro equipo

Guarda la carpeta de origen con Git, que tiene que estar instalado. `chezmoi git --` ejecuta Git dentro de esa carpeta, estés donde estés.

```sh
sudo apt-get install -y git
chezmoi git -- add -A
chezmoi git -- commit -qm "primeros dotfiles"
git clone -q --bare ~/.local/share/chezmoi ~/dotfiles.git
```

Aquí la carpeta local `dotfiles.git` hace de repositorio en un servidor. Para simular un segundo equipo, crea otra carpeta personal con su propio valor de correo y deja que `init --apply` descargue el repositorio y escriba los archivos en un solo paso.

```sh
mkdir -p ~/laptop/.config/chezmoi
cat > ~/laptop/.config/chezmoi/chezmoi.toml <<'EOF'
[data]
    email = "ana@work.example.com"
EOF
HOME=~/laptop chezmoi init --apply ~/dotfiles.git
grep email ~/laptop/.gitconfig
```

```text
Cloning into '/home/ana/chezmoi-demo/laptop/.local/share/chezmoi'...
done.
    email = ana@work.example.com
```

En un equipo real pones la dirección de tu repositorio, y más adelante `chezmoi update` trae y aplica los cambios nuevos. Antes de subir dotfiles a un servidor, comprueba que no contengan contraseñas ni llaves.

## Problemas comunes

**`re-add` no recoge un cambio.** No toca las plantillas, para no sustituir los huecos por valores fijos. Haz el cambio con `chezmoi edit`. Sabes que un archivo es una plantilla porque su copia termina en `.tmpl`.

**`apply` pregunta qué hacer.** Cuando un archivo cambió fuera de chezmoi, avisa de que ha cambiado desde la última vez que lo escribió y ofrece ver la diferencia, sobrescribirlo o saltarlo. Mira primero la diferencia: al sobrescribir se pierde lo que escribiste a mano.

**`could not open a new TTY`.** Esa misma pregunta necesita una terminal interactiva, así que falla en los scripts. Resuelve la diferencia a mano antes de automatizar `apply`.

**Quieres dejar de administrar un archivo.** `chezmoi forget ~/.gitconfig` pide confirmación, borra la copia de la carpeta de origen y deja el archivo en tu carpeta personal.

## Para seguir

- [Inicio rápido de chezmoi](https://www.chezmoi.io/quick-start/), la introducción oficial (en inglés).
- [Diferencias entre equipos](https://www.chezmoi.io/user-guide/manage-machine-to-machine-differences/), para saber más de las plantillas (en inglés).
