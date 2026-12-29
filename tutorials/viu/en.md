---
title: View images in the terminal with viu
description: Look at pictures and GIF animations without leaving the terminal, set their size, walk through folders and preview them with fzf.
packages: [viu]
tested: {viu: 1.8.0}
updated: 2026-12-28
---
viu prints images inside the terminal. It helps when you work over SSH or in a folder full of pictures and want to know what a file contains before copying or deleting it.

How sharp the picture looks depends on your terminal. If it supports one of the graphics protocols that viu knows (Kitty, iTerm or Sixel), you see the image itself. If not, viu draws it with coloured half blocks, which is enough to recognise it.

## Create some sample images

You can use your own files. To follow the examples exactly, install ImageMagick with APT (`sudo` is needed to install software) and generate four small images:

```sh
sudo apt-get install -y imagemagick
mkdir -p ~/viu-demo/album && cd ~/viu-demo
convert -size 320x200 gradient:navy-orange sunset.png
convert -size 200x200 xc:none -fill seagreen -draw 'circle 100,100 100,20' dot.png
convert -size 320x200 gradient:white-black album/grey.jpg
convert -delay 20 -size 80x80 xc:red xc:green xc:blue -loop 0 blink.gif
```

## Show an image

Give viu the name of a file. Without size options, the image is fitted to the terminal.

```sh
viu sunset.png
```

To show the name too, `-n` writes it above the image and `-c` below it:

```sh
viu -c -w 20 sunset.png
```

## Choose the size

`-w` is the width in terminal columns and `-h` the height in rows. With only one of them, the proportions are kept. With both, the image is stretched to fit.

```sh
viu -w 20 sunset.png
viu -h 8 sunset.png
```

Images with transparent areas are drawn over a checkered background. `-t` leaves the terminal background visible there instead, when viu is drawing with blocks:

```sh
viu -w 20 dot.png
viu -w 20 -t dot.png
```

## See a whole folder

You can pass several files, or a folder. A folder shows the images directly inside it; `-r` also goes into its subfolders. Adding `-n` tells you which is which.

```sh
viu -n -w 12 sunset.png dot.png
viu -n -r -w 12 .
```

## Play a GIF

A single GIF repeats until you press `Ctrl+C`. `-1` plays it once and `-s` shows only the first frame. In terminals that use the iTerm protocol, the terminal itself plays the file and ignores both options; add `-b` there.

```sh
viu -1 -w 16 blink.gif
viu -s -w 16 blink.gif
```

## Preview images while you choose

fzf is a program that filters a list while you type, and it can run viu to show the highlighted file. Install it with APT:

```sh
sudo apt-get install -y fzf
```

Then run this in the sample folder. Move with the arrow keys and press `Esc` to leave. fzf replaces `{}` with the file name, and the variable holds the width of the preview area. `-b` asks for blocks, which display well inside another program.

```sh norun
ls *.png album/*.jpg | fzf --preview 'viu -b -w $FZF_PREVIEW_COLUMNS {}'
```

## Check an image before saving it

viu also reads an image that arrives from another program; a dash stands for that input. Here ImageMagick rotates the picture and viu shows the result, without creating a file:

```sh
convert sunset.png -rotate 90 png:- | viu -w 20 -
```

## Common problems

**The image looks like a mosaic.** It is being drawn with blocks. A larger `-w` gives more detail; a terminal with a graphics protocol shows the real picture.

**You see `SIXEL IMAGE` and rows of plus signs.** This happens inside tmux: it accepts Sixel images, but the terminal it runs in cannot draw them. Add `-b` to draw with blocks.

**Colors look flat.** In block mode, viu uses full color only if the `COLORTERM` variable says `truecolor` or `24bit`, and 256 colors otherwise. If you know your terminal supports it, set it:

```sh
export COLORTERM=truecolor
viu -b -w 20 sunset.png
```

**An error that mentions `Unsupported`.** You passed a file that is not an image viu can read. Check what it is with `file` followed by its name.

## Next steps

- [viu documentation](https://github.com/atanunq/viu#readme), with the protocols and the options.
- [Release notes](https://github.com/atanunq/viu/releases).
