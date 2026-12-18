# Changelog

Every release in [github.com/codigate/agent](https://github.com/codigate/agent/releases) is one commit with the section below as its message. Binaries for Linux, macOS and Windows and a `SHA256SUMS` file are attached to the release; the Docker image is `ghcr.io/codigate/agent:vX.Y.Z` (`:latest` for stable releases) and the Helm chart `oci://ghcr.io/codigate/charts/codigate-agent` version `X.Y.Z`.

## 0.3.3

- Home Assistant add-on: its version now follows the agent version and it builds from the agent image of that version, so every agent release reaches Home Assistant as an add-on update. Until now the add-on stayed at 0.1.1 and kept the agent it got at install time; update it in Settings → Add-ons → Codigate. The agent itself is unchanged from 0.3.2.

## 0.3.2

- Cloudflare Access import: when a path on a hostname has its own Access application (for example `shop.example.com/admin`), the hostname's policy is no longer imported. Codigate applies one policy to the whole hostname, so the looser hostname policy would also open the stricter path. The app stays protected and not live until you set its access by hand; the import says why.
- Linux install script: asks for the agent token with hidden input. Use `curl … | sudo sh` instead of `sudo CODIGATE_TOKEN=… sh`, which puts the token on a command line that other local users can read while the script runs. `CODIGATE_TOKEN` still works for unattended installs from a root shell.
- Docker Compose template: the socket proxy is on its own internal network that only the agent joins. Published apps can no longer reach the Docker API, which shows every container's environment, including the agent token. Add the `networks` lines to an existing compose file (see the template).
- Cloudflare Access import: only rules on the `groups` claim or attribute become Codigate groups. `roles` and `memberOf` rules are dropped with a warning: the edge matches groups against the provider's groups claim, where a role with the same name as a group would have let the wrong people in.
- cloudflared import: the tunnel name and the notes in the header of the written config stay on one comment line (also for CR, NEL and the Unicode line separators), so a value in the imported config can't add keys such as `token` to it. The importer checks that the header doesn't change what the agent reads, and prints notes without control characters.

## 0.3.1

- Post-quantum tunnel: the agent connects to the edge with TLS 1.3 and the hybrid X25519MLKEM768 key exchange only, and refuses an edge that offers anything weaker. Recorded tunnel traffic can't be decrypted later with a quantum computer. Codigate's edges require the same on `connect.codigate.nl`. Older agents keep working: they already offer this key exchange by default. A TLS-inspecting proxy between the agent and the edge must support X25519MLKEM768 (most current ones do) or let `connect.codigate.nl` through uninspected.

## 0.3.0

- Several edges: when the edge lists the edges an agent should use (`Codigate-Edges` in the connect response), the agent keeps a session with each of them, so your apps stay reachable on every edge and while one is down or being updated. Only edges under your configured connect host are followed (`<edge-id>.connect.codigate.nl` for `connect.codigate.nl`); the token is never sent anywhere else. Edges that don't send the list see no change. Firewalls: allow outbound TCP 443 to `connect.codigate.nl` and `*.connect.codigate.nl`.

## 0.2.3

- Home Assistant add-on 0.1.1: Home Assistant is reached on the port it really listens on (80 on Home Assistant OS installed with 2026.8 or later, otherwise 8123), read from the Supervisor. The docs say where the trusted proxies are set since Home Assistant 2026.8 (in the UI, not in `configuration.yaml`). The agent itself is unchanged.

## 0.2.2

- Clear start-up errors for a broken configuration: the config path is a directory (Docker creates an empty directory when the mounted file does not exist on the host; the message says how to fix it), the file is missing or empty, a YAML error (with the line), no ingress rules, or no token. The agent prints one message and exits instead of a bare read error.

## 0.2.1

- `import cloudflared`: merging `originRequest` defaults into a rule no longer sizes the map from a sum of lengths (CodeQL: size computation may overflow). No change in behaviour.

## 0.2.0

- Helm chart for Kubernetes: `helm install codigate-agent oci://ghcr.io/codigate/charts/codigate-agent --version X.Y.Z`. Token from an existing Secret or from values, ingress rules from values or an existing ConfigMap, replicas with an optional PodDisruptionBudget, a restricted security context and no Kubernetes API access. The chart is released with every agent version.
- `import cloudflared -cf`: imports a remotely managed tunnel (cloudflared run with `--token`) by reading its rules from the Cloudflare API, with a read-only API token and the tunnel token (whose secret is never used).
- `import cloudflared -cf-access`: carries Cloudflare Access policies over to the new apps where that is safe (allow rules on emails, domains, groups, everyone); anything stricter-than-allow is reported and left for you.
- Origin health checks: the agent checks each origin every 30 seconds (an HTTP GET where any answer below 500 counts as up, honouring `noTLSVerify`, with a 5 second timeout; a TCP connect for `tcp://` and `ssh://` rules) and reports the result to the edge when asked. The dashboard shows the status and can alert you when an origin stays down. Older edges never ask, so nothing changes there.

## 0.1.0

First release.

- HTTP(S) and WebSocket tunnel to the Codigate edge over one outbound TLS connection on port 443, with `cloudflared`-style ingress rules.
- TCP services: `tcp://host:port` and `ssh://host[:port]` rules, and `codigate-agent access tcp` for the connecting side (SSH `ProxyCommand` or a local listener), authenticated with a service token.
- Docker-label discovery: `codigate.hostname`, `codigate.port`, `codigate.scheme` and friends on your containers, followed live through Docker events; optional `create_apps`.
- Environment-only setup: `CODIGATE_DOCKER`, `CODIGATE_CREATE_APPS`, `CODIGATE_API`; no config file needed with label discovery.
- `import cloudflared`: converts a `config.yml` (HTTP, TCP and SSH rules; `rdp://` becomes `tcp://`) and can create the agent and apps through the API.
- Install templates: Docker Compose, `install.sh` with a hardened systemd unit (Debian, Raspberry Pi OS, Proxmox LXC), Unraid and a Home Assistant add-on.
- The Compose template pins `docker-socket-proxy` and `whoami` by digest (the socket proxy holds the Docker socket).
- Multi-arch Docker image (`linux/amd64`, `linux/arm64`, `linux/arm/v7`).

## 0.1.0-rc.1

Release candidate for 0.1.0, to test the release chain; the same features.
