---
title: Check your dependencies for vulnerabilities with osv-scanner
description: Scan a project's dependencies against the OSV.dev database, read the findings, upgrade a lockfile and set aside what does not apply.
packages: [osv-scanner]
tested: {osv-scanner: 2.8.1}
updated: 2026-12-28
---
Most projects use code written by others, and some of those versions have known security flaws. osv-scanner reads the files that list your dependencies and asks the OSV.dev database which ones are affected. This guide is for developers who want that answer from the terminal or from a CI job.

One thing first: by default the names and versions of your dependencies leave your computer. They go to OSV.dev and, to work out indirect dependencies and licenses, to deps.dev. If that is not acceptable, start with the offline section below. You need a network connection and no account.

## Set up a sample project

The two files below list old versions on purpose: a Python one and a JavaScript one. You do not need Python or npm.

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

## Scan a project

`scan source` looks for dependency files in a folder, and `--recursive` includes its subfolders. `--verbosity error` hides the progress messages.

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

Each row is one flaw. `CVSS` scores severity from 0 to 10 and `FIXED VERSION` is the first version without it. Open the link to read the details. The database changes every day, so your numbers will differ from the ones here.

The command ends with status 1 when it finds vulnerabilities, so a CI job fails on its own.

## Read what each flaw is

`--lockfile` scans one file, and `--format vertical` groups the findings by package with a title for each one:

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

For another program to read, use `--format json` with `--output-file report.json`.

## Upgrade a JavaScript lockfile

The `fix` command suggests and applies upgrades. It supports some ecosystems only, npm lockfiles among them. It rewrites the file, so keep a copy or commit first. Upstream warns that it can be risky on untrusted projects: use it on code you trust. `--strategy=in-place` changes the locked versions without touching what your project declares.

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

Afterwards, reinstall with your package manager and run your tests. A newer version may behave differently. For the Python file, change the versions yourself.

## Set aside a finding

Sometimes a flaw is in a part you do not use. Write it down in an `osv-scanner.toml` file next to the dependency file, with the reason and, ideally, a date after which it shows up again:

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

Ignoring an identifier also hides its aliases, the other names of the same flaw.

## Check the licenses

`--licenses` takes the list of licenses you accept, in SPDX form, their standard short names. The report marks every dependency outside it, including the indirect ones:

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

## Scan without sending your list

`--offline` stops osv-scanner from sending anything about your project. Add `--download-offline-databases` the first time: it downloads the databases for your ecosystems and compares them with your files on your computer. The download is large, around 270 MB for the two here. After that, `--offline` alone works without the network. If a database is missing, you get an error and a total of 0 vulnerabilities: do not take that as a clean result.

```sh
osv-scanner scan source --offline --download-offline-databases --recursive --verbosity error . > first-offline.txt
osv-scanner scan source --offline --recursive --verbosity error . > offline.txt
grep '^Total' offline.txt
```

```text
Total 2 packages affected by 7 known vulnerabilities (0 Critical, 2 High, 5 Medium, 0 Low, 0 Unknown) from 1 ecosystem.
```

Download again from time to time, or new flaws will be missed. Offline, indirect dependencies of `requirements.txt` are not worked out.

## Common problems

**It ends with status 128.** No dependency file was found. Check the folder, and add `--recursive` if the files are deeper.

```sh
mkdir empty
osv-scanner scan source empty
```

```text
…
No package sources found, --help for usage information.
```

**A file ignored by git is not scanned.** By default osv-scanner skips what `.gitignore` excludes. `--no-ignore` includes it.

**The `osv-scanner.toml` entry has no effect.** It applies to the dependency files in its own folder. To use one file for everything, pass it with `--config`.

## Next steps

- [osv-scanner documentation](https://google.github.io/osv-scanner/), with the supported files and container image scanning.
- [OSV.dev](https://osv.dev/), to search the database.
