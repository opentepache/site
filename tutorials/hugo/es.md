---
title: Crea un sitio web estático pequeño con Hugo
description: Crea un proyecto de Hugo, escribe tus plantillas y una primera página en Markdown, revísala en el navegador y genera los archivos a publicar.
packages: [hugo]
tested: {hugo: 0.173.1}
updated: 2026-12-28
---
Un sitio estático es un conjunto de archivos HTML que cualquier servidor web puede entregar, sin base de datos detrás. Hugo los genera a partir de páginas escritas en Markdown, un formato de texto plano, y de plantillas que definen cómo se ven.

Esta guía es para quien acaba de instalar Hugo y quiere entender cómo encajan las piezas. En lugar de descargar un tema hecho, escribes cuatro plantillas pequeñas propias.

## Crea el proyecto

`hugo new project` crea las carpetas. La segunda parte del bloque reemplaza el archivo de configuración por uno para este ejemplo:

```sh
mkdir -p ~/hugo-demo && cd ~/hugo-demo
hugo new project notas
cd notas
cat > hugo.toml <<'EOF'
baseURL = 'https://example.com/'
locale = 'es-MX'
title = 'Notas de campo'
disableKinds = ['taxonomy', 'term']
EOF
```

`baseURL` es la dirección donde se publicará el sitio; cámbiala por la tuya. `title` es el nombre del sitio. `disableKinds` desactiva las páginas de etiquetas y categorías, que este ejemplo no usa. Los textos van en `content`, las plantillas en `layouts` y los archivos que se copian tal cual, como las imágenes, en `static`.

## Agrega las plantillas

Sin plantillas Hugo no tiene con qué dibujar las páginas. `baseof.html` es el marco común a todas, y los otros archivos llenan su bloque `main`: `home.html` para la portada, `page.html` para un texto y `section.html` para una carpeta de textos.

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

Lo que va entre llaves dobles se sustituye al generar el sitio. `.Title` y `.Content` son de la página actual, y `range` repite un bloque por cada página del sitio.

## Escribe tu primera página

`hugo new content` crea el archivo con un encabezado, llamado front matter, que guarda la fecha, el título tomado del nombre del archivo y `draft = true`. Debajo escribes en Markdown:

```sh
hugo new content content/posts/primera-entrada.md
echo 'Hoy planté **tomates**.' >> content/posts/primera-entrada.md
hugo list drafts | cut -d , -f 1,7
```

```text
path,draft
content/posts/primera-entrada.md,true
```

`hugo list drafts` enumera las páginas que siguen marcadas como borrador; `cut` deja solo el archivo y la columna del borrador. Un borrador no se publica.

## Revisa mientras escribes

`hugo server` genera el sitio, lo sirve en el puerto 1313 y lo vuelve a generar cuando cambia un archivo. `-D` incluye los borradores. Aquí corre en segundo plano para que la misma terminal le pida la página:

```sh
hugo server -D > server.log 2>&1 &
sleep 2
curl -s http://localhost:1313/posts/primera-entrada/ | grep -E '<h1>|<strong>'
```

```text
  <h1>Primera Entrada</h1>
  <p>Hoy planté <strong>tomates</strong>.</p>
```

Abre `http://localhost:1313/` en tu navegador para verlo; la página se recarga sola después de cada cambio. En el uso diario ejecutas `hugo server -D` en su propia terminal y lo detienes con Ctrl+C. Esto comprueba que un cambio llega y después detiene el servidor:

```sh
echo 'Van creciendo bien.' >> content/posts/primera-entrada.md
sleep 1
curl -s http://localhost:1313/posts/primera-entrada/ | grep -A 1 '<strong>'
kill %1
```

```text
  <p>Hoy planté <strong>tomates</strong>.
Van creciendo bien.</p>
```

## Genera el sitio para publicar

Cuando el texto esté listo, cambia `draft` a `false` y ejecuta `hugo`. Los archivos quedan en `public`. `--minify` quita los espacios sobrantes y `--quiet` deja solo avisos y errores.

`hugo server -D` también escribe en `public`, borradores incluidos. `--cleanDestinationDir` borra de esa carpeta lo que no forma parte del sitio terminado, así que no guardes ahí archivos propios.

```sh
sed -i 's/^draft = true/draft = false/' content/posts/primera-entrada.md
hugo --minify --cleanDestinationDir --quiet
find public -name '*.html' | sort
```

```text
public/index.html
public/posts/index.html
public/posts/primera-entrada/index.html
```

Para publicar, copia el contenido de `public` a tu servidor web o a un servicio de alojamiento estático.

## Problemas comunes

**Una página no aparece.** Lo habitual es que siga en borrador o que su fecha esté en el futuro. `hugo list drafts` muestra el primer caso y `hugo list future` el segundo:

```sh
hugo new content content/posts/despues.md
sed -i 's/^draft = true/draft = false/; s/^date = .*/date = 2099-01-01T10:00:00Z/' content/posts/despues.md
hugo list future | cut -d , -f 1,4
```

```text
path,date
content/posts/despues.md,2099-01-01T10:00:00Z
```

Corrige la fecha, o agrega `-F` para incluir las páginas futuras.

**Una página borrada sigue publicada.** Hugo no vacía `public` por su cuenta. Lo mismo pasa con un borrador que viste en la vista previa. Genera con `--cleanDestinationDir` y vuelve a copiar la carpeta, quitando también los archivos viejos del servidor.

**Hugo avisa que no encontró un archivo de plantilla (layout).** Falta la plantilla para ese tipo de página. Comprueba que los archivos están en `layouts` y que ejecutas `hugo` dentro de la carpeta del proyecto.

## Para seguir

- [Documentación de Hugo](https://gohugo.io/documentation/), en inglés, sobre plantillas, contenido y publicación.
- [Temas de Hugo](https://themes.gohugo.io/), diseños ya hechos; cada uno explica cómo instalarlo.
