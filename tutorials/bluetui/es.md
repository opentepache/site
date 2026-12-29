---
title: Empareja y conecta dispositivos Bluetooth con bluetui
description: Busca, empareja, conecta y renombra audífonos, ratones o teclados desde la terminal, y cambia las teclas que usa bluetui.
packages: [bluetui]
tested: {bluetui: 0.8.3}
updated: 2026-12-28
---
bluetui es un programa de pantalla completa para administrar Bluetooth desde la terminal. Muestra tu adaptador (la radio Bluetooth del equipo), los dispositivos que ya emparejaste y los que encuentra cerca. Emparejar es la primera presentación entre dos dispositivos; desde entonces se reconocen.

Esta guía es para quien usa un equipo sin un panel de Bluetooth en el escritorio, por ejemplo con un gestor de ventanas en mosaico o solo con la consola. Necesitas un equipo con adaptador Bluetooth. bluetui no maneja la radio por sí mismo: le pide las cosas a BlueZ, el servicio de Bluetooth de Linux.

## Comprueba que el Bluetooth esté listo

Comprueba la versión:

```sh
bluetui --version
```

```text
bluetui 0.8.3
```

`rfkill` te dice si la radio está apagada por programa o por un interruptor físico. Instálalo con APT; hace falta `sudo` porque se instala software del sistema:

```sh
sudo apt-get install -y rfkill
```

Después revisa el servicio de Bluetooth y la radio. `rfkill` va con su ruta completa porque Debian lo guarda en una carpeta donde tu usuario no busca órdenes:

```sh norun
systemctl status bluetooth
/usr/sbin/rfkill list bluetooth
```

El servicio debe estar `active (running)`, y tanto `Soft blocked` como `Hard blocked` deben decir `no`. Si el servicio está detenido, arráncalo ahora y en cada inicio con `sudo systemctl enable --now bluetooth`.

## Abre bluetui y muévete

```sh norun
bluetui
```

La línea de abajo muestra las teclas del recuadro en el que estás, así que no necesitas memorizarlas.

| Tecla | Qué hace |
| --- | --- |
| Tab o l | Pasa al recuadro siguiente |
| Shift + Tab o h | Vuelve al recuadro anterior |
| Arriba y Abajo, o k y j | Recorre una lista |
| s | Inicia o detiene la búsqueda |
| q o Ctrl + c | Sale |

## Empareja un dispositivo nuevo

Antes, pon los audífonos, el ratón o el teclado en modo de emparejamiento. Cada modelo lo hace a su manera, por lo general manteniendo un botón hasta que parpadea una luz.

1. Pulsa `s`. Aparece un recuadro con los dispositivos encontrados, con su dirección y su nombre.
2. Pulsa `Tab` hasta elegir ese recuadro y colócate sobre tu dispositivo.
3. Pulsa `Enter` o `Space` para emparejar.
4. Vuelve a pulsar `s` para detener la búsqueda.

bluetui empareja, marca el dispositivo como de confianza y se conecta. De confianza quiere decir que después podrá reconectarse sin preguntarte.

Algunos dispositivos piden una comprobación. Si aparece un número de seis cifras, compáralo con el del otro aparato y responde `Yes` solo si coinciden; `Tab` cambia de respuesta y `Enter` la acepta. Un teclado, en cambio, puede pedirte que escribas en él el número de la pantalla y pulses su tecla Enter.

## Administra los dispositivos emparejados

Con el recuadro de dispositivos emparejados elegido:

| Tecla | Qué hace |
| --- | --- |
| Enter o Space | Conecta o desconecta |
| e | Le pone otro nombre |
| f | Lo marca como favorito o le quita la marca; los favoritos quedan arriba en la lista |
| t | Le da o le quita la confianza |
| u | Borra el emparejamiento |

La tabla indica si cada dispositivo es de confianza y si está conectado, y su nivel de batería cuando el dispositivo lo informa.

Al marcar un favorito la lista se reordena, pero la posición elegida no se mueve, así que puede quedar elegido otro dispositivo. Mira cuál es antes de pulsar la tecla siguiente.

Si borras un emparejamiento, tendrás que emparejar de nuevo para usar el dispositivo. bluetui pregunta antes, con `No` elegido: pulsa `Tab` y luego `Enter` para borrarlo, o `Esc` para conservarlo.

## Controla el adaptador

Elige el recuadro del adaptador para cambiar cómo se comporta tu equipo:

| Tecla | Qué hace |
| --- | --- |
| o | Enciende o apaga la radio |
| d | Hace visible tu equipo para otros dispositivos, o lo oculta |
| p | Permite o rechaza emparejamientos nuevos |

Deja tu equipo oculto cuando no vayas a agregar nada, sobre todo en lugares públicos. Si apagas la radio se desconectan todos los dispositivos, incluido un teclado Bluetooth con el que estés escribiendo.

## Cambia las teclas

bluetui lee sus ajustes de `~/.config/bluetui/config.toml`. Prueba primero los cambios en un archivo aparte. Este permite salir con `Esc` y busca con `r`:

```sh
mkdir -p ~/bluetui-demo
cat > ~/bluetui-demo/config.toml <<'EOF'
toggle_scanning = "r"
esc_quit = true

[paired_device]
rename = "n"
EOF
```

Abre bluetui con ese archivo mediante `-c`:

```sh norun
bluetui -c ~/bluetui-demo/config.toml
```

Las teclas que no menciones conservan su valor habitual. La línea de abajo sigue mostrando `s` para la búsqueda aunque cambies esa tecla; la que funciona es la nueva. No reutilices `q`, `h`, `j`, `k` ni `l`, que ya sirven para moverse o salir. Cuando te convenza, copia el archivo a `~/.config/bluetui/config.toml`.

## Problemas comunes

**Dice `The bluetooth device is soft blocked`.** Un programa apagó la radio. Ejecuta `sudo rfkill unblock bluetooth` y abre bluetui otra vez. Si el mensaje dice `hard blocked`, usa el interruptor físico o la tecla de tu portátil.

**bluetui se cierra enseguida sin decir nada.** El error se borra junto con la pantalla. Guárdalo en un archivo con `bluetui 2> ~/bluetui-demo/error.txt` y léelo con `cat ~/bluetui-demo/error.txt`. Si menciona D-Bus, el canal con el que los programas hablan con los servicios, bluetui no pudo comunicarse con BlueZ: revísalo con `systemctl status bluetooth`.

**Los iconos se ven como cuadros.** Necesitan una tipografía Nerd Font en la terminal. Si no la tienes, ejecuta `bluetui --ascii`. En la versión 0.8.3, la línea `ascii` del archivo de configuración no tiene efecto; usa la opción.

**Dice `No Bluetooth adapters found`.** El sistema no ve ninguna radio Bluetooth. Si la tuya es un adaptador USB, conéctalo: bluetui vuelve a mirar por su cuenta, así que no hace falta reiniciarlo.

## Para seguir

- [Documentación de bluetui](https://github.com/pythops/bluetui#readme), en inglés, con todos los ajustes.
- [Bluetooth en la wiki de Debian](https://wiki.debian.org/BluetoothUser), en inglés, sobre el servicio y los controladores.
