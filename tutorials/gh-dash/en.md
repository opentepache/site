---
title: Review your GitHub pull requests from the terminal
description: Set up gh-dash to see your pull requests and issues in one full-screen view, review them, check them out and define your own lists.
packages: [gh-dash]
tested: {gh-dash: 4.28.1}
updated: 2026-12-28
---
gh-dash shows your GitHub pull requests and issues in a full-screen view in the terminal. Each tab is a saved search: what you opened, what is waiting for your review, and whatever else you define. From the same screen you can read the description, look at the changes, comment and approve.

You need a GitHub account and `gh`, GitHub's own command-line program, which gh-dash uses to sign in and to carry out actions. gh-dash talks to GitHub with your account, and what you approve, merge or close there is real.

The OpenTepache package installs the command `gh-dash`. Documentation that says `gh dash` refers to installing it as an extension of `gh`, which you do not need here.

## Sign in

`gh` normally comes in along with gh-dash, because the package recommends it. The first line installs it from your distribution if it is missing, and the second shows whether you have signed in:

```sh
sudo apt-get install -y gh
gh auth status
```

```text
You are not logged into any GitHub hosts. To log in, run: gh auth login
```

The result above is what you see before signing in. Sign in once and follow the questions, which include opening a page in your browser:

```sh norun
gh auth login
```

## Open the dashboard

```sh norun
gh-dash
```

The first run creates `~/.config/gh-dash/config.yml` with three pull request tabs and three issue tabs. These are the basic keys:

| Key | What it does |
|---|---|
| Up and down arrows, or `k` and `j` | Move through the list |
| Left and right arrows, or `h` and `l` | Change tab |
| `s` | Go from pull requests to issues, notifications and back |
| `p` | Show or hide the side panel with the detail |
| `r` | Reload the current tab |
| `?` | Show the key help |
| `q` | Quit |

If you start gh-dash inside a clone of a GitHub repository, it limits the lists to that repository. Press `t` to turn this limit off or on for the current tab. You can also press `/`, edit the search using GitHub's search syntax and press Enter. That change is not saved.

## Review a pull request

With a pull request selected:

| Key | What it does |
|---|---|
| `d` | Show the changes in a pager; `q` returns to the list |
| `c` | Write a comment; Ctrl+D sends it |
| `v` | Approve, with an optional comment that starts as `LGTM` |
| `o` | Open it in the browser |
| `y` | Copy its number |
| `m` | Merge; type `y` and press Enter to confirm |
| `x` | Close; type `y` and press Enter to confirm |

Read the changes with `d` before approving. In a comment box, Esc cancels without sending anything.

## Define your own tabs

Each section has a title and a filter written in GitHub's search syntax. `@me` stands for your user, a leading minus excludes, and `is:pr` is left out because gh-dash adds it. This example goes into its own folder, so your configuration is not touched:

```sh
mkdir -p ~/gh-dash-demo && cd ~/gh-dash-demo
cat > config.yml <<'EOF'
prSections:
  - title: My open PRs
    filters: is:open author:@me
  - title: Waiting for my review
    filters: is:open review-requested:@me
  - title: Not reviewed yet
    filters: is:open involves:@me -author:@me review:none
defaults:
  prsLimit: 30
EOF
```

```sh norun
gh-dash --config ~/gh-dash-demo/config.yml
```

`prsLimit` is how many pull requests each tab loads. When you are happy with the sections, copy them into `~/.config/gh-dash/config.yml`, replacing the `prSections` block that is there.

## Check out a pull request locally

`C` (uppercase), or Space, switches your local copy to the branch of the selected pull request. For that, gh-dash needs to know where you keep each repository. Add the paths to your configuration, using your own names:

```yaml
repoPaths:
  example-org/web: ~/code/web
  example-org/*: ~/code/example-org/*
```

An exact name wins over a pattern with `*`. The folder must already be a clone of the repository. Save any uncommitted work before changing branches.

## Common problems

**The list stays on Loading.** Usually you have not signed in. Quit with `q`, run `gh auth status` and, if needed, `gh auth login`.

**Checkout fails.** If the message says that the local path is not specified, the repository is missing from `repoPaths`. If not, check that the folder exists and contains that clone.

**Odd squares or question marks instead of icons.** The interface uses symbols from Nerd Fonts. Set your terminal to use a font that includes them.

**The version says `dev`.** That is how this build prints it. The line `module version` in the same output shows the release:

```sh
gh-dash --version
```

```text
…
gh-dash version dev
goos: linux
goarch: amd64
module version: v4.28.1, checksum: …
```

## Next steps

- [gh-dash documentation](https://www.gh-dash.dev/configuration/), with all the settings, including custom keys.
- [GitHub search syntax](https://docs.github.com/en/search-github/searching-on-github/searching-issues-and-pull-requests) to write filters.
