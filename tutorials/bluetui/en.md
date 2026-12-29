---
title: Pair and connect Bluetooth devices with bluetui
description: Scan, pair, connect and rename headphones, mice or keyboards from the terminal, and change the keys bluetui uses.
packages: [bluetui]
tested: {bluetui: 0.8.3}
updated: 2026-12-28
---
bluetui is a full-screen program that manages Bluetooth from the terminal. It shows your adapter (the Bluetooth radio of the computer), the devices you have already paired and the ones it finds nearby. Pairing is the first introduction between two devices, after which they recognize each other.

This guide is for anyone who uses a computer without a Bluetooth panel on the desktop, such as a tiling window manager or a console. You need a computer with a Bluetooth adapter. bluetui does not talk to the radio itself: it asks BlueZ, the Linux Bluetooth service.

## Check that Bluetooth is ready

Check the version:

```sh
bluetui --version
```

```text
bluetui 0.8.3
```

`rfkill` tells you whether the radio is switched off by software or by a hardware switch. Install it with APT; `sudo` is needed because it installs system software:

```sh
sudo apt-get install -y rfkill
```

Then look at the Bluetooth service and at the radio. `rfkill` is written with its full path because Debian keeps it in a folder where your user does not look for commands:

```sh norun
systemctl status bluetooth
/usr/sbin/rfkill list bluetooth
```

The service should be `active (running)`, and both `Soft blocked` and `Hard blocked` should say `no`. If the service is stopped, start it now and at every boot with `sudo systemctl enable --now bluetooth`.

## Open bluetui and move around

```sh norun
bluetui
```

The line at the bottom shows the keys for the box you are in, so you do not need to memorize them.

| Key | What it does |
| --- | --- |
| Tab or l | Moves to the next box |
| Shift + Tab or h | Moves to the previous box |
| Up and Down, or k and j | Moves through a list |
| s | Starts or stops the scan |
| q or Ctrl + c | Quits |

## Pair a new device

Put the headphones, mouse or keyboard in pairing mode first. Each model does it its own way, usually by holding a button until a light blinks.

1. Press `s`. A box appears with the devices found, with their address and name.
2. Press `Tab` until that box is selected, and move to your device.
3. Press `Enter` or `Space` to pair.
4. Press `s` again to stop the scan.

bluetui pairs, marks the device as trusted and connects to it. Trusted means the device may reconnect later without asking you.

Some devices ask for a check. If a six digit number appears, compare it with the one on the other device and answer `Yes` only if they match; `Tab` switches between the answers and `Enter` accepts. A keyboard may instead ask you to type the number shown on screen and press its own Enter key.

## Manage your paired devices

With the box of paired devices selected:

| Key | What it does |
| --- | --- |
| Enter or Space | Connects, or disconnects |
| e | Gives the device a new name |
| f | Marks it as favorite, or removes the mark; favorites go to the top of the list |
| t | Grants or removes trust |
| u | Removes the pairing |

The table shows whether each device is trusted and connected, and its battery level when the device reports it.

The list is sorted again when you mark a favorite, but the selected position does not move, so another device may end up selected. Check which one it is before you press the next key.

Removing a pairing means you have to pair again to use the device. bluetui asks first, with `No` selected: press `Tab` and then `Enter` to remove it, or `Esc` to keep it.

## Control the adapter

Select the adapter box to change how your computer behaves:

| Key | What it does |
| --- | --- |
| o | Turns the radio on or off |
| d | Makes your computer visible to other devices, or hides it |
| p | Allows or refuses new pairings |

Leave your computer hidden when you are not adding anything, above all in public places. Turning the radio off disconnects every device, including a Bluetooth keyboard you may be typing on.

## Change the keys

bluetui reads its settings from `~/.config/bluetui/config.toml`. Try your changes in a separate file first. This one lets `Esc` quit and uses `r` to scan:

```sh
mkdir -p ~/bluetui-demo
cat > ~/bluetui-demo/config.toml <<'EOF'
toggle_scanning = "r"
esc_quit = true

[paired_device]
rename = "n"
EOF
```

Open bluetui with that file using `-c`:

```sh norun
bluetui -c ~/bluetui-demo/config.toml
```

Keys you do not mention keep their usual value. The line at the bottom still shows `s` for the scan even if you change that key; the new one is the one that works. Do not reuse `q`, `h`, `j`, `k` or `l`, which already move or quit. When you are happy, copy the file to `~/.config/bluetui/config.toml`.

## Common problems

**It says `The bluetooth device is soft blocked`.** Software has switched the radio off. Run `sudo rfkill unblock bluetooth` and open bluetui again. If the message says `hard blocked`, use the physical switch or the key on your laptop.

**bluetui closes at once without saying anything.** The error is erased together with the screen. Save it to a file with `bluetui 2> ~/bluetui-demo/error.txt` and read it with `cat ~/bluetui-demo/error.txt`. If it mentions D-Bus, the channel programs use to talk to services, bluetui could not reach BlueZ: check it with `systemctl status bluetooth`.

**The icons show up as squares.** They need a Nerd Font in your terminal. Without one, run `bluetui --ascii`. In version 0.8.3, the `ascii` line in the configuration file has no effect; use the option.

**It says `No Bluetooth adapters found`.** The system does not see any Bluetooth radio. If yours is a USB adapter, plug it in: bluetui checks again by itself, so you do not need to restart it.

## Next steps

- [bluetui documentation](https://github.com/pythops/bluetui#readme), with every setting.
- [Bluetooth in the Debian wiki](https://wiki.debian.org/BluetoothUser), about the service underneath and its drivers.
