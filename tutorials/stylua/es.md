---
title: Da formato a tu código Lua con StyLua
description: Revisa y aplica un mismo estilo a tus archivos Lua, guarda tus preferencias y comprueba el formato antes de cada commit.
packages: [stylua]
tested: {stylua: 2.7.0}
updated: 2026-12-30
---
Los archivos Lua que se editan durante mucho tiempo, o entre varias personas, acaban con sangrías, espacios y comillas mezclados. StyLua los reescribe con un formato único, de modo que las revisiones muestran cambios de comportamiento y no de espacios. Reorganiza el texto del código y no lo ejecuta.

Esta guía es para ti si escribes Lua, para un programa o para la configuración de un editor, y quieres que todos los archivos se vean igual.

## Crea unos archivos desordenados

Un archivo es código tuyo. El otro representa una biblioteca que copiaste en el proyecto y que no quieres tocar.

```sh
mkdir -p ~/stylua-demo/lua ~/stylua-demo/vendor && cd ~/stylua-demo
cat > lua/cart.lua <<'EOF'
local prices = {apple=3,banana=2,
      cherry = 5}
local function total(basket)
    local sum=0
  for name,qty in pairs(basket) do sum=sum+prices[name]*qty end
  return sum
end
print('total: '..total{apple=2,cherry=1})
EOF
printf 'local   x = {  1,2 }\nreturn x\n' > vendor/dep.lua
```

## Mira qué cambiaría

La opción `--check` compara cada archivo con su versión formateada y lo deja como está. Con `--output-format unified`, la diferencia se muestra con el formato habitual de los parches:

```sh
stylua --check --output-format unified lua
```

```text
--- old
+++ new
@@ -1,8 +1,9 @@
-local prices = {apple=3,banana=2,
-      cherry = 5}
+local prices = { apple = 3, banana = 2, cherry = 5 }
 local function total(basket)
-    local sum=0
-  for name,qty in pairs(basket) do sum=sum+prices[name]*qty end
-  return sum
+	local sum = 0
+	for name, qty in pairs(basket) do
+		sum = sum + prices[name] * qty
+	end
+	return sum
 end
-print('total: '..total{apple=2,cherry=1})
+print("total: " .. total({ apple = 2, cherry = 1 }))
```

Las líneas que empiezan con `-` son lo que tienes ahora, y las que empiezan con `+`, lo que StyLua escribiría. La orden termina con un estado de error cuando algo difiere.

## Aplica el formato

Sin `--check`, StyLua escribe el resultado encima de cada archivo que le das. Revisa antes la diferencia y, si el proyecto usa Git, guarda tu trabajo en un commit para poder volver atrás.

```sh
stylua lua
```

Los valores de partida son tabuladores para la sangría, líneas de hasta 120 columnas, comillas dobles y paréntesis en todas las llamadas a funciones. Para ver qué archivos siguen sin formato, usa `summary`. Aquí `.` es la carpeta actual con sus subcarpetas:

```sh
stylua --check --output-format summary .
```

```text
! Checking formatting...
./vendor/dep.lua
✕ Code style issues found in 1 file above.
```

## Define tu propio estilo

Anota tus preferencias en un archivo `stylua.toml` en la raíz del proyecto. Estas cuatro líneas eligen dos espacios y comillas simples, y dejan los paréntesis de las llamadas como los hayas escrito:

```sh
cat > stylua.toml <<'EOF'
indent_type = "Spaces"
indent_width = 2
quote_style = "AutoPreferSingle"
call_parentheses = "Input"
EOF
stylua lua
cat lua/cart.lua
```

```text
local prices = { apple = 3, banana = 2, cherry = 5 }
local function total(basket)
  local sum = 0
  for name, qty in pairs(basket) do
    sum = sum + prices[name] * qty
  end
  return sum
end
print('total: ' .. total({ apple = 2, cherry = 1 }))
```

Los paréntesis que agregó la primera ejecución se quedan, porque `Input` respeta lo que hay en el archivo en ese momento. Las comillas simples son una preferencia: StyLua sigue usando dobles cuando así evita escapar caracteres. Si el proyecto no tiene `stylua.toml`, StyLua toma los ajustes de `.editorconfig`, cuando existe.

## Deja partes sin tocar

Una tabla escrita como cuadrícula se lee mejor así. El comentario `-- stylua: ignore` protege la sentencia que viene después:

```sh
cat > lua/matrix.lua <<'EOF'
-- stylua: ignore
local identity = {
  { 1, 0, 0 },
  { 0, 1, 0 },
  { 0, 0, 1 },
}
local  other={1,2}
return identity, other
EOF
stylua lua/matrix.lua
cat lua/matrix.lua
```

```text
-- stylua: ignore
local identity = {
  { 1, 0, 0 },
  { 0, 1, 0 },
  { 0, 0, 1 },
}
local other = { 1, 2 }
return identity, other
```

Para omitir archivos o carpetas enteras, anótalos en `.styluaignore`, con los mismos patrones que `.gitignore`:

```sh
echo 'vendor/' > .styluaignore
stylua --check . && echo "ok"
```

```text
ok
```

## Comprueba el formato de forma automática

A un trabajo de integración continua le basta con `stylua --check .`: termina bien cuando todos los archivos tienen el formato y falla en caso contrario. Para comprobarlo antes de cada commit, crea `.git/hooks/pre-commit` con dos líneas, `#!/bin/sh` y `stylua --check .`, y hazlo ejecutable con `chmod +x`. El gancho revisa todos los archivos Lua del proyecto, no solo los del commit.

## Problemas comunes

**Dentro de una subcarpeta no se respetan tus ajustes.** StyLua busca `stylua.toml` desde la carpeta de cada archivo hasta la carpeta en la que lo ejecutas, y no sube más. Si lo ejecutas en una subcarpeta, no ve el archivo de la raíz. Ejecútalo desde la raíz del proyecto o agrega `--search-parent-directories`:

```sh
cd ~/stylua-demo/lua
stylua --check --output-format summary .
stylua --check --search-parent-directories . && echo "ok"
cd ..
```

```text
! Checking formatting...
./cart.lua
✕ Code style issues found in 1 file above.
ok
```

**Se da formato a un archivo que está en `.styluaignore`.** Al recorrer carpetas se omite, pero un archivo que nombras directamente sí se formatea. Los editores y los ganchos de Git suelen pasar nombres de archivo, así que agrega ahí `--respect-ignores`:

```sh
stylua --respect-ignores vendor/dep.lua
cat vendor/dep.lua
```

```text
local   x = {  1,2 }
return x
```

**Un archivo no se puede formatear.** StyLua tiene que entender el código antes de reescribirlo. Un error de sintaxis se informa con su línea y columna, y el archivo queda como estaba:

```sh
printf 'if x then\n  print(1)\n' > broken.lua
stylua broken.lua
```

```text
error: could not format file broken.lua: error parsing: unexpected token `` (3:1 to 3:1), expected `end` to conclude `if`
```

## Para seguir

- [Documentación y opciones de StyLua](https://github.com/JohnnyMorganz/StyLua#readme)
