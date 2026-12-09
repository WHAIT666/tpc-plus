# Server runbook

How the TPC+ API runs in production for M2 ([ADR-021](../docs/adr/021-early-eu-hosting-and-device-pairing.md)): one small VPS in the EU, Docker Compose, Caddy for HTTPS on a free DuckDNS subdomain, and an image built by CI.

```text
tablet ──HTTPS──▶ Caddy :443 ──▶ api :8080 ──▶ /data (attempts.jsonl, devices.json)
```

## One-time setup

1. **VPS.** Create a small x86 server in an EU location with Ubuntu LTS and your SSH public key (a key made only for this server). The TPC+ server is a Hetzner **CPX02** (1 vCPU, 1 GB, 20 GB) in **Helsinki** with **Ubuntu 26.04 LTS** and daily backups: about €8 a month with VAT (December 2026). Germany costs €3.69 more a month; ARM servers cannot run the image, which is built for x86.
2. **Subdomain.** On [duckdns.org](https://www.duckdns.org), create a subdomain and set its IP to the server's IPv4 address.
3. **Firewall.** In the provider's firewall, allow only TCP 22, 80 and 443 (and ICMP). The API's port 8080 is never published.
4. **Docker and a deploy user.** On the server, as root. Docker comes from Ubuntu's own packages, so no third-party script runs as root, and security updates install themselves:

   ```bash
   apt-get update && apt-get -y upgrade
   apt-get -y install docker.io docker-compose-v2 unattended-upgrades
   adduser --disabled-password --gecos "" deploy
   usermod -aG docker deploy
   install -d -m 700 -o deploy -g deploy /home/deploy/.ssh
   install -m 600 -o deploy -g deploy /root/.ssh/authorized_keys /home/deploy/.ssh/
   install -d -m 750 -o deploy -g deploy /home/deploy/tpcplus
   cat > /etc/ssh/sshd_config.d/10-tpcplus.conf <<'CONF'
   PasswordAuthentication no
   KbdInteractiveAuthentication no
   PermitRootLogin prohibit-password
   CONF
   sshd -t && systemctl reload ssh
   reboot    # if /var/run/reboot-required exists
   ```

5. **Files.** As `deploy`, create `~/tpcplus/` with `compose.yml` and `Caddyfile` from this folder, and a `.env` from [`.env.example`](.env.example) with your subdomain.
6. **Image access.** The image is `ghcr.io/whait666/tpc-plus-api`. Either make the package public on GitHub (Packages → tpc-plus-api → Package settings → Change visibility), or log in on the server with a token that can only read packages: `docker login ghcr.io -u WHAIT666`.
7. **Start.**

   ```bash
   cd ~/tpcplus && docker compose up -d
   curl https://<your-name>.duckdns.org/healthz    # {"status":"ok"}
   ```

8. **Deploys from CI.** So every merge to `main` deploys itself, add to the repository (Settings → Secrets and variables → Actions):

   | Name | Kind | Value |
   |---|---|---|
   | `VPS_HOST` | variable | the server's IP |
   | `VPS_USER` | variable | `deploy` |
   | `TPCPLUS_DOMAIN` | variable | the subdomain, for the post-deploy health check |
   | `VPS_SSH_KEY` | secret | a private key made only for CI, without a passphrase; its public key goes in `deploy`'s `authorized_keys` prefixed with `no-port-forwarding,no-agent-forwarding,no-X11-forwarding,no-pty` |
   | `VPS_KNOWN_HOSTS` | secret | the server's lines from your own `known_hosts` after your first login (`ssh-keygen -F <ip>`), so CI trusts the same host key you did |

   Host, user and domain are variables, not secrets: a secret is masked in every log line, which would hide the word `deploy` everywhere. Without them the deploy job is skipped and the image is still published.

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
