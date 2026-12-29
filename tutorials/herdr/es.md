---
title: Organiza agentes de programación con herdr
description: Divide la terminal en paneles, deja tus programas en marcha al salir y ve qué agente de programación espera tu respuesta con herdr.
packages: [herdr]
tested: {herdr: 0.9.5}
updated: 2026-12-28
---
herdr divide una terminal en paneles, pestañas y espacios de trabajo, y los mantiene en marcha aunque cierres la ventana. Está pensado para quien trabaja con varios agentes de programación a la vez: asistentes que escriben código y que herdr reconoce para mostrar cuál está trabajando y cuál espera una respuesta. Los agentes no vienen en el paquete; se instalan y se usan según sus propias condiciones.

Por omisión, herdr consulta `herdr.dev` en segundo plano para saber si hay versiones nuevas y para actualizar las reglas con las que detecta agentes. Abajo se desactiva; el programa se actualiza con APT.

## Prepara la configuración

La orden siguiente crea el archivo de ajustes solo si no existe. Si ya tienes uno, agrega las dos secciones a mano. `[update]` desactiva las consultas en segundo plano. `[ui.sidebar.agents]` hace que la barra lateral muestre el estado de cada agente con una palabra, además del punto de color:

```sh
mkdir -p ~/herdr-demo ~/.config/herdr && cd ~/herdr-demo
[ -e ~/.config/herdr/config.toml ] || cat > ~/.config/herdr/config.toml <<'EOF'
[update]
version_check = false
manifest_check = false

[ui.sidebar.agents]
rows = [["state_icon", "workspace"], ["agent", "state_text"]]
EOF
herdr config check
```

```text
config: ok
```

## Abre herdr y divide la pantalla

Entra en la carpeta de tu proyecto y ejecuta:

```sh norun
herdr
```

La primera vez aparece una bienvenida: `Enter` continúa y `Esc` cierra la lista de integraciones que viene después. A la izquierda quedan los espacios de trabajo y los agentes. Puedes usar el ratón para elegir un panel, arrastrar sus bordes o abrir un menú con el botón derecho.

Con el teclado, pulsa primero el prefijo `Ctrl+b`, suéltalo y pulsa la tecla:

| Tecla tras `Ctrl+b` | Qué hace |
|---|---|
| `v` | Divide y abre un panel a la derecha |
| `-` | Divide y abre un panel abajo |
| `h` `j` `k` `l` | Pasa al panel izquierdo, inferior, superior o derecho |
| `z` | Amplía el panel; otra vez lo restaura |
| `x` | Cierra el panel |
| `c` | Abre una pestaña; escribe un nombre o pulsa `Enter` |
| `n` y `p` | Pestaña siguiente y anterior |
| `?` | Muestra los atajos |
| `q` | Se desconecta sin cerrar nada |

## Sal y vuelve sin perder el trabajo

Tras `Ctrl+b` y `q`, o al cerrar la ventana, un proceso en segundo plano mantiene tus programas. Vuelve a ejecutar `herdr` y los encuentras donde estaban. Para apagarlo todo, incluidos los programas de los paneles:

```sh norun
herdr server stop
```

Al arrancar de nuevo, herdr recupera los paneles y sus carpetas, pero los programas que corrían se han terminado.

## Sigue a los agentes

Arranca tu agente dentro de un panel, como harías en cualquier terminal. La barra lateral muestra su estado: trabajando (`working`), esperando tu respuesta (`blocked`), terminado sin que lo hayas visto (`done`) o en reposo (`idle`).

Para algunos agentes hay una integración que permite a herdr retomar su conversación cuando su servidor se reinicia; en algunos también informa de su estado. Instalarla modifica la configuración del agente. Por ejemplo, para Claude Code:

```sh norun
herdr integration install claude
```

## Controla herdr desde otra orden

Las mismas acciones se pueden automatizar. Aquí se usa una sesión aparte llamada `guia`, para no tocar la que tengas abierta. `server` la arranca sin pantalla:

```sh
herdr --session guia server > server.log 2>&1 &
sleep 2
herdr --session guia workspace create --cwd "$PWD" --label demo | grep -o '"pane_id":"[^"]*"'
```

```text
"pane_id":"w1:p1"
```

El panel se llama `w1:p1`: espacio 1, panel 1. `pane run` ejecuta una orden en él, `wait-output` espera a que aparezca un texto y `pane read` devuelve lo que hay en pantalla:

```sh
herdr --session guia pane run w1:p1 'seq 3; echo listo'
herdr --session guia pane wait-output w1:p1 --match listo --timeout 5000 >/dev/null
herdr --session guia pane read w1:p1
echo
```

```text
$ seq 3; echo listo
1
2
3
listo
$
```

Un programa propio también puede declarar su estado. herdr lo olvida cuando el panel vuelve a la shell, así que aquí `sleep` hace de programa en marcha. El ejemplo marca el panel como bloqueado y luego lista los agentes:

```sh
herdr --session guia pane run w1:p1 'sleep 60'
sleep 1
herdr --session guia pane report-agent w1:p1 --source demo --agent mi-script --state blocked
herdr --session guia agent list | grep -o '"agent":"[^"]*","agent_status":"[^"]*"'
```

```text
"agent":"mi-script","agent_status":"blocked"
```

Las respuestas completas son JSON. Al terminar, detén y borra la sesión de prueba:

```sh
herdr session stop guia
herdr session delete guia
```

```text
stopped session guia
deleted session guia
```

## Problemas comunes

**`nested herdr is disabled by default`.** Ejecutaste `herdr` dentro de un panel de herdr. No hace falta: usa los paneles y pestañas de la sesión en la que ya estás.

**`Ctrl+b` choca con otro programa, como tmux.** Cambia el prefijo con `prefix = "f12"`, u otra tecla, en la sección `[keys]` de `config.toml`. Después ejecuta `herdr server reload-config`.

**Un ajuste no tiene efecto.** `herdr config check` valida el archivo y muestra los errores que encuentre.

## Para seguir

- [Documentación de herdr](https://herdr.dev/tui/docs/), en inglés.
- [Agentes compatibles](https://herdr.dev/tui/docs/agents/).
- [Código fuente y notas de cada versión](https://github.com/herdrdev/herdr).
