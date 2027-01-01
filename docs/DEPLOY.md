# Deploy SafeStep

Docker runs the whole site: the website, the API and the database. You need Docker with Compose 2.24 or newer, and 2 GB of memory for the build.

To work on the code, follow the README instead.

## First start

1. Copy the settings:

   ```bash
   cp deploy/.env.example deploy/.env
   ```

2. Open `deploy/.env` and set `POSTGRES_PASSWORD`, `ADMIN_EMAIL` and `ADMIN_PASSWORD`. The file explains each setting. Git ignores it, so your passwords stay on this computer.

3. Start everything:

   ```bash
   make deploy-up
   ```

4. Open [localhost:3000](http://localhost:3000) and log in as the owner.

The first start builds the images and takes a few minutes. When a required setting is missing, it stops and names the setting.

## What runs

| Service | What it does | Reachable from outside |
|---|---|---|
| `db` | PostgreSQL, with its data in a volume | no |
| `migrate` | Creates or updates the tables, then stops | no |
| `seed` | Adds the cities, settings and owner that are missing, then stops | no |
| `api` | The Go server | no |
| `web` | The website. It passes `/api` on to `api`. | yes |
| `proxy` | HTTPS, only with `HTTPS=1` | yes |

Services that keep running start again after a crash and after the server restarts.

`migrate` and `seed` run at every start. They never undo what an admin changed.

## A site with HTTPS

1. Point the DNS record of your domain to the server, and open the ports 80 and 443.
2. Set these in `deploy/.env`:

   ```
   DOMAIN=safestep.example.com
   SITE_URL=https://safestep.example.com
   COOKIE_SECURE=true
   ```

3. Run `make deploy-up HTTPS=1`. Caddy gets a certificate by itself and renews it.

Do you already have a server for HTTPS, such as nginx? Leave out `HTTPS=1`, and let it pass everything on to `127.0.0.1:3000`. It must accept requests of at least 5 MB, or images for reviews fail. In nginx, that is `client_max_body_size 6m;`. `SITE_URL` and `COOKIE_SECURE` stay as above.

Without HTTPS, set `COOKIE_SECURE=false`. Passwords then travel in plain text, so do this only in a network you trust.

## Email

Without a mail server, links for a new password go to the log of the API, where everybody who can read the log can use them. Set `MAILER=smtp` and the `SMTP_` settings on a live site.

## Every day

| Command | What it does |
|---|---|
| `make deploy-up` | Starts the site, or updates it to the code in this folder |
| `make deploy-logs` | Shows the log. Ctrl+C stops showing it. |
| `make deploy-down` | Stops the site and keeps the data |

Add `HTTPS=1` to each of them when you use it.

To update, make a backup, then run `git pull` and `make deploy-up`.

The update that turns ratings, safety notes, tips and photos into reviews cannot be undone. The only way back is the backup. [SCHEMA.md](SCHEMA.md#data-from-before) says what it changes.

## Backup and restore

Save the database to a file. It also holds the images of reviews:

```bash
docker compose -p safestep-live exec -T db pg_dump -U safestep -Fc safestep > safestep.dump
```

Restoring replaces everything in the database. Stop the API first, so that nobody writes meanwhile:

```bash
docker compose -p safestep-live stop web api
```

```bash
docker compose -p safestep-live exec -T db pg_restore -U safestep -d safestep --clean --if-exists --single-transaction < safestep.dump
```

Then run `make deploy-up` again. Try this once before you need it, and keep the backups on another computer.

## Change the password of the database

`POSTGRES_PASSWORD` counts only when the database is created. To change it later, change it in the database too:

```bash
docker compose -p safestep-live exec db psql -U safestep -c '\password'
```

Write the same password in `deploy/.env`, and run `make deploy-up`.
