<p align="center">
  <img src="https://raw.githubusercontent.com/mediux-team/aura/master/frontend/public/aura_word_logo.svg" alt="aura" width="160" />
</p>

<p align="center">
  <strong>Automated Utility for Retrieval of Assets</strong><br />
  Browse, preview and apply <a href="https://mediux.io">MediUX</a> image sets to your Plex, Emby, Jellyfin and Silo libraries, and keep them up to date.
</p>

<p align="center">
  <a href="https://github.com/mediux-team/aura/pkgs/container/aura"><img alt="Version" src="https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/mediux-team/aura/master/version.json" /></a>
  <a href="https://github.com/mediux-team/aura/actions/workflows/aura.yml"><img alt="Build" src="https://img.shields.io/github/actions/workflow/status/mediux-team/aura/aura.yml?label=Latest%20Build&logo=githubactions" /></a>
  <a href="https://github.com/mediux-team/aura/actions/workflows/aura-beta.yml"><img alt="Beta Build" src="https://img.shields.io/github/actions/workflow/status/mediux-team/aura/aura-beta.yml?label=Beta%20Build&logo=githubactions" /></a>
  <a href="https://hub.docker.com/r/mediux/aura/tags"><img alt="Docker Pulls" src="https://img.shields.io/docker/pulls/mediux/aura?label=Docker%20Pulls&logo=docker" /></a>
  <img alt="GitHub Pulls" src="https://img.shields.io/badge/dynamic/json?label=GitHub%20Pulls&logo=Github&url=https%3A%2F%2Fghcr-badge.elias.eu.org%2Fapi%2Fmediux-team%2Faura%2Faura&query=downloadCount" />
  <a href="https://discord.gg/YAKzwKPwyw"><img alt="Discord" src="https://img.shields.io/badge/Discord-join-5865F2?logo=discord&logoColor=white" /></a>
  <a href="https://buymeacoffee.com/xmoosex"><img alt="Buy Me a Coffee" src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-support-FFDD00?logo=buymeacoffee&logoColor=black" /></a>
</p>

<p align="center">
  <a href="https://mediux-team.github.io/aura/"><strong>Documentation</strong></a> ·
  <a href="https://mediux-team.github.io/aura/installation/">Install</a> ·
  <a href="https://mediux-team.github.io/aura/how-to-use/">How to Use</a> ·
  <a href="https://discord.gg/YAKzwKPwyw">Discord</a>
</p>

---

## Features

- <img src="https://api.iconify.design/lucide/server.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Works with your media server**: Plex, Emby, Jellyfin and Silo. Use one as your main server and apply the same images to any number of others.
- <img src="https://api.iconify.design/lucide/images.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Browse and preview**: see every MediUX set for a movie, show or collection next to what your media server has now, and pick the images you want.
- <img src="https://api.iconify.design/lucide/refresh-cw.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Auto Download**: saved sets are checked for new and changed images, new episodes and replaced files, and updated on your media server.
- <img src="https://api.iconify.design/lucide/star.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Favorite creators**: new items get images from the creators you rank, and saved sets can be upgraded to a better ranked creator's set.
- <img src="https://api.iconify.design/lucide/download.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Download Queue**: downloads run in the background, several at once, and failed ones are retried.
- <img src="https://api.iconify.design/lucide/library-big.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Collections**: download collection posters and backdrops, and create a collection your media server is missing.
- <img src="https://api.iconify.design/lucide/bell.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Notifications**: Discord, Pushover, Gotify or a webhook when images are downloaded, with any that failed.
- <img src="https://api.iconify.design/lucide/tag.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Labels and tags**: add or remove Plex labels and Sonarr/Radarr tags when aura applies images.
- <img src="https://api.iconify.design/lucide/hard-drive.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Local images**: optionally save images next to your media files.
- <img src="https://api.iconify.design/lucide/chart-column.svg?color=%238b5cf6" width="16" height="16" alt="" /> **Dashboard and statistics**: new sets for your items, recent activity, and what was downloaded and from where.

---

## Quick Start

aura runs as a single Docker container. Save this as `docker-compose.yml`, change the paths, and run `docker compose up -d`:

```yaml
services:
    aura:
        image: ghcr.io/mediux-team/aura:latest
        container_name: aura
        restart: unless-stopped
        user: "99:100" # Optional, the user and group aura runs as
        ports:
            - "3000:3000"
        volumes:
            - /path/to/appdata/aura:/config
            - /path/to/media:/data/media # The same paths as your media server's container
        environment:
            - UMASK=022
            - TZ=America/New_York
```

Then open `http://localhost:3000`. The first start opens **Onboarding**, which connects aura to your media server and picks your libraries.

You'll need an API token for your media server. A MediUX account is optional: MediUX's sets are public, and signing in only lets aura use the creators you follow and hide.

There are also guides for [Docker Run](https://mediux-team.github.io/aura/installation/docker-file/) and [Unraid](https://mediux-team.github.io/aura/installation/unraid/).

---

## Demo

A movie being processed, and the result in Plex:

![aura Movie Demo](docs/public/demo/demo_movie.gif)

A show being processed, and the result in Plex:

![aura Show Demo](docs/public/demo/demo_show.gif)

---

## Community and Support

- <img src="https://api.iconify.design/lucide/message-circle.svg?color=%238b5cf6" width="16" height="16" alt="" /> [Discord](https://discord.gg/YAKzwKPwyw): help, feedback and feature requests
- <img src="https://api.iconify.design/lucide/bug.svg?color=%238b5cf6" width="16" height="16" alt="" /> [Issues](https://github.com/mediux-team/aura/issues): bug reports
- <img src="https://api.iconify.design/lucide/scroll-text.svg?color=%238b5cf6" width="16" height="16" alt="" /> [Changelog](frontend/public/CHANGELOG.md): what's new in each version

If aura is useful to you, you can support its development:

<a href="https://buymeacoffee.com/xmoosex" target="_blank">
  <img alt="Buy Me a Coffee" src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-support-ffdd00?style=for-the-badge&amp;logo=buy-me-a-coffee&amp;logoColor=000000" />
</a>

---

<sub>**AI Disclaimer:** While most of the code in this repository was written by hand, some of the PR's have been generated with the help of AI tools.</sub>
