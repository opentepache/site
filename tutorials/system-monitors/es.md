---
title: Vigila tu equipo y detén procesos con btm y btop
description: Mira CPU, memoria, disco y red en la terminal, encuentra un proceso por nombre o PID, detenlo con cuidado y conserva tu vista preferida.
packages: [btm, btop]
tested: {btm: 0.16.1, btop: 1.4.8}
updated: 2026-12-28
---
btm (la orden del proyecto bottom) y btop muestran lo que tu equipo está haciendo en este momento: procesador, memoria, discos, red y la lista de programas en marcha. Cada programa en marcha es un proceso y tiene un número, su PID.

Esta guía es para quien trabaja en un equipo o en un servidor desde la terminal y quiere saber qué lo está ocupando. Las dos herramientas hacen un trabajo parecido, así que puedes probar ambas y quedarte con la que prefieras. Ninguna necesita una cuenta.

## Prepara un proceso para practicar

Para aprender a detener un proceso sin riesgo, arranca uno que no hace nada durante quince minutos. El `&` lo deja en segundo plano y `$!` guarda su PID:

```sh
mkdir -p ~/monitor-demo
cd ~/monitor-demo
sleep 900 &
echo "PID: $!"
```

La shell imprime el número de trabajo y el PID, que en tu equipo será otro. Anótalo.

Comprueba las versiones que tienes:

```sh
btm --version
btop --version | head -n 1
```

```text
bottom 0.16.1
btop version: 1.4.8+87bb161
```

En la terminal, la segunda línea puede aparecer en negrita.

## Lee la pantalla con btm

Abre btm:

```sh norun
btm
```

Verás recuadros de CPU, memoria, temperaturas, discos, red y procesos. Las gráficas muestran el último minuto. Las velocidades de red van en bits por segundo.

| Tecla | Qué hace |
| --- | --- |
| Shift + flechas | Pasa a otro recuadro |
| Arriba y Abajo | Recorre una lista |
| e | Amplía el recuadro elegido; Esc regresa |
| c y m | Ordena los procesos por CPU o por memoria |
| t | Muestra los procesos en árbol, cada uno bajo el que lo creó |
| f | Congela la pantalla y la reanuda |
| ? | Muestra la ayuda |
| q | Sale |

## Encuentra un proceso y detenlo

Con el recuadro de procesos elegido, que es como arranca btm, pulsa `e` para que ocupe toda la pantalla. Después pulsa `/` y escribe `sleep`. Quedan solo los procesos que coinciden.

Un nombre puede coincidir con varios procesos. Para quedarte con uno, escribe `pid=` seguido del número que anotaste y pulsa `Esc` para cerrar el cuadro de búsqueda. El filtro se mantiene.

Pulsa `d` dos veces. btm abre una lista de señales, que son avisos que el sistema puede enviar a un proceso, y te pide confirmar. La que viene elegida es la 15 (TERM), que pide al programa que termine. Pulsa `Enter` para enviarla o `Esc` para arrepentirte. Usa la 9 (KILL) solo si un programa no hace caso a TERM, porque no le da ocasión de guardar nada.

Antes de confirmar, lee el nombre y el PID de ese cuadro. Solo puedes detener tus propios procesos, salvo que abras el monitor con `sudo`.

Si solo quieres mirar, por ejemplo en un servidor del que dependen otras personas, abre btm sin la posibilidad de enviar señales:

```sh norun
btm --read_only
```

## Haz lo mismo con btop

```sh norun
btop
```

btop coloca la CPU arriba; la memoria, los discos y la red a la izquierda, y los procesos a la derecha. Para repetir el ejercicio, arranca antes otro `sleep 900 &`.

| Tecla | Qué hace |
| --- | --- |
| f | Filtra los procesos; escribe un nombre o un PID y pulsa Enter |
| Delete | Quita el filtro |
| Arriba y Abajo | Elige un proceso |
| Izquierda y Derecha | Cambia la columna por la que se ordena |
| r | Invierte el orden |
| e | Muestra los procesos en árbol |
| Enter | Muestra los detalles del proceso elegido |
| t | Envía TERM al proceso elegido, después de preguntar |
| k | Envía KILL, después de preguntar |
| 1 a 4 | Oculta o muestra los recuadros de CPU, memoria, red y procesos |
| o | Abre las opciones, entre ellas el tema de colores |
| h | Muestra la ayuda |
| q | Sale |

btop guarda lo que elegiste al salir, en `~/.config/btop/btop.conf`. Si lo dejas en vista de árbol, así se abre la próxima vez.

## Conserva tus ajustes de btm

btm crea `~/.config/bottom/bottom.toml` la primera vez que se ejecuta, con todos los ajustes comentados. Para hacer pruebas sin tocarlo, escribe un archivo tuyo. Este actualiza cada dos segundos, arranca en vista de árbol y muestra menos columnas:

```sh
cat > ~/monitor-demo/bottom.toml <<'EOF'
[flags]
rate = "2s"

[processes]
default_tree = true
columns = ["PID", "Name", "CPU%", "Mem%", "User"]
EOF
```

Indícaselo a btm con `-C`:

```sh norun
btm -C ~/monitor-demo/bottom.toml
```

Para que los ajustes sean permanentes, pon esas líneas en `~/.config/bottom/bottom.toml`.

## Problemas comunes

**btop dice `Terminal size too small`.** Con sus recuadros habituales necesita 80 columnas por 24 filas. Agranda la ventana o usa `btm -b`, una vista sin gráficas que cabe en menos.

**btop dice `No UTF-8 locale detected`.** Pasa en sesiones sin ajustes de idioma, como algunas conexiones por SSH. Ábrelo con `LANG=C.UTF-8 btop`.

**Las gráficas se ven como cuadros o símbolos raros.** A la tipografía de la terminal le faltan los caracteres Braille con los que se dibujan. Elige otra o abre btm con `-m`, que dibuja con puntos.

**La búsqueda de btm no encuentra un PID.** Un número suelto se compara con los nombres de los procesos. Escribe `pid=1234`.

## Para seguir

- [Documentación de bottom](https://bottom.pages.dev/stable/), en inglés, con la sintaxis de búsqueda y todos los ajustes.
- [btop en GitHub](https://github.com/aristocratos/btop), con los temas y la configuración.
