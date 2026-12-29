---
title: Build a small static website with Hugo
description: Create a Hugo project, write your own templates and a first page in Markdown, preview it in the browser and generate the files to publish.
packages: [hugo]
tested: {hugo: 0.173.1}
updated: 2026-12-28
---
A static website is a set of HTML files that any web server can deliver, with no database behind it. Hugo builds those files from pages written in Markdown, a plain text format, and from templates that define how they look.

This guide is for someone who has just installed Hugo and wants to understand how the pieces fit. Instead of downloading a ready-made theme, you write four small templates of your own.

## Create the project

`hugo new project` creates the folders. The second part of the block replaces the configuration file with one for this example:

```sh
mkdir -p ~/hugo-demo && cd ~/hugo-demo
hugo new project notes
cd notes
cat > hugo.toml <<'EOF'
baseURL = 'https://example.com/'
locale = 'en-US'
title = 'Field notes'
disableKinds = ['taxonomy', 'term']
EOF
```

`baseURL` is the address where the site will be published; change it for yours. `title` is the name of the site. `disableKinds` turns off the tag and category pages, which this example does not use. Your texts go in `content`, the templates in `layouts` and files that are copied as they are, such as images, in `static`.

## Add the templates

Without templates Hugo has nothing to draw pages with. `baseof.html` is the frame shared by every page, and the other files fill its `main` block: `home.html` for the front page, `page.html` for a text and `section.html` for a folder of texts.

```sh
cat > layouts/baseof.html <<'EOF'
<!doctype html>
<html lang="{{ site.Language.Locale }}">
<head>
  <meta charset="utf-8">
  <title>{{ .Title }}</title>
</head>
<body>
  <p><a href="{{ site.Home.RelPermalink }}">{{ site.Title }}</a></p>
  {{ block "main" . }}{{ end }}
</body>
</html>
EOF
cat > layouts/home.html <<'EOF'
{{ define "main" }}
  <ul>
  {{ range site.RegularPages }}
    <li><a href="{{ .RelPermalink }}">{{ .Title }}</a></li>
  {{ end }}
  </ul>
{{ end }}
EOF
cat > layouts/page.html <<'EOF'
{{ define "main" }}
  <h1>{{ .Title }}</h1>
  {{ .Content }}
{{ end }}
EOF
cp layouts/home.html layouts/section.html
```

What goes between double braces is replaced when the site is built. `.Title` and `.Content` belong to the current page, and `range` repeats a block for each page of the site.

## Write your first page

`hugo new content` creates the file with a header, called front matter, that holds the date, the title taken from the file name and `draft = true`. Below it you write in Markdown:

```sh
hugo new content content/posts/first-post.md
echo 'I planted **tomatoes** today.' >> content/posts/first-post.md
hugo list drafts | cut -d , -f 1,7
```

```text
path,draft
content/posts/first-post.md,true
```

`hugo list drafts` lists the pages still marked as drafts; `cut` keeps only the file and the draft column. A draft is not published.

## Preview while you write

`hugo server` builds the site, serves it on port 1313 and builds it again when a file changes. `-D` includes drafts. Here it runs in the background so that the same terminal can ask it for the page:

```sh
hugo server -D > server.log 2>&1 &
sleep 2
curl -s http://localhost:1313/posts/first-post/ | grep -E '<h1>|<strong>'
```

```text
  <h1>First Post</h1>
  <p>I planted <strong>tomatoes</strong> today.</p>
```

Open `http://localhost:1313/` in your browser to see it; the page reloads by itself after each change. In everyday use you run `hugo server -D` in its own terminal and stop it with Ctrl+C. This checks that a change arrives, and then stops the server:

```sh
echo 'They are doing well.' >> content/posts/first-post.md
sleep 1
curl -s http://localhost:1313/posts/first-post/ | grep -A 1 '<strong>'
kill %1
```

```text
  <p>I planted <strong>tomatoes</strong> today.
They are doing well.</p>
```

## Generate the site to publish

When the text is ready, change `draft` to `false` and run `hugo`. The files are written to `public`. `--minify` removes spare spaces and `--quiet` leaves only warnings and errors.

`hugo server -D` also writes to `public`, drafts included. `--cleanDestinationDir` deletes from that folder whatever does not belong to the finished site, so do not keep files of your own there.

```sh
sed -i 's/^draft = true/draft = false/' content/posts/first-post.md
hugo --minify --cleanDestinationDir --quiet
find public -name '*.html' | sort
```

```text
public/index.html
public/posts/first-post/index.html
public/posts/index.html
```

To publish, copy the contents of `public` to your web server or static hosting service.

## Common problems

**A page does not appear.** It is usually still a draft, or its date is in the future. `hugo list drafts` shows the first case and `hugo list future` the second:

```sh
hugo new content content/posts/later.md
sed -i 's/^draft = true/draft = false/; s/^date = .*/date = 2099-01-01T10:00:00Z/' content/posts/later.md
hugo list future | cut -d , -f 1,4
```

```text
path,date
content/posts/later.md,2099-01-01T10:00:00Z
```

Correct the date, or add `-F` to include future pages.

**A deleted page is still online.** Hugo does not empty `public` by itself. The same goes for a draft that you previewed. Build with `--cleanDestinationDir` and copy the folder again, removing old files on the server too.

**Hugo warns that it found no layout file.** A template is missing for that kind of page. Check that the files are in `layouts` and that you run `hugo` inside the project folder.

## Next steps

- [Hugo documentation](https://gohugo.io/documentation/), with templates, content and deployment.
- [Hugo themes](https://themes.gohugo.io/), ready-made designs; each one explains how to install it.
