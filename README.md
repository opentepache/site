# opentepache-site

Genera y publica el sitio web de [OpenTepache](https://apt.opentepache.org), el repositorio APT
que construye [debfactory](https://github.com/opentepache/debfactory).

El sitio sale de un solo archivo de datos, `site.json`. debfactory lo exporta en la PC de
publicación cada vez que cambia el repositorio, ya verificado contra la generación publicada. Esta
aplicación lo convierte en páginas estáticas, en inglés y en español, y las sube.

Como el sitio vive en su propio repositorio, un cambio de textos, plantillas o estilos se publica
sin un release de debfactory ni un PR en el repositorio de paquetes. El diseño y los contratos
están en [`specs/011-site-app`](https://github.com/opentepache/debfactory/tree/main/specs/011-site-app)
de debfactory.

## Órdenes

```text
opentepache-site publish  [--data DIR] [--dest NAME] [--dry-run] [--config FILE]
opentepache-site preview  --in site.json --out DIR
opentepache-site serve    --dir DIR [--addr 127.0.0.1:8080]
opentepache-site tutorials --in site.json
opentepache-site catalog  --in site.json
opentepache-site version
```

- **`publish`**: la ejecutan el flujo de publicación, un temporizador de la PC o el mantenedor a
  mano. Toma el bloqueo de publicación y comprueba que `site.json` corresponde a la generación
  vigente. Después genera el sitio y lo sube con borrado diferido. Nunca toca las rutas del
  repositorio APT.
- **`preview`** y **`serve`**: generan y sirven el sitio en local, desde cualquier `site.json`.
- **`tutorials`**: compara los tutoriales con las versiones publicadas y lista los que toca revisar.
- **`catalog`**: lista los paquetes sin textos propios y los comprobados con otra versión.

## Textos de los paquetes

Cada paquete tiene su descripción, sus funciones y sus relacionados en `catalog/<paquete>.yaml`, en
inglés y español. Sin ese archivo, su página muestra la descripción del `.deb`. El formato y el tono
están en la [guía de textos](https://github.com/opentepache/debfactory/blob/main/specs/021-package-pages/contracts/catalogo.md).

## Tutoriales

Cada tutorial es una carpeta de `tutorials/` con un archivo por idioma (`en.md` y `es.md`), y sale
en `/tutorials/<id>/` y `/es/tutorials/<id>/`, enlazado con las páginas de sus paquetes. La
estructura, el tono y las comprobaciones están en la
[guía de estilo](https://github.com/opentepache/debfactory/blob/main/specs/020-tutorials/contracts/estilo.md).
Antes de publicar uno, sus órdenes se ejecutan con el paquete publicado en un Debian limpio, y lo
revisa alguien distinto de quien lo escribió. Un archivo que no cumple el formato hace fallar
`just check`.

## Desarrollo

```sh
just check        # gofmt, go vet y go test
just site         # genera el sitio del fixture en dist/site
just site-serve   # y lo sirve en http://127.0.0.1:8080
```

## Releases

Cada tag `vX.Y.Z` publica `opentepache-site-linux-amd64`, compilado de forma reproducible y con
atestación de procedencia. En la PC se instala con `just site-install X.Y.Z` desde debfactory, que
verifica la atestación antes de usarlo:

```sh
gh attestation verify opentepache-site-linux-amd64 --repo opentepache/site \
  --signer-workflow opentepache/site/.github/workflows/release.yml
```

## Licencia

MIT. Ver [LICENSE](LICENSE).
