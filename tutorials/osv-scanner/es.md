---
title: Revisa vulnerabilidades en tus dependencias con osv-scanner
description: Compara las dependencias de tu proyecto con la base OSV.dev, lee los hallazgos, actualiza un lockfile y aparta lo que no te afecta.
packages: [osv-scanner]
tested: {osv-scanner: 2.8.1}
updated: 2026-12-28
---
Casi todos los proyectos usan código de otras personas, y algunas de esas versiones tienen fallas de seguridad conocidas. osv-scanner lee los archivos donde figuran tus dependencias y pregunta a la base de datos OSV.dev cuáles están afectadas. Esta guía es para quien programa y quiere esa respuesta desde la terminal o en una tarea de CI.

Antes de empezar: por omisión, los nombres y las versiones de tus dependencias salen de tu equipo. Van a OSV.dev y, para calcular las dependencias indirectas y las licencias, a deps.dev. Si eso no te sirve, empieza por la sección sin conexión de más abajo. Necesitas red y ninguna cuenta.

## Prepara un proyecto de ejemplo

Los dos archivos de abajo piden versiones viejas a propósito: uno es de Python y otro de JavaScript. No necesitas Python ni npm.

```sh
mkdir -p ~/osv-demo/api ~/osv-demo/web && cd ~/osv-demo
printf 'requests==2.31.0\njinja2==3.1.2\n' > api/requirements.txt
cat > web/package-lock.json <<'EOF'
{
  "name": "demo-web",
  "version": "1.0.0",
  "lockfileVersion": 3,
  "requires": true,
  "packages": {
    "": {
      "name": "demo-web",
      "version": "1.0.0",
      "dependencies": { "lodash": "^4.17.15", "minimist": "^1.2.0" }
    },
    "node_modules/lodash": { "version": "4.17.15" },
    "node_modules/minimist": { "version": "1.2.0" }
  }
}
EOF
```

## Revisa un proyecto

`scan source` busca archivos de dependencias en una carpeta, y `--recursive` incluye las subcarpetas. `--verbosity error` oculta los mensajes de avance.

```sh
osv-scanner scan source --recursive --verbosity error .
```

```text
Total 4 packages affected by 15 known vulnerabilities (1 Critical, 5 High, 9 Medium, 0 Low, 0 Unknown) from 2 ecosystems.
15 vulnerabilities can be fixed.
…
| OSV URL                             | CVSS | ECOSYSTEM | PACKAGE  | VERSION | FIXED VERSION | SOURCE                |
…
| https://osv.dev/PYSEC-2026-1472     | 8.8  | PyPI      | jinja2   | 3.1.2   | 3.1.5         | api/requirements.txt  |
| https://osv.dev/GHSA-gmj6-6f8f-6699 |      |           |          |         |               |                       |
…
| https://osv.dev/GHSA-xvch-5gv4-984h | 9.8  | npm       | minimist | 1.2.0   | 1.2.6         | web/package-lock.json |
…
```

Cada fila es una falla. `CVSS` puntúa la gravedad de 0 a 10 y `FIXED VERSION` es la primera versión que ya no la tiene. Abre el enlace para leer los detalles. La base cambia a diario, así que tus números no serán iguales a estos.

La orden termina con estado 1 cuando encuentra vulnerabilidades, por lo que una tarea de CI falla sin más ajustes.

## Lee en qué consiste cada falla

`--lockfile` revisa un solo archivo, y `--format vertical` agrupa los hallazgos por paquete con un título para cada uno:

```sh
osv-scanner scan source --lockfile web/package-lock.json --format vertical --verbosity error
```

```text
…
  minimist@1.2.0 has the following known vulnerabilities:
    GHSA-vh95-rmgr-6w4m: Prototype Pollution in minimist
      Severity: '5.6'; Minimal Fix Version: '1.2.3';
    GHSA-xvch-5gv4-984h: Prototype Pollution in minimist
      Severity: '9.8'; Minimal Fix Version: '1.2.6';

  7 known vulnerabilities found in lockfile:/home/ana/osv-demo/web/package-lock.json
```

Si lo va a leer otro programa, usa `--format json` con `--output-file report.json`.

## Actualiza un lockfile de JavaScript

La orden `fix` propone y aplica actualizaciones. Solo cubre algunos ecosistemas, entre ellos los lockfiles de npm. Reescribe el archivo, así que guarda una copia o haz un commit antes. El proyecto advierte que puede ser riesgosa con código no confiable: úsala en proyectos en los que confíes. `--strategy=in-place` cambia las versiones fijadas sin tocar lo que tu proyecto declara.

```sh
cp web/package-lock.json package-lock.backup
osv-scanner fix --strategy=in-place --lockfile web/package-lock.json
diff package-lock.backup web/package-lock.json
```

```text
…
Can fix 7/7 matching vulnerabilities by changing 2 dependencies
UPGRADED-PACKAGE: lodash,4.17.15,4.18.1
UPGRADED-PACKAGE: minimist,1.2.0,1.2.8
…
REMAINING-VULNS: 0
UNFIXABLE-VULNS: 0
…
<     "node_modules/lodash": { "version": "4.17.15" },
<     "node_modules/minimist": { "version": "1.2.0" }
---
>     "node_modules/lodash": {"version": "4.18.1"},
>     "node_modules/minimist": {"version": "1.2.8"}
```

Después reinstala con tu gestor de paquetes y corre tus pruebas, porque una versión nueva puede comportarse distinto. En el archivo de Python, cambia las versiones a mano.

## Aparta un hallazgo

A veces la falla está en una parte que no usas. Anótala en un archivo `osv-scanner.toml` junto al archivo de dependencias, con el motivo y, de preferencia, una fecha a partir de la cual vuelva a aparecer:

```sh
cat > api/osv-scanner.toml <<'EOF'
[[IgnoredVulns]]
id = "PYSEC-2026-1471"
effectiveUntil = 2027-03-31
reason = "The app does not use the affected filter"
EOF
osv-scanner scan source --lockfile api/requirements.txt
```

```text
…
PYSEC-2026-1471 and 2 aliases have been filtered out because: The app does not use the affected filter
Filtered 2 vulnerabilities from output

Total 2 packages affected by 7 known vulnerabilities (0 Critical, 2 High, 5 Medium, 0 Low, 0 Unknown) from 1 ecosystem.
…
```

Al ignorar un identificador también se ocultan sus alias, los otros nombres de la misma falla.

## Comprueba las licencias

`--licenses` recibe la lista de licencias que aceptas, escritas como en SPDX, sus nombres cortos estándar. El informe marca toda dependencia que quede fuera, también las indirectas:

```sh
osv-scanner scan source --recursive --verbosity error --licenses="MIT,Apache-2.0" .
```

```text
…
| LICENSE VIOLATION | ECOSYSTEM | PACKAGE    | VERSION    | SOURCE               |
…
| BSD-3-Clause      | PyPI      | jinja2     | 3.1.2      | api/requirements.txt |
| MPL-2.0           | PyPI      | certifi    | 2026.11.20 | api/requirements.txt |
…
```

## Revisa sin enviar tu lista

Con `--offline`, osv-scanner no envía nada de tu proyecto. La primera vez agrega `--download-offline-databases`: descarga las bases de tus ecosistemas y las compara con tus archivos en tu equipo. La descarga es grande, unos 270 MB para los dos de este ejemplo. Después basta con `--offline`, que trabaja sin red. Si falta una base, verás un error y un total de 0 vulnerabilidades: no lo tomes como un resultado limpio.

```sh
osv-scanner scan source --offline --download-offline-databases --recursive --verbosity error . > first-offline.txt
osv-scanner scan source --offline --recursive --verbosity error . > offline.txt
grep '^Total' offline.txt
```

```text
Total 2 packages affected by 7 known vulnerabilities (0 Critical, 2 High, 5 Medium, 0 Low, 0 Unknown) from 1 ecosystem.
```

Vuelve a descargar cada cierto tiempo, o se te escaparán las fallas nuevas. Sin conexión no se calculan las dependencias indirectas de `requirements.txt`.

## Problemas comunes

**Termina con estado 128.** No encontró ningún archivo de dependencias. Revisa la carpeta y agrega `--recursive` si los archivos están más adentro.

```sh
mkdir empty
osv-scanner scan source empty
```

```text
…
No package sources found, --help for usage information.
```

**No revisa un archivo que git ignora.** Por omisión, osv-scanner salta lo que excluye `.gitignore`. Con `--no-ignore` lo incluye.

**La entrada de `osv-scanner.toml` no surte efecto.** Se aplica a los archivos de dependencias de su misma carpeta. Para usar un solo archivo en todo el proyecto, indícalo con `--config`.

## Para seguir

- [Documentación de osv-scanner](https://google.github.io/osv-scanner/), con los archivos admitidos y la revisión de imágenes de contenedor.
- [OSV.dev](https://osv.dev/), para buscar en la base de datos.
