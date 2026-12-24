# Logs: Alloy to Loki

The app needs no code change: it already writes the `structured-logging` contract to stdout.

## Start the stack (once per server, not per project)

1. Copy `assets/stack/` to its own repo or folder, for example `observability-stack/`.
2. Copy `.env.example` to `.env` and set `GRAFANA_ADMIN_PASSWORD`, `GRAFANA_SECRET_KEY` (each `openssl rand -hex 32`)
   and `GRAFANA_ROOT_URL`. Leave `COMPOSE_PROFILES` empty for logs only. Never commit `.env`.
3. Logs only: delete `grafana/provisioning/datasources/prometheus.yml` and `tempo.yml`. Without traces, delete `tempo.yml`.
4. `docker compose up -d`, then point the HTTPS reverse proxy at `127.0.0.1:3000`. Publish no other port.

## Per service

Add the label to the container (Coolify: the service's custom labels):

```yaml
labels:
  observability.logs: "true"
```

Set `APP_NAME` and `APP_ENV` on the service; they become `service` and `env`. Alloy finds a new container within 15 s.
Docker keeps its own copy of the log, so cap it on every service, with or without this stack:

```yaml
logging: { driver: json-file, options: { max-size: 10m, max-file: "3" } }
```

## What Alloy does

- Labels: `service`, `env`, `level`. Loki adds `service_name` and `detected_level` itself. Never promote an id to a label.
- A line that is not JSON (a panic before the logger exists, a library banner) is kept as `service="unparsed"`. Look there
  when a service crashes on start.

## Alerts

`grafana/provisioning/alerting/rules.yml` holds three rules, all computed from logs. After the first start, create a contact
point in Grafana (Alerting > Contact points), make it the default policy, and press Test. Without one, an alert reaches nobody.

- *Service went silent* also fires for a service that is simply idle, because `/health` is not logged. Silence it for that
  service or have a scheduled job write one line.

## Limits

- One Loki on local disk: right for a few GB of logs a day. Move to object storage when the disk or one machine is not enough.
- The stack is not backed up. Records that must survive go in the database.
