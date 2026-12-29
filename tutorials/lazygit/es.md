---
title: Trabaja con Git a pantalla completa con lazygit
description: Prepara partes de un archivo, corrige commits antiguos, ordena el historial y deshaz errores con lazygit en un repositorio de práctica.
packages: [lazygit]
tested: {lazygit: 0.69.0}
updated: 2026-12-28
---
lazygit es un programa de pantalla completa para Git que funciona en la terminal. Muestra a la vez tus cambios, ramas, commits y stashes, y actúas sobre ellos con una sola tecla. Esta guía es para quien ya hace commits con la orden `git` y quiere elegir cambios, corregir commits anteriores y recuperarse de errores sin memorizar órdenes largas.

De forma predeterminada, lazygit consulta GitHub más o menos una vez al día para saber si hay una versión nueva. La última sección explica cómo desactivarlo.

## Prepara un repositorio de práctica

Crea un repositorio pequeño con algunos commits descuidados y cambios pendientes:

```sh
mkdir -p ~/lazygit-demo && cd ~/lazygit-demo
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
printf '[server]\nport = 8080\naddress = 192.0.2.10\ntimeout = 30\nworkers = 4\n\n[cache]\nsize = 100\nexpire = 60\n\n[log]\nlevel = info\n' > app.ini
git add app.ini && git commit -qm "Agrega la configuración"
printf 'echo "iniciando la demo"\n' > start.sh
git add start.sh && git commit -qm "cosas"
printf '# Demo\n\nEjecuta start.sh para empesar.\n' > README.md
git add README.md && git commit -qm "Agrega README"
sed -i 's/empesar/empezar/' README.md
git commit -qam "errata"
sed -i 's/port = 8080/port = 9090/; s/level = info/level = debug/' app.ini
echo "ideas pendientes" > notes.txt
git status --short
git log --format=%s
```

```text
 M app.ini
?? notes.txt
errata
Agrega README
cosas
Agrega la configuración
```

`app.ini` tiene dos cambios separados y `notes.txt` es un archivo que Git todavía no sigue. Hay dos commits que arreglar: uno tiene un mensaje que no dice nada y otro solo corrige una errata del anterior.

## Ábrelo y muévete

Ejecuta `lazygit` dentro del repositorio. La primera vez aparece un recuadro de bienvenida; ciérralo con Enter. Los paneles de la izquierda están numerados y la zona grande de la derecha muestra el detalle de lo que tengas seleccionado.

| Tecla | Qué hace |
|---|---|
| `1` a `5` | Ir a estado, archivos, ramas, commits o stash |
| Flechas arriba y abajo | Moverse dentro de un panel |
| Enter | Entrar en el elemento seleccionado |
| Esc | Volver o cancelar |
| `?` | Ver las teclas disponibles en el panel actual |
| `q` | Salir |

La línea inferior también recuerda las teclas principales del panel en el que estás.

## Haz un commit con solo una parte de un archivo

En el panel de archivos, ve hasta `app.ini` y pulsa Enter. El foco pasa a las diferencias, donde lazygit selecciona un bloque de líneas cambiadas cada vez.

| Tecla | Qué hace |
|---|---|
| Espacio | Preparar el bloque seleccionado para el siguiente commit |
| `a` | Alternar entre seleccionar bloques o líneas sueltas |
| Tab | Alternar entre los cambios sin preparar y los preparados |
| `c` | Escribir el mensaje y hacer el commit |

Pulsa Espacio una vez: el cambio de puerto queda preparado y el del nivel de registro se queda fuera. Vuelve a los archivos con Esc, pulsa `c`, escribe `Cambia el puerto` y pulsa Enter. El commit nuevo aparece arriba en el panel de commits.

## Añade un olvido a un commit anterior

Imagina que al script de inicio le falta una línea. Sal con `q` y agrégala:

```sh
echo 'echo "se detiene con Ctrl+C"' >> start.sh
```

Abre `lazygit` otra vez. En el panel de archivos, selecciona `start.sh` y pulsa Espacio. Pasa al panel de commits con `4`, elige el commit `cosas` y pulsa `A` (mayúscula). Confirma con Enter.

lazygit reescribe ese commit para que incluya la línea preparada. El otro cambio de `app.ini` sigue como estaba. Los commits que van encima reciben identificadores nuevos, así que haz esto solo con commits que aún no hayas compartido.

## Ordena el historial

Estas teclas funcionan en el panel de commits:

| Tecla | Qué hace |
|---|---|
| `r` | Cambiar el mensaje del commit seleccionado |
| `f` | Unirlo con el de abajo y descartar su mensaje |
| `s` | Unirlo con el de abajo y conservar los dos mensajes |
| Ctrl+J y Ctrl+K | Bajar o subir el commit |

Selecciona `errata` y pulsa `f`. Se abre un menú con la opción fixup ya marcada; pulsa Enter. Ese commit desaparece y su corrección pasa a formar parte de `Agrega README`.

Después selecciona `cosas`, pulsa `r`, borra el texto anterior con Retroceso, escribe `Agrega el script de inicio` y pulsa Enter.

## Deshaz el último paso

Pulsa `z`. lazygit indica a qué commit va a volver y espera a que confirmes con Enter. En el ejemplo, el mensaje vuelve a ser `cosas`. Con `Z` (mayúscula) rehaces lo que deshiciste.

Esta función se basa en el reflog, el registro que Git lleva de por dónde ha pasado cada rama. Cubre commits y cambios de rama, pero no recupera modificaciones de archivos que hayas descartado ni retira lo que ya enviaste a un remoto.

## Problemas comunes

**Aparece un aviso de conflicto después de `A`, `f` o `s`.** Un commit posterior toca las mismas líneas. El recuadro permite ver los conflictos o cancelar el rebase. Si no quieres resolverlos ahora, cancela con `a`. Después de `f` o `s`, todo vuelve a como estaba. Después de `A`, los cambios que preparaste quedan en un commit de más cuyo mensaje empieza por `fixup!`: pulsa `z` y Enter para quitarlo y recuperarlos como cambios preparados.

**lazygit pregunta si debe crear un repositorio.** Lo abriste fuera de uno. Responde `n`. Si luego te ofrece una lista de repositorios recientes, elige uno, o cancela con Esc y abre lazygit otra vez en la carpeta correcta.

**No quieres la consulta diaria de versiones nuevas.** Las actualizaciones te llegan por APT, así que puedes desactivarla. Agrega estas líneas a `~/.config/lazygit/config.yml`, y crea el archivo si no existe:

```yaml
update:
  days: 0
```

## Para seguir

- [Documentación de lazygit](https://github.com/jesseduffield/lazygit/tree/v0.69.0/docs), en inglés, con la configuración y todas las teclas.
- [Cómo funciona deshacer](https://github.com/jesseduffield/lazygit/blob/v0.69.0/docs/Undoing.md).
