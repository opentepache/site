---
title: Manage Docker containers from the terminal with lazydocker
description: See your containers, read their logs, restart them and free disk space with lazydocker, without typing long docker commands.
packages: [lazydocker]
tested: {lazydocker: 0.25.2}
updated: 2026-12-28
---
Working with containers usually means repeating `docker ps`, `docker logs` and `docker restart` and copying names by hand. lazydocker puts containers, images, volumes and their logs on a single screen that you drive with the keyboard.

You need Docker running and, for the example, Docker Compose, which starts several containers from one file and is used as `docker compose`.

## Prepare a sample project

This block installs Docker and Compose on Debian 13. On Ubuntu the Compose package is called `docker-compose-v2`. If you already have Docker working, skip it.

```sh
sudo apt-get update
sudo apt-get install -y docker.io docker-compose
sudo usermod -aG docker "$(id -un)"
```

The last line lets you use Docker without `sudo`. It grants permissions equivalent to administrator. It takes effect at the next login: log out and back in before you continue.

Create a project with a web server and a process that writes a line every two seconds:

```sh
mkdir -p ~/lazydocker-demo && cd ~/lazydocker-demo
cat > compose.yaml <<'EOF'
services:
  web:
    image: nginx:1.29-alpine
    ports:
      - "8081:80"
  worker:
    image: busybox:1.37
    init: true
    command: ["sh", "-c", "i=0; while true; do i=$$((i+1)); echo processed job $$i; sleep 2; done"]
EOF
docker compose up -d
```

## Open it and move around

Run it from the project folder:

```sh norun
lazydocker
```

On the left are the panels for project, services, loose containers, images, volumes and networks. On the right you see details of what is selected.

| Key | What it does |
| --- | --- |
| `1` to `6` | Go to a panel; `2` is services and `4` images |
| Up and down arrows | Move through the panel |
| `[` and `]` | Previous or next tab on the right side |
| `Enter` | Move to the right side to scroll through it |
| `/` | Filter the list by text |
| `+` | Enlarge the view |
| `x` | Menu with the actions available here |
| `q` | Quit |

You do not need to memorise the keys: `x` lists those of the current panel.

## Read the logs and check the state

In the services panel, `web` and `worker` appear with their state, processor use and published ports. Select `worker` and the right side shows its messages as they arrive:

```text
processed job 1
processed job 2
processed job 3
```

With `]` you move to the other tabs: usage statistics, environment variables, configuration and running processes. The `m` key shows the logs on the whole terminal. Leave it with `Ctrl+C` and then press Enter.

## Stop, restart and enter a container

With a service selected:

| Key | What it does |
| --- | --- |
| `s` | Stop, after confirming with `y` |
| `S` | Start again |
| `r` | Restart |
| `E` | Open a shell inside the container; leave with `exit` and then Enter |
| `d` | Remove the containers; it asks whether to remove volumes too |

If you stop `worker`, its line changes to `exited`. These actions are real and take effect immediately on your containers.

The `u` key brings up a single service and applies the changes you made to `compose.yaml` for it. `U` brings up the whole project. `D` opens a menu to remove it, with or without its volumes.

## Free disk space

Unused images and volumes pile up. In the images panel (`4`) or volumes panel (`5`), `d` opens a menu to remove the selected item. A removed image can be downloaded or built again; the data in a volume cannot be recovered.

`b` opens the bulk actions, where you can prune what no container uses, after confirming. It only covers images without a tag, such as those left behind when you rebuild, and volumes without a name. For the rest, use `d`. Check what there is first:

```sh
docker system df
```

`docker system df` shows the space used by images, containers, volumes and build cache, and how much is reclaimable.

When you finish the example, stop the project and remove its containers:

```sh
docker compose down
```

## Common problems

**An error box says `permission denied` on `/var/run/docker.sock`.** Your user cannot talk to Docker. Add it to the `docker` group as in the preparation and log in again. `Cannot connect to the Docker daemon` means the service is not running; `sudo systemctl start docker` starts it.

**The services panel is missing.** It only appears if you open lazydocker in a folder with a Compose file. Elsewhere you only see the containers panel.

**The logs of an old container look empty.** By default only the last 60 minutes are shown. Change it in `~/.config/lazydocker/config.yml`:

```yaml
logs:
  since: ""
```

## Next steps

- [lazydocker documentation](https://github.com/jesseduffield/lazydocker), with the full key list and how it is used.
- [Configuration options](https://github.com/jesseduffield/lazydocker/blob/master/docs/Config.md), including your own commands and the colours.
