# Dokploy App Controller

A small Discord bot for controlling one Dokploy application.

## Commands

- `/status` shows the status Dokploy reports for the configured application.
- `/redeploy` requests a redeploy.
- `/stop` asks for confirmation before stopping the application.
- `/start` requests that Dokploy start it again.

Commands are registered only in the configured Discord server. Every command and button interaction is checked against the configured user ID allowlist.

## Configure

1. Create a Discord application and bot. Install it in your server with the `bot` and `applications.commands` scopes. Copy its bot token, application ID, and server ID.
2. Create a Dokploy API key and find the application's ID in Dokploy.
3. Copy `.env.example` to `.env` and fill in the values. Add one or more trusted Discord user IDs to `DISCORD_ALLOWED_USER_IDS`, separated by commas.

Keep `.env` private; it contains credentials that can control your Dokploy application.

## Run with Docker Compose

```sh
docker compose up --build -d
docker compose logs -f bot
```

The bot makes outbound connections to Discord and Dokploy, so Compose does not publish any ports. To update it after a code change, run `docker compose up --build -d` again.

`DOKPLOY_BASE_URL` should be the Dokploy server origin, for example `https://dokploy.example.com` (without `/api`). Use HTTPS when connecting over an untrusted network.
