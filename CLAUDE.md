# opentepache-site

Guía para agentes de código en este repositorio. La constitución de debfactory
(`.specify/memory/constitution.md` en opentepache/debfactory) también rige aquí.

Esta aplicación genera y sube el sitio de OpenTepache a partir de `<data>/site/site.json`. El
diseño está en `specs/011-site-app/` de debfactory: `contracts/site-data.md` es el formato de
entrada, `contracts/cli.md` define las órdenes y los códigos de salida, y `data-model.md` describe
la configuración y el registro de subida. Los tutoriales se definen en `specs/020-tutorials/`;
`contracts/estilo.md` es la guía para escribirlos y revisarlos.

## Comandos

- `just check`: gofmt, `go vet` y `go test ./...`. Debe pasar antes de un PR.
- `just site` y `just site-serve`: vista previa del fixture `testdata/site/site.json`.
- `just bin`: compila `bin/opentepache-site`.

## Mapa del código

- `cmd/opentepache-site/`: la CLI (`publish`, `preview`, `serve`, `tutorials`, `version`).
- `internal/model`: tipos de `site.json` (`schema: 1`), lectura estricta y la generación vigente
  (`gen-N.json`).
- `internal/render`: páginas, SEO, traducciones, plantillas y recursos.
- `tutorials/<id>/{en,es}.md`: los textos, incluidos en el binario. `internal/tutorial` los lee, los
  valida y los convierte en HTML.
- `internal/upload`: subida por fases con rclone, registro de subida y borrado diferido.
- `internal/lock`, `internal/config`, `internal/version`: bloqueo de `<data>/lock`,
  configuración de la PC y versión del binario.

## Reglas

- La aplicación nunca genera, sube ni borra rutas del repositorio APT: `dists/`, `pool/` y las
  rutas de `files` en `gen-N.json`. Tampoco borra los archivos protegidos (iconos, `robots.txt`
  y la lista `keep`).
- No usa tokens de GitHub ni la llave de firma.
- Un cambio incompatible de `site.json` sube `schema`. Primero sale una versión de esta
  aplicación que acepte el `schema` nuevo y el viejo; después, debfactory.

## Convenciones

- Código, comentarios, docs y mensajes de commit en español. Las palabras de RFC 2119 (MUST,
  SHOULD, MAY) se quedan en inglés.
- Commits como `área: qué cambia (#PR)`, con un cuerpo que explique el porqué. Sin
  `Co-Authored-By`, sin enlaces de sesión ni pies de página generados en commits, PR o issues.
- Las pruebas no llaman a servicios reales: usan `httptest`, rclone con remotos locales y los
  fixtures de `testdata/`.
