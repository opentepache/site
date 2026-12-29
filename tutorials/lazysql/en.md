---
title: Browse and edit databases from the terminal with lazysql
description: Explore tables, filter and sort rows, run SQL, review changes before saving them and export to CSV, using a SQLite example.
packages: [lazysql]
tested: {lazysql: 0.7.0}
updated: 2026-12-28
---
lazysql is a full-screen program to work with databases from the terminal: you see the list of tables on the left and the rows on the right, and you move with the keyboard. It connects to PostgreSQL, MySQL, SQLite, SQL Server and ClickHouse. This guide uses SQLite, where the whole database is one file, so you do not need a server or an account.

About connections to the outside: lazysql asks GitHub once a day whether there is a new version; set `LAZYSQL_NO_UPDATE_CHECK=1` to avoid it. Its official builds can also send anonymous usage counts, but this package is compiled from source without an address to send them to. Update it with APT, not with the `F10` key.

## Create a practice database

You need the `sqlite3` program to create the example. Install it with APT; `sudo` is needed because it installs system software:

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

## Open the database and browse

```sh norun
lazysql shop.db
```

| Key | What it does |
| --- | --- |
| Enter | Opens the database or the table under the cursor |
| j and k | Moves down and up |
| H and L | Goes to the table list, or back to the rows |
| 1 to 5 | Shows records, columns, constraints, foreign keys or indexes |
| ? | Shows help |
| q | Quits, after asking |

Press `Enter` on `shop_db`, move to `orders` and press `Enter` again.

## Filter and sort rows

With the table open, press `/`, type a condition as you would after `WHERE` in SQL, such as `total > 50`, and press `Enter`. Two of the three orders remain.

To remove the filter, press `/`, delete the text with `Ctrl + u` and press `Esc` until all rows come back; it may take two presses.

To sort, move to a column with `w` (next) or `b` (previous), then press `K` for ascending or `J` for descending order. They are capital letters.

## Change data, reviewing it first

Changes made in the table are not written at once:

1. Move to a cell and press `c`. The cell opens with its current text: clear it with `Ctrl + u`, type the new value and press `Enter`.
2. To delete a row, move to it and press `d`. It is only marked for now.
3. Press `Ctrl + s`. lazysql shows the SQL statements it is going to run.
4. Press `Ctrl + s` again and answer `Yes` to apply them.

To add a row, press `o`. It appears full of `DEFAULT`, with the first cell open. Clear and fill each cell as before; `Tab` goes to the next one and `Enter` finishes. A cell left as `DEFAULT` gets the value the database assigns, which for `id` is the next number. Fill in at least one, because SQLite rejects a row made only of `DEFAULT`.

In the review window, `q` closes it without applying anything, and `d` removes one statement from the list. Read the statements before you accept: on a real database there is no undo. Check the result outside lazysql:

```sh
sqlite3 shop.db 'SELECT * FROM orders'
```

To look without any risk of changing something, open the database in read-only mode. lazysql then rejects edits and statements that write. Options go before the file name:

```sh norun
lazysql -read-only shop.db
```

## Write your own queries

Press `Ctrl + e` to open the editor, type the query and press `Ctrl + r`. For example:

```text
SELECT c.name, SUM(o.total) AS spent FROM orders o
JOIN customers c ON c.id = o.customer_id GROUP BY c.name
```

The result appears below. `/` takes you back to the editor. Note that here there is no review step: an `UPDATE` or a `DELETE` runs as soon as you press `Ctrl + r`.

To save rows as CSV, press `E` on a table or a result. The file goes to your home folder unless you change the path. Move with `Tab` to one of the export buttons and press `Enter`.

## Save a connection

So that you do not type the address each time, list your databases in a configuration file. This one is separate, for practice:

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

Pick `shop` and press `Enter`. The permanent file is `~/.config/lazysql/config.toml`. For a server, the address looks like `postgres://user@db.example.com/shop`. Do not write passwords in the file: put `${env:DB_PASSWORD}` where the password goes and define that variable in your shell.

## Common problems

**The database opens without any tables.** Check the file name. If it does not exist, lazysql creates an empty database with that name instead of warning you; delete that file and open the right one.

**`no such column` after filtering.** The filter refers to a column of another table. Check the names with the `2` key.

**`No clipboard utilities available` when you press `y`.** To copy a cell, lazysql uses another program. In a graphical session, install `wl-clipboard` with APT if you use Wayland, or `xclip` if you use X11.

**A table you just created does not appear.** Go to the table list and press `R` to reload it. The list closes; press `Enter` on the database to open it again.

## Next steps

- [lazysql documentation](https://github.com/jorgerojas26/lazysql#readme), with connection addresses and all keys.
- [SQLite documentation](https://www.sqlite.org/lang.html), to learn the query language.
