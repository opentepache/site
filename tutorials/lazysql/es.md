---
title: Explora y edita bases de datos en la terminal con lazysql
description: Recorre tablas, filtra y ordena filas, ejecuta SQL, revisa los cambios antes de guardarlos y exporta a CSV, con un ejemplo en SQLite.
packages: [lazysql]
tested: {lazysql: 0.7.0}
updated: 2026-12-28
---
lazysql es un programa de pantalla completa para trabajar con bases de datos desde la terminal: ves la lista de tablas a la izquierda y las filas a la derecha, y te mueves con el teclado. Se conecta a PostgreSQL, MySQL, SQLite, SQL Server y ClickHouse. Esta guía usa SQLite, donde toda la base es un archivo, así que no necesitas un servidor ni una cuenta.

Sobre las conexiones hacia fuera: lazysql pregunta a GitHub una vez al día si hay una versión nueva; define `LAZYSQL_NO_UPDATE_CHECK=1` para evitarlo. Sus compilaciones oficiales además pueden enviar conteos anónimos de uso, pero este paquete se compila desde el código fuente sin una dirección a la cual enviarlos. Actualízalo con APT, no con la tecla `F10`.

## Crea una base de práctica

Para crear el ejemplo necesitas el programa `sqlite3`. Instálalo con APT; hace falta `sudo` porque se instala software del sistema:

```sh
sudo apt-get install -y sqlite3
mkdir -p ~/lazysql-demo
cd ~/lazysql-demo
sqlite3 shop.db <<'EOF'
CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT, city TEXT);
CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER REFERENCES customers(id), total REAL, status TEXT);
INSERT INTO customers VALUES (1,'Ana Torres','Oaxaca'), (2,'Luis Pérez','Puebla');
INSERT INTO orders VALUES (1,1,250,'paid'), (2,2,80.5,'pending'), (3,1,42,'paid');
EOF
sqlite3 shop.db 'SELECT * FROM orders'
lazysql -version
```

```text
1|1|250.0|paid
2|2|80.5|pending
3|1|42.0|paid
LazySQL version:  0.7.0
```

## Abre la base y recórrela

```sh norun
lazysql shop.db
```

| Tecla | Qué hace |
| --- | --- |
| Enter | Abre la base o la tabla donde está el cursor |
| j y k | Baja y sube |
| H y L | Va a la lista de tablas o vuelve a las filas |
| 1 a 5 | Muestra registros, columnas, restricciones, llaves foráneas o índices |
| ? | Muestra la ayuda |
| q | Sale, después de preguntar |

Pulsa `Enter` sobre `shop_db`, baja hasta `orders` y pulsa `Enter` otra vez.

## Filtra y ordena las filas

Con la tabla abierta, pulsa `/`, escribe una condición como la pondrías después de `WHERE` en SQL, por ejemplo `total > 50`, y pulsa `Enter`. Quedan dos de los tres pedidos.

Para quitar el filtro, pulsa `/`, borra el texto con `Ctrl + u` y pulsa `Esc` hasta que vuelvan todas las filas; puede requerir dos veces.

Para ordenar, muévete a una columna con `w` (siguiente) o `b` (anterior) y pulsa `K` para orden ascendente o `J` para descendente. Son letras mayúsculas.

## Cambia datos, revisándolos antes

Los cambios que haces en la tabla no se escriben enseguida:

1. Colócate en una celda y pulsa `c`. La celda se abre con su texto actual: bórralo con `Ctrl + u`, escribe el valor nuevo y pulsa `Enter`.
2. Para borrar una fila, colócate en ella y pulsa `d`. Por ahora solo queda marcada.
3. Pulsa `Ctrl + s`. lazysql muestra las sentencias SQL que va a ejecutar.
4. Pulsa `Ctrl + s` de nuevo y responde `Yes` para aplicarlas.

Para agregar una fila, pulsa `o`. Aparece llena de `DEFAULT`, con la primera celda abierta. Borra y rellena cada celda como antes; `Tab` pasa a la siguiente y `Enter` termina. Una celda que dejes en `DEFAULT` recibe el valor que asigne la base, que en `id` es el número siguiente. Rellena al menos una, porque SQLite rechaza una fila que solo tenga `DEFAULT`.

En la ventana de revisión, `q` la cierra sin aplicar nada y `d` quita una sentencia de la lista. Lee las sentencias antes de aceptar: en una base real no hay forma de deshacer. Comprueba el resultado fuera de lazysql:

```sh
sqlite3 shop.db 'SELECT * FROM orders'
```

Para mirar sin riesgo de cambiar algo, abre la base en modo de solo lectura. lazysql rechaza entonces las ediciones y las sentencias que escriben. Las opciones van antes del nombre del archivo:

```sh norun
lazysql -read-only shop.db
```

## Escribe tus propias consultas

Pulsa `Ctrl + e` para abrir el editor, escribe la consulta y pulsa `Ctrl + r`. Por ejemplo:

```text
SELECT c.name, SUM(o.total) AS spent FROM orders o
JOIN customers c ON c.id = o.customer_id GROUP BY c.name
```

El resultado aparece abajo. Con `/` vuelves al editor. Ten presente que aquí no hay revisión previa: un `UPDATE` o un `DELETE` se ejecuta en cuanto pulsas `Ctrl + r`.

Para guardar filas en CSV, pulsa `E` sobre una tabla o un resultado. El archivo va a tu carpeta personal, salvo que cambies la ruta. Llega con `Tab` a uno de los botones de exportación y pulsa `Enter`.

## Guarda una conexión

Para no escribir la dirección cada vez, anota tus bases en un archivo de configuración. Este es uno aparte, para practicar:

```sh
cat > ~/lazysql-demo/config.toml <<EOF
[[database]]
Name = "shop"
Provider = "sqlite3"
URL = "file:$HOME/lazysql-demo/shop.db"
EOF
```

```sh norun
lazysql -config ~/lazysql-demo/config.toml
```

Elige `shop` y pulsa `Enter`. El archivo permanente es `~/.config/lazysql/config.toml`. Para un servidor, la dirección tiene la forma `postgres://user@db.example.com/shop`. No escribas contraseñas en el archivo: pon `${env:DB_PASSWORD}` donde va la contraseña y define esa variable en tu shell.

## Problemas comunes

**La base se abre sin ninguna tabla.** Revisa el nombre del archivo. Si no existe, lazysql crea una base vacía con ese nombre en lugar de avisarte; borra ese archivo y abre el correcto.

**`no such column` al filtrar.** El filtro nombra una columna de otra tabla. Revisa los nombres con la tecla `2`.

**`No clipboard utilities available` al pulsar `y`.** Para copiar una celda, lazysql usa otro programa. En una sesión gráfica, instala con APT `wl-clipboard` si usas Wayland, o `xclip` si usas X11.

**No aparece una tabla que acabas de crear.** Ve a la lista de tablas y pulsa `R` para recargarla. La lista se cierra; pulsa `Enter` sobre la base para abrirla otra vez.

## Para seguir

- [Documentación de lazysql](https://github.com/jorgerojas26/lazysql#readme), en inglés, con las direcciones de conexión y todas las teclas.
- [Documentación de SQLite](https://www.sqlite.org/lang.html), en inglés, para aprender el lenguaje de consultas.
