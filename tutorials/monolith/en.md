---
title: Save a whole web page in one file with monolith
description: Keep a web page as a single HTML file that opens without a connection, with its styles and images inside, and choose what to leave out.
packages: [monolith]
tested: {monolith: 2.12.0}
updated: 2026-12-28
---
A page saved from the browser is often a file plus a folder of loose pieces, and a bookmark stops working when the page changes or disappears. monolith downloads a page and puts its styles, images and scripts inside one HTML file, which you can keep, send or read without a connection.

This guide is for anyone who archives documentation, articles or receipts. The examples use a small page you create yourself, plus the reserved address `example.com` for the steps that need the network.

## Create a practice page

A page with a stylesheet, an image, a script and a link:

```sh
mkdir -p ~/monolith-demo/site && cd ~/monolith-demo
cat > site/index.html <<'EOF'
<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Trail notes</title><link rel="stylesheet" href="style.css"></head>
<body>
<h1>Trail notes</h1>
<img src="map.svg" alt="Map">
<p><a href="gear.html">Gear list</a></p>
<script src="app.js"></script>
</body>
</html>
EOF
echo 'h1 { color: darkgreen; }' > site/style.css
echo '<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40"><circle cx="20" cy="20" r="18"/></svg>' > site/map.svg
echo 'console.log("hello");' > site/app.js
```

## Save it as one file

Give monolith the page and, with `-o`, the name of the result. It replaces a file with that name without asking. The first lines of the output are the resources it reads:

```sh
monolith site/index.html -o trip.html
grep -o 'data:[a-z/+-]*' trip.html
```

```text
file:///home/ana/monolith-demo/site/index.html
file:///home/ana/monolith-demo/site/style.css
file:///home/ana/monolith-demo/site/map.svg
file:///home/ana/monolith-demo/site/app.js
data:text/css
data:image/svg+xml
```

The `data:` entries are the stylesheet and the image, now written inside the file. Open `trip.html` in your browser. Links to other pages are not followed: the link to the gear list still points to the original location.

## Save a page from the web

The same works with an address. `-q` hides both the list of resources and the error messages; `date +%F` puts the current date in the name, so that each copy stays:

```sh
monolith -q https://example.com -o "example-$(date +%F).html"
grep -o 'Saved from [^ ]*' example-*.html
```

```text
Saved from https://example.com/
```

monolith notes at the top of the file where the page came from and when.

## Leave out what you do not need

`-j` removes JavaScript and `-i` removes images. `grep -c` counts the lines that contain the script in each copy:

```sh
monolith -q -j -i site/index.html -o text-only.html
grep -c 'console.log' trip.html text-only.html
```

```text
trip.html:1
text-only.html:0
```

There are similar options for styles (`-c`), fonts (`-F`), frames (`-f`), audio (`-a`) and video (`-v`). Removing what you do not need gives a smaller file.

## Stop the copy from going online

A saved page can still try to load something from the internet when you open it. `-I` (isolate) adds a rule that tells the browser not to. `-M` leaves out the line with the source and date:

```sh
monolith -q -I -M site/index.html -o isolated.html
grep -o 'Content-Security-Policy" content="[^"]*"' isolated.html
```

```text
Content-Security-Policy" content="default-src 'unsafe-eval' 'unsafe-inline' data:;"
```

## Receive the page from another program

With `-` as the target, monolith reads the HTML from standard input. `-b` gives the address that relative paths start from:

```sh
curl -s https://example.com | monolith -q - -b https://example.com/ -o piped.html
ls piped.html
```

```text
piped.html
```

This is useful when another program fetches or produces the page. monolith does not run JavaScript, so a page that builds its content in the browser comes out nearly empty. A headless browser can print the finished HTML and pass it on in this way.

## Common problems

**The output folder does not exist.** Add `-D` to create it:

```sh
monolith site/index.html -o archive/2026/trip.html || echo "status $?"
monolith -q -D site/index.html -o archive/2026/trip.html
ls archive/2026
```

```text
…
Error: cannot write to 'archive/2026/trip.html': directory 'archive/2026' does not exist (use --create-dirs to create it)
status 1
trip.html
```

**An image is missing in the copy.** monolith marks in its list the resources it could not read, such as `(file not found)` or `(404 Not Found)`, and carries on. Read the list, without `-q`, before you delete the original.

**The page needs you to sign in.** monolith does not use your browser session. `-C` reads a cookie file in the Netscape format, usually called `cookies.txt`; keep that file private, because it gives access to your account.

**A site rejects the download or takes too long.** `-u` sets the browser name that is announced and `-t` the number of seconds to wait.

## Next steps

- [monolith 2.12.0 README](https://github.com/Y2Z/monolith/tree/v2.12.0), with every option and ways to combine it with a headless browser.
- `monolith --help` lists the options in one screen.
