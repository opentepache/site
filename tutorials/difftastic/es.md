---
title: Compara código por su estructura con difftastic
description: Mira qué cambió de verdad entre dos archivos o commits, sin el ruido del formato, y usa difftastic desde Git al revisar tu trabajo.
packages: [difftastic]
tested: {difftastic: 0.72.0}
updated: 2026-12-28
---
Una comparación corriente va línea por línea. Si cambias la sangría o partes una línea larga, informa de muchas diferencias aunque el programa diga lo mismo. difftastic lee cada archivo según su lenguaje y marca solo las partes cuyo significado cambió. La orden que instala se llama `difft`.

Esta guía es para quien revisa código o configuración antes de guardarlo en un commit. difftastic sirve para leer cambios: su salida no es un parche, así que no se puede aplicar a otros archivos.

## Prepara dos versiones

Crea una carpeta con dos versiones de una función pequeña en Python. La segunda agrega un impuesto y descarta los precios negativos:

```sh
mkdir -p ~/difft-demo && cd ~/difft-demo
cat > antes.py <<'EOF'
def total(precios):
    suma = 0
    for precio in precios:
        suma += precio
    return suma
EOF
cat > despues.py <<'EOF'
def total(precios, iva=0.16):
    suma = 0
    for precio in precios:
        if precio > 0:
            suma += precio
    return suma * (1 + iva)
EOF
```

## Compara dos archivos

Empieza con `diff`, la herramienta de siempre:

```sh
diff antes.py despues.py
```

```text
1c1
< def total(precios):
---
> def total(precios, iva=0.16):
4,5c4,6
<         suma += precio
<     return suma
---
>         if precio > 0:
>             suma += precio
>     return suma * (1 + iva)
```

Ahora pasa los mismos archivos a `difft`, primero el antiguo:

```sh
difft antes.py despues.py
```

```text
despues.py --- Python
1 1 def total(precios, iva=0.16):
2 2     suma = 0
3 3     for precio in precios:
. 4         if precio > 0:
4 5             suma += precio
5 6     return suma * (1 + iva)
```

Los dos números de la izquierda son la línea en la versión antigua y en la nueva; un punto indica que esa línea no tiene pareja. `diff` da por reescrito el cuerpo entero del bucle, mientras que difftastic muestra que `suma += precio` es la misma línea, ahora dentro de un `if`. En una terminal, además, las partes cambiadas aparecen en color.

## Descarta los cambios de formato

Estos dos archivos JSON contienen los mismos datos escritos de forma distinta:

```sh
echo '{"name": "demo", "ports": [8080, 8443], "debug": false}' > one.json
cat > two.json <<'EOF'
{
  "name": "demo",
  "ports": [
    8080,
    8443
  ],
  "debug": false
}
EOF
difft one.json two.json
```

```text
two.json --- JSON
No syntactic changes.
```

En un script, `--check-only` responde solo si algo cambió, sin calcular el detalle, y `--exit-code` convierte la respuesta en el estado de salida: 0 si no hay cambios y 1 si los hay.

```sh
difft --check-only --exit-code one.json two.json; echo $?
difft --check-only --exit-code antes.py despues.py; echo $?
```

```text
two.json --- JSON
No syntactic changes.

0
despues.py --- Python
Has syntactic changes.

1
```

Los comentarios cuentan como cambios. Con `--ignore-comments` quedan fuera:

```sh
printf 'def a():\n    # redondea hacia abajo\n    return 1\n' > c1.py
printf 'def a():\n    # redondea hacia arriba\n    return 1\n' > c2.py
difft --ignore-comments c1.py c2.py
```

```text
c2.py --- Python
No syntactic changes.
```

## Revisa tu trabajo en Git

Git puede encargar la comparación a otro programa con el ajuste `diff.external`. La opción `-c` lo aplica a una sola orden, de modo que tu configuración queda igual:

```sh
git init -q -b main repo && cd repo
git config user.name "Ana"
git config user.email "ana@example.com"
cp ../antes.py shop.py
git add shop.py && git commit -qm "Agrega total"
cp ../despues.py shop.py
git -c diff.external=difft diff
```

```text
shop.py --- Python
1 1 def total(precios, iva=0.16):
2 2     suma = 0
3 3     for precio in precios:
. 4         if precio > 0:
4 5             suma += precio
5 6     return suma * (1 + iva)
```

Para leer commits anteriores de la misma manera, `log` necesita además `--ext-diff`, que autoriza el programa externo. Aquí `-p` muestra los cambios, `-1` limita la salida al último commit y `--format=%s` imprime solo su mensaje:

```sh
git commit -qam "Agrega el impuesto"
git -c diff.external=difft log -p -1 --ext-diff --format=%s
```

```text
Agrega el impuesto

shop.py --- Python
1 1 def total(precios, iva=0.16):
2 2     suma = 0
3 3     for precio in precios:
. 4         if precio > 0:
4 5             suma += precio
5 6     return suma * (1 + iva)
```

Si lo usas a menudo, guarda un alias. Este vale solo para el repositorio actual; agrega `--global` después de `config` para tenerlo en todos. Así, `git dft HEAD~1` muestra qué cambió desde el commit anterior.

```sh
git config alias.dft '!git -c diff.external=difft diff'
git dft HEAD~1
```

## Cambia la presentación

De forma predeterminada, difftastic usa dos columnas cuando hay cambios en ambos lados. `--display=inline` lo pone todo en una columna, que se lee mejor en terminales estrechas:

```sh
cd ..
difft --display=inline c1.py c2.py
```

```text
c2.py --- Python
1    def a():
2        # redondea hacia abajo
   2     # redondea hacia arriba
   3     return 1
```

`--context` fija cuántas líneas sin cambios aparecen alrededor de cada cambio. Para mantener una preferencia durante toda la sesión, usa la variable de entorno correspondiente, por ejemplo `export DFT_DISPLAY=inline`.

También sabe leer un archivo con conflictos de fusión sin resolver. Si recibe solo ese archivo, compara los dos lados:

```sh
cat > conflict.py <<'EOF'
def greet(name):
<<<<<<< ours
    return "hola " + name
=======
    return f"hola, {name}"
>>>>>>> theirs
EOF
difft conflict.py
```

Debajo del encabezado, una nota nombra los dos lados: aquí `ours` aparece como la versión antigua y `theirs` como la nueva.

## Problemas comunes

**Un archivo se compara como texto plano.** El encabezado dice `Text` cuando difftastic no reconoce la extensión. Indica el lenguaje con `--override`, que recibe un patrón y un nombre:

```sh
echo 'x = 1' > s1.conf
echo 'x  =  2' > s2.conf
difft --override='*.conf:toml' s1.conf s2.conf
```

El encabezado dice ahora `TOML`. `difft --list-languages` imprime los nombres disponibles.

**Un parche guardado con `git diff` no se puede aplicar.** Si dejaste `diff.external` fijo, `git diff` escribe la vista de difftastic y no un parche. Agrega `--no-ext-diff` para obtener el formato normal.

**Los colores desaparecen al enviar la salida a otro programa.** Por omisión solo se usan al escribir en la terminal. Fuérzalos con `--color=always` y lee el resultado con `less -R`, que muestra los colores.

## Para seguir

- [Manual de difftastic](https://difftastic.wilfred.me.uk/), en inglés, con los ajustes para Git y Mercurial y la lista de lenguajes.
- [Código fuente y notas de cada versión](https://github.com/Wilfred/difftastic).
