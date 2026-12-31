---
title: Write your changelog from Git commits with git-cliff
description: Turn commit messages into a changelog, work out the next version number and get release notes, all from the history of your repository.
packages: [git-cliff]
tested: {git-cliff: 2.14.2}
updated: 2026-12-30
---
A changelog tells people what changed between one version and the next. Writing it by hand at release time means reading the whole history again. `git-cliff` builds it from your commit messages and Git tags.

This guide is for you if you publish versions of a project kept in Git. It works best when messages follow the Conventional Commits style: a type, a colon and a short text, such as `feat: add search` for a new feature or `fix: handle empty files` for a bug fix. A tag such as `v0.1.0` marks each version. Everything here runs on your machine, and the command can be written as `git cliff` or `git-cliff`.

## Prepare a repository with some history

Create a practice repository with one tagged version and four later commits, one of which does not follow the style. Set the name and email only for this repository.

```sh
mkdir -p ~/cliff-demo && cd ~/cliff-demo
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
git commit -q --allow-empty -m 'feat: add item list'
git commit -q --allow-empty -m 'fix: ignore empty lines'
git tag v0.1.0
git commit -q --allow-empty -m 'feat(export): save the list as CSV'
git commit -q --allow-empty -m 'fix: keep the order of items'
git commit -q --allow-empty -m 'docs: explain the export'
git commit -q --allow-empty -m 'update stuff'
```

The commits are empty to keep the example short: `git-cliff` reads the messages, not the files.

## See what changed since the last version

Start by creating the settings file, `cliff.toml`. It says how to read the messages and what the changelog looks like. `--init` overwrites an existing `cliff.toml` without asking, so run it once per project. Then ask for the commits that have no tag yet.

```sh
git cliff --init
git cliff --unreleased
```

```text
## [unreleased]

### 🚀 Features

- *(export)* Save the list as CSV

### 🐛 Bug Fixes

- Keep the order of items

### 📚 Documentation

- Explain the export
```

It also prints notices that start with `INFO` or `WARN`. They go to the error output, so they do not end up in your file. The word in parentheses, here `export`, is the scope: the part of the project that changed.

## Write the changelog file

`-o` writes the result to a file. It replaces the whole file, so if you already have a `CHANGELOG.md` with text written by hand, keep a copy first.

```sh
git cliff -o CHANGELOG.md
head -n 3 CHANGELOG.md
```

```text
## [unreleased]

### 🚀 Features
```

## Pick the next version number

`git-cliff` can read the types of the new commits and propose a number. A `fix` raises the last figure; a `feat` raises the middle one; a change marked as incompatible with `!`, as in `feat!: change the file format`, raises the first.

```sh
git cliff --bumped-version
```

```text
v0.2.0
```

Use that number to name the pending section. `--prepend` adds it on top of an existing file and leaves the rest as it is. Here, start from a file that only has the published version.

```sh
git cliff --latest -o CHANGELOG.md
git cliff --unreleased --tag v0.2.0 --prepend CHANGELOG.md
grep '^## ' CHANGELOG.md
```

```text
## [0.2.0] - 2026-12-31
## [0.1.0] - 2026-12-31
```

Your dates will differ. Run `--prepend` once per version: a second run adds the section again. When the file is right, commit it and create the tag.

```sh
git add cliff.toml CHANGELOG.md
git commit -qm 'chore(release): prepare for v0.2.0'
git tag v0.2.0
```

The default settings leave commits that start like this one out of the changelog.

## Get the notes for one release

For the text of a release page, ask for the latest tagged version only. `--strip all` removes any general header and footer.

```sh
git cliff --latest --strip all > notes.md
cat notes.md
```

```text
## [0.2.0] - 2026-12-31

### 🚀 Features

- *(export)* Save the list as CSV

### 🐛 Bug Fixes

- Keep the order of items

### 📚 Documentation

- Explain the export
```

## Keep commits that do not follow the style

`update stuff` did not appear: by default, messages without a type are dropped. To list them under `Other`, change one setting in `cliff.toml`.

```sh
sed -i 's/^filter_unconventional = true/filter_unconventional = false/' cliff.toml
git cliff --latest --strip all | tail -n 3
```

```text
### 💼 Other

- Update stuff
```

The same file holds `commit_parsers`, the list that maps each type to a section title. Edit it to rename sections or to skip types.

## Common problems

**A commit is missing.** The notice says `1 commit(s) were skipped due to parse error(s)`. Add `-vv` and look for the line with `did not match conventional format` to see which one, or keep them as shown above.

**The version does not change.** With no new commits after the last tag, there is nothing to propose.

```sh
git cliff --bumped-version
```

```text
v0.2.0
```

It also prints `There is nothing to bump`. Do not run `--prepend` then: it would add a heading with no changes.

**It cannot find a repository.** Run the command inside a Git repository, or point to one with `--repository`. The error says `could not find repository`.

## Next steps

- [git-cliff documentation](https://git-cliff.org/docs/), with every setting and the template language.
- `git cliff --list-templates` shows the built-in formats; `--init keepachangelog` starts from one of them.
- [Conventional Commits](https://www.conventionalcommits.org), the rules for the messages.
