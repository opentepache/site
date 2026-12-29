---
title: Programa, prueba y compila para otros equipos con Zig y zls
description: Ejecuta y prueba un programa en Zig, crea un proyecto, compílalo para Windows y ARM, compila C para otro equipo y ve los errores en tu editor.
packages: [zig, zls]
tested: {zig: 0.17.1, zls: 0.17.1}
updated: 2026-12-28
---
Zig es un lenguaje de programación cuyo compilador también da formato al código, ejecuta pruebas, construye proyectos y compila para otros sistemas. zls es un servidor de lenguaje para Zig: el programa al que un editor le pide errores, autocompletado y definiciones.

Esta guía es para quien empieza con Zig o quiere probarlo como compilador de C. Zig todavía no llega a la versión 1.0 y cambia de una versión a otra, así que el código escrito para otra puede no compilar. Los ejemplos corresponden a la 0.17.1.

## Prepara un programa de ejemplo

Una sección usa `file`, que dice de qué tipo es un archivo, y la última usa Neovim. Instala ambos con APT; hace falta `sudo` porque APT modifica el sistema:

```sh
sudo apt-get install -y file neovim
```

Crea una carpeta con un programa pequeño que convierte temperaturas. El bloque `test` del final comprueba un resultado:

```sh
mkdir -p ~/zig-demo && cd ~/zig-demo
cat > temp.zig <<'EOF'
const std = @import("std");

fn toFahrenheit(c: f64) f64 {
    return c * 9 / 5 + 32;
}

pub fn main() void {
    for ([_]f64{ -40, 0, 37, 100 }) |c| {
        std.debug.print("{d} C = {d} F\n", .{ c, toFahrenheit(c) });
    }
}

test "boiling point" {
    try std.testing.expectEqual(212, toFahrenheit(100));
}
EOF
```

## Ejecuta y prueba un archivo

`run` compila el archivo y lo arranca en un solo paso. `test` compila y ejecuta solo los bloques `test`:

```sh
zig run temp.zig
zig test temp.zig
```

```text
-40 C = -40 F
0 C = 32 F
37 C = 98.6 F
100 C = 212 F
1/1 temp.test.boiling point...OK
All 1 tests passed.
```

La primera compilación tarda más: Zig guarda lo que compila en `~/.cache/zig` y lo reutiliza. `std.debug.print` escribe en la salida de errores, suficiente para ejemplos como este.

## Da formato al código

Zig tiene un solo estilo oficial. Crea un archivo mal espaciado, pregunta qué archivos no siguen el estilo y luego corrígelo:

```sh
printf 'pub fn  add(a:u8,b:u8)u8{return a+b;}\n' > add.zig
zig fmt --check .
zig fmt add.zig
cat add.zig
```

```text
./add.zig
add.zig
pub fn add(a: u8, b: u8) u8 {
    return a + b;
}
```

`--check` solo enumera los archivos y termina con error, lo que sirve en una tarea de integración continua. Sin esa opción, `zig fmt` reescribe el archivo e imprime su nombre.

## Crea un proyecto

Cuando hay más de un archivo, `zig init` crea en la carpeta actual un proyecto con un guion de construcción escrito en Zig:

```sh
mkdir -p hello && cd hello
zig init
zig build run
zig build test && echo "tests passed"
cd ..
```

```text
info: created build.zig
info: created build.zig.zon
info: created src/main.zig
info: created src/root.zig
info: see `zig build --help` for a menu of options
All your codebase are belong to us.
info: arg: ./zig-out/bin/hello
Run `zig build test` to run the tests.
tests passed
```

`src/main.zig` es el programa, `src/root.zig` tiene el código pensado para importarse y `build.zig` dice cómo construirlos. `zig build` deja el programa en `zig-out/bin`. El programa escribe en dos salidas distintas, así que el orden de sus líneas puede variar. `zig build --help` enumera los pasos y opciones del proyecto.

## Compila para otro sistema

La opción `-target` nombra el procesador y el sistema, y el compilador trae lo que necesita para ellos. `-O small` optimiza el tamaño y `-femit-bin` fija el nombre del resultado. Estas órdenes se ejecutan desde la carpeta `zig-demo`:

```sh
zig build-exe temp.zig -O small -target x86_64-windows
zig build-exe temp.zig -O small -target aarch64-linux -femit-bin=temp-arm64
file temp.exe temp-arm64
```

```text
temp.exe:   PE32+ executable for MS Windows 6.00 (console), x86-64, 7 sections
temp-arm64: ELF 64-bit LSB executable, ARM aarch64, version 1 (SYSV), statically linked, stripped
```

Ahora tienes un programa para Windows y otro para Linux ARM de 64 bits, sin salir de tu equipo. `zig targets` enumera las combinaciones. Lo mismo vale para C, con `zig cc` en el lugar de tu compilador:

```sh
cat > hi.c <<'EOF'
#include <stdio.h>
int main(void) { puts("hi from C"); return 0; }
EOF
zig cc -target aarch64-linux-musl hi.c -o hi-arm64
file hi-arm64 | cut -d, -f1,2,4
```

```text
hi-arm64: ELF 64-bit LSB executable, ARM aarch64, statically linked
```

La orden `cut` deja solo los campos que interesan aquí. `musl` es una biblioteca de C pequeña que queda dentro del programa, así que no depende de las bibliotecas del equipo donde se ejecute. La primera compilación para un destino puede tardar un minuto.

## Ve los errores en tu editor con zls

Los editores hablan con zls mediante el Language Server Protocol. Muchos tienen una extensión de Zig que lo arranca por ti. En Neovim bastan las pocas líneas de `zls.lua`. La última orden abre un archivo con un descuido sin mostrar el editor, espera a zls e imprime lo que señala:

```sh
cat > zls.lua <<'EOF'
vim.api.nvim_create_autocmd("FileType", {
  pattern = "zig",
  callback = function(args)
    local root = vim.fs.root(args.buf, { "build.zig" }) or vim.fn.getcwd()
    vim.lsp.start({ name = "zls", cmd = { "zls" }, root_dir = root })
  end,
})
EOF
cat > total.zig <<'EOF'
const std = @import("std");

pub fn main() void {
    var total: u8 = 0;
    std.debug.print("{d}\n", .{total});
}
EOF
nvim -u zls.lua --headless total.zig "+sleep 6" \
  "+lua for _, d in ipairs(vim.diagnostic.get(0)) do io.write('line ', d.lnum + 1, ': ', d.message, '\n') end" +qa
```

```text
line 4: local variable is never mutated
```

Para trabajar en el archivo, ábrelo con `nvim -u zls.lua total.zig`. `-u` usa ese archivo como configuración en lugar de la tuya; para que quede fija, copia su contenido en `~/.config/nvim/init.lua`. Estas teclas aprovechan lo que sabe zls, con el cursor sobre un nombre:

| Tecla | Qué hace |
| --- | --- |
| `K` | Muestra la documentación del nombre (modo normal) |
| `Ctrl+]` | Va a su definición (modo normal) |
| `Ctrl+X` `Ctrl+O` | Completa el nombre que estás escribiendo (modo de inserción) |

Aquí `total` debería ser `const`, porque nada lo cambia. zls marca lo que puede ver leyendo el código, como esto. Un tipo equivocado, en cambio, aparece al compilar. La [guía de compilación al guardar](https://zigtools.org/zls/guides/build-on-save/) explica cómo ver esos errores también en el editor.

## Problemas comunes

**`unused local constant` detiene la compilación.** En Zig, un nombre que se declara y no se usa es un error, no un aviso:

```sh
printf 'pub fn main() void {\n    const x = 1;\n}\n' > unused.zig
zig run unused.zig
```

```text
unused.zig:2:11: error: unused local constant
    const x = 1;
          ^
```

Bórralo, o escribe `_ = x;` mientras sigues trabajando en el código.

**Un ejemplo de internet no compila.** Seguramente se escribió para otra versión. Compáralo con la documentación de la versión que indica `zig version`.

**zls se comporta raro o marca errores que no existen.** Zig y zls deben coincidir en los dos primeros números de su versión, 0.17 en este caso. Compruébalo con `zig version` y `zls --version`.

**Quieres saber qué está haciendo zls.** `zls env` imprime la ruta de su registro y la del archivo de configuración que encontró, si hay alguno.

## Para seguir

- [Documentación del lenguaje Zig](https://ziglang.org/documentation/0.17.1/), de esta versión.
- [Documentación de zls](https://zigtools.org/zls/), con la configuración de editores y sus ajustes.
- [Guías y material de aprendizaje de Zig](https://ziglang.org/learn/).
