# Server runbook

How the TPC+ API runs in production for M2 ([ADR-021](../docs/adr/021-early-eu-hosting-and-device-pairing.md)): one small VPS in the EU, Docker Compose, Caddy for HTTPS on a free DuckDNS subdomain, and an image built by CI.

```text
tablet ──HTTPS──▶ Caddy :443 ──▶ api :8080 ──▶ /data (attempts.jsonl, devices.json)
```

## One-time setup

1. **VPS.** Create the smallest shared-CPU server in an EU location (e.g. Hetzner CX22 in Falkenstein, Nuremberg or Helsinki) with Ubuntu 24.04 LTS. Add your SSH public key when creating it.
2. **Subdomain.** On [duckdns.org](https://www.duckdns.org), create a subdomain and set its IP to the server's IPv4 address.
3. **Firewall.** In the provider's firewall (or `ufw`), allow only TCP 22, 80 and 443.
4. **Docker.** On the server, as root:

   ```bash
   curl -fsSL https://get.docker.com | sh
   adduser --disabled-password --gecos "" deploy
   usermod -aG docker deploy
   mkdir -p /home/deploy/.ssh && cp ~/.ssh/authorized_keys /home/deploy/.ssh/
   chown -R deploy:deploy /home/deploy/.ssh
   ```

5. **Files.** As `deploy`, create `~/tpcplus/` with `compose.yml` and `Caddyfile` from this folder, and a `.env` from [`.env.example`](.env.example) with your subdomain.
6. **Image access.** The image is `ghcr.io/whait666/tpc-plus-api`. Either make the package public on GitHub (Packages → tpc-plus-api → Package settings → Change visibility), or log in on the server with a token that can only read packages: `docker login ghcr.io -u WHAIT666`.
7. **Start.**

   ```bash
   cd ~/tpcplus && docker compose up -d
   curl https://<your-name>.duckdns.org/healthz    # {"status":"ok"}
   ```

8. **Deploys from CI.** In the repository's settings, add these secrets so every merge to `main` deploys itself:

   | Secret | Value |
   |---|---|
   | `VPS_HOST` | the server's IP or subdomain |
   | `VPS_USER` | `deploy` |
   | `VPS_SSH_KEY` | a private key made only for deploys (its public key in `deploy`'s `authorized_keys`) |
   | `VPS_KNOWN_HOSTS` | the output of `ssh-keyscan <host>`, checked once by hand |
   | `TPCPLUS_DOMAIN` | the subdomain, for the post-deploy health check |

   Without them the deploy job is skipped and the image is still published.

## Everyday commands

Run in `~/tpcplus` on the server.

| Task | Command |
|---|---|
| Pair a tablet (code valid 15 minutes) | `docker compose exec api /admin pair -name tablet` |
| List devices | `docker compose exec api /admin devices` |
| Revoke a device | `docker compose exec api /admin revoke d_xxxxxxxx` |
| Practice report (days in Lisbon time) | `docker compose exec api /admin report` |
| Logs | `docker compose logs -f --tail 100` |
| Roll back | set `TPCPLUS_TAG` in `.env` to an earlier commit's tag, then `docker compose up -d` |

## Backups

Until M6 adds real backups, copy the data off the server every week:

```bash
docker compose cp api:/data ./backup-$(date +%F)
scp -r deploy@<host>:tpcplus/backup-* ./private/backups/    # on your PC; private/ is never committed
```

The data is about a child: keep copies on your own disk only.
