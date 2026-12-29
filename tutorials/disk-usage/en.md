---
title: Find what fills your disk with dust
description: See which folders and files take up the most space, filter them by type or age, and read the results of dust without guessing.
packages: [du-dust]
tested: {du-dust: 1.2.8}
updated: 2026-12-28
---
When a disk fills up, the first question is which folders hold the space. `du` can answer it, but you have to sort and trim its output yourself. dust walks a folder and prints a tree of its largest entries, with a bar and a percentage next to each one.

This guide is for anyone who looks after a laptop or a server and needs to free space. The package is called `du-dust` and the command is `dust`.

## Set up a sample folder

These files of known sizes let you compare your results with the ones below. Two of them get a date from 90 days ago:

```sh
mkdir -p ~/dust-demo/videos ~/dust-demo/photos ~/dust-demo/project/build ~/dust-demo/logs
cd ~/dust-demo
head -c 40M /dev/zero > videos/trip.mp4
head -c 12M /dev/zero > videos/old-talk.mp4
head -c 9M /dev/zero > photos/beach.jpg
head -c 15M /dev/zero > photos/city.jpg
head -c 20M /dev/zero > project/build/app.bin
head -c 3M /dev/zero > logs/server.log
touch -d '90 days ago' videos/old-talk.mp4 logs/server.log
```

## See what takes up the space

Run `dust` inside the folder:

```sh
dust
```

```text
 3.0Mi     ┌── server.log  │██                                             │   3%
3.0Mi   ┌─┴ logs          │██                                             │   3%
 20Mi   │   ┌── app.bin   │██████████                                     │  20%
 20Mi   │ ┌─┴ build       │██████████                                     │  20%
 20Mi   ├─┴ project       │██████████                                     │  20%
9.0Mi   │ ┌── beach.jpg   │█████░░░░░░░                                   │   9%
 15Mi   │ ├── city.jpg    │███████░░░░░                                   │  15%
 24Mi   ├─┴ photos        │████████████                                   │  24%
 12Mi   │ ┌── old-talk.mp4│██████░░░░░░░░░░░░░░░░░░░                      │  12%
 40Mi   │ ├── trip.mp4    │███████████████████░░░░░░                      │  40%
 52Mi   ├─┴ videos        │█████████████████████████                      │  53%
 99Mi ┌─┴ .               │██████████████████████████████████████████████ │ 100%
```

Read it from the bottom: the last line is the whole folder, and each branch above it is something inside. The largest entries sit at the bottom, close to the total. The width of the bars follows the width of your terminal.

To look at one level only, limit the depth with `-d`. You can also name the folders to measure, and dust adds a total for them:

```sh
dust -d 1
dust -d 1 videos photos
```

## Find the largest files

`-F` leaves folders out and lists files only. `-n` sets how many lines are shown:

```sh
dust -F -n 3
```

```text
 15Mi   ┌── city.jpg│█████████                                             │  15%
20Mi   ├── app.bin │███████████                                           │  20%
40Mi   ├── trip.mp4│██████████████████████                                │  40%
99Mi ┌─┴ .         │█████████████████████████████████████████████████████ │ 100%
```

## Filter by type or name

`-t` adds up the space by file extension. `-e` counts only the paths that match a regular expression (a pattern for text), and `-X` leaves out a folder or file with that name:

```sh
dust -t
dust -e '\.jpg$'
dust -X project -d 1
```

Here `\.jpg$` means names that end in `.jpg`. With a filter, the percentages refer to what was counted, not to the whole folder.

## Find old files

`-M +30` keeps files last modified more than 30 days ago, and `-z 1M` hides entries under 1 MiB:

```sh
dust -F -M +30 -z 1M
```

```text
 3.0Mi   ┌── server.log  │██████████                                       │  20%
 12Mi   ├── old-talk.mp4│███████████████████████████████████████          │  80%
 15Mi ┌─┴ .             │████████████████████████████████████████████████ │ 100%
```

An old file is not always a useless one. dust only reads, so decide what to delete after checking each file.

## Look at system folders

Much of the space on a server is under `/var`. Parts of it can only be read by root, so this needs `sudo`. `-x` stays on the same file system, which skips other disks mounted inside:

```sh
sudo dust -x -d 2 -n 15 /var
```

If you want some option every time, put it in the settings file. This makes the tree print the other way up, with the total first. To go back, delete the line from the file:

```sh
mkdir -p ~/.config/dust
echo 'reverse = true' >> ~/.config/dust/config.toml
dust -d 1
```

## Common problems

**It says it did not have permissions for all directories.** Some folders belong to another user, so the totals are lower than the real ones. `--print-errors` names them. Use `sudo` if you need them counted.

**The size differs from the one another program shows.** dust reports the space used on disk. A sparse file (one with empty stretches that are not stored) can take far less than its length. `-s` shows the length instead:

```sh
truncate -s 1G disk.img
dust -d 1 -n 3
dust -d 1 -n 3 -s
rm disk.img
```

`disk.img` shows up only in the second tree, with `1.0Gi`.

**Some entries you expect are missing.** By default dust shows as many lines as fit in your terminal, taking the largest ones. Raise the number with `-n`.

## Next steps

- [dust documentation](https://github.com/bootandy/dust#readme), with more options and the settings file.
- [Release notes](https://github.com/bootandy/dust/releases).
