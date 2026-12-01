# Dokploy App Controller

A small Discord bot for controlling one Dokploy Compose project.

## Commands

- `/status` shows the status Dokploy reports for the configured Compose project.
- `/redeploy` requests a redeploy.
- `/stop` asks for confirmation before stopping the Compose project.
- `/start` requests that Dokploy start the Compose project again.

Commands are registered only in the configured Discord server. Every command and button interaction is checked against the configured user ID allowlist.

These controls act on the whole Dokploy Compose project. `DOKPLOY_COMPOSE_ID` identifies the project the bot controls; it is separate from the Compose deployment used to run the bot itself.

## Configure

1. Create a Discord application and bot. Install it in your server with the `bot` and `applications.commands` scopes. Copy its bot token, application ID, and server ID.
2. Create a Dokploy API key and find the Compose ID for the project you want the bot to control.
3. Copy `.env.example` to `.env` and fill in the values. Add one or more trusted Discord user IDs to `DISCORD_ALLOWED_USER_IDS`, separated by commas.

Keep `.env` private; it contains credentials that can control your Dokploy Compose project.

## Build and run with Docker Compose

GitHub Actions builds the image on pull requests and publishes it to GHCR when code is pushed to `master` or a `v*` tag. Pull requests only build; they do not publish. The default branch publishes `latest`, and every published image also gets a commit SHA tag.

The published image supports `linux/amd64` and `linux/arm64`; Docker Compose selects the matching image for the host automatically.

The image package may be private. If so, log in on the Compose host with a GitHub personal access token that has `read:packages` access. Public GHCR packages can be pulled without logging in.

Set `IMAGE_TAG` in `.env` to `latest`, a release tag such as `v1.2.3`, or a `sha-...` tag. The default is `latest`.

```sh
docker compose pull
docker compose up -d
docker compose logs -f bot
```

After a new image is published, run `docker compose pull && docker compose up -d` to update the bot. The bot makes outbound connections to Discord and Dokploy, so Compose does not publish any ports.

`DOKPLOY_BASE_URL` should be the Dokploy server origin, for example `https://dokploy.example.com` (without `/api`). Use HTTPS when connecting over an untrusted network.
