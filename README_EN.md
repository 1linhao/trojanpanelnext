# TrojanPanel Next

[简体中文](README.md) | English

TrojanPanel Next is a multi-user proxy management platform supporting Xray, Hysteria2, and NaiveProxy, featuring a unified **Routing Rules** workbench and **Smart Subscribe** export. The quick deployment guide below installs pre-release **`v1.0.2-rc.13`**.

<a id="quick-install"></a>
## Quick deployment

### Prerequisites

- **OS & shell**: Debian 12/13 or Ubuntu 22.04/24.04 (`amd64` / `arm64`) running systemd. Execute commands in **root Bash** (regular SSH users should run `sudo -i` first).
- **Domains**: Prepare one **panel domain** and one **Node domain**, pointed to the public IP of each VPS (for a single-server deployment, point both domains to the same VPS; if AAAA records exist, they must also point to the corresponding VPS).

| Topology | When to choose | Steps |
| --- | --- | --- |
| **Separate servers** | Web control plane and Node proxy on different VPSs | [Step 1](#1-install-web) → [Step 2A](#quick-install-separate) → [Step 3](#3-install-node-and-verify-connection) → [Step 4](#4-create-a-proxy-node) → [Step 5](#5-configure-routing-rules-and-import-subscription) |
| **Single server** | Web and Node on the same VPS | [Prepare Node certificate](#single-server-prerequisite-prepare-node-certificate) → [Step 1](#1-install-web) → [Step 2B](#quick-install-colocated) → [Step 3](#3-install-node-and-verify-connection) → [Step 4](#4-create-a-proxy-node) → [Step 5](#5-configure-routing-rules-and-import-subscription) |

### Single-server prerequisite: prepare Node certificate

Required for single-server deployments only. If you already have a matching full certificate chain and unencrypted private key on the host, skip this step. Otherwise, ensure public TCP `80` is open and unused, then run this block in root Bash and enter the Node domain and contact email when prompted:

```bash
(
  set -e
  read -r -p 'Node domain > ' node_domain
  read -r -p 'Certificate contact email > ' email
  [[ -n "$node_domain" && -n "$email" ]] ||
    { printf '%s\n' 'Enter the Node domain and certificate contact email.' >&2; exit 1; }
  apt-get update
  apt-get install -y certbot
  certbot certonly --standalone --preferred-challenges http \
    --agree-tos --email "$email" --keep-until-expiring \
    --cert-name "tpnext-node-$node_domain" -d "$node_domain"
)
```

The issued certificate chain and private key are saved under `/etc/letsencrypt/live/tpnext-node-<node-domain>/` as `fullchain.pem` and `privkey.pem`. See [External Node certificates](docs/deployment_EN.md#external-certificates) for DNS-01 issuance and renewal after Web is installed.

### 1. Install Web

Allow public TCP `80` and `443` on the Web VPS, paste the entire block below, and enter the **panel domain** and **certificate contact email** when prompted:

```bash
(
  set -e
  apt-get update
  apt-get install -y bash curl ca-certificates grep coreutils util-linux tar gzip
  install -d -m 700 /root/tpnext-web
  cd /root/tpnext-web
  umask 077
  entry="$(mktemp -p . .tpnext.XXXXXX)"
  trap 'unlink "$entry"' EXIT
  curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 \
    https://raw.githubusercontent.com/1linhao/trojanpanelnext/579316408f46a28247231e90dcaf80d8b8e4f41a/scripts/tp.sh \
    -o "$entry"
  printf '%s  %s\n' 5e9de5018f6ca8fdac4055669c9edaee2d512983ca44e657ae945a8b9f75256c "$entry" | sha256sum -c
  install -m 700 "$entry" ./tp.sh
  bash ./tp.sh deps install
  bash ./tp.sh web
)
```

Open the panel's HTTPS URL in your browser, sign in with the default account `sysadmin` and password `123456`, and **change the password immediately**.

<a id="quick-install-separate"></a>
### 2A. Separate servers: register a remote Node

1. **Firewall**: Allow the Node VPS to reach Web TCP `9507` and `6378`; allow the Web VPS to reach Node TCP `8100` and `8101`; allow public TCP `80` on Node when using Caddy automatic certificates. See [Network requirements](docs/deployment_EN.md#network).
2. **Add server**: Open **Server Manage → Add Node server**. Enter a **Server name** of 2–20 characters (e.g., `HK-Node-1`) and a **Node connection address** reachable from Web (the Node IP or domain). Set **gRPC port** to `8100` and **gRPC certificate domain** to the Node domain.
3. **Download package**: After saving, in the **Deploy Node** wizard, select **Caddy automatic issuance and renewal** and enter the email. Set **Web address reachable from Node** to the panel domain or Web private IP. Click **Next → Download package**, and upload `tpnext-node-*.tar.gz` to a private admin directory on the Node VPS (e.g., `/root/`).

   If the wizard was closed, click **Deploy Node** on that server row (expand **Actions** first if collapsed) to reopen it.

<a id="quick-install-colocated"></a>
### 2B. Single server: register the local Node

1. **Firewall**: Restrict internal TCP ports `9507`, `6378`, `8100`, and `8101` to localhost only so they are not exposed publicly.
2. **Add server**: Open **Server Manage → Add Node server**. For **Server name**, use a name such as `Local Node`. Set **Node connection address** to `127.0.0.1`, **gRPC port** to `8100`, and **gRPC certificate domain** to the public Node domain.
3. **Download package**: After saving, in the **Deploy Node** wizard, select **Existing host certificates** and enter the absolute paths to `fullchain.pem` and `privkey.pem`. Keep the panel domain under **Web address reachable from Node**, click **Next → Download package**, and upload `tpnext-node-*.tar.gz` back to a private admin directory on this VPS (e.g., `/root/`).

### 3. Install Node and verify connection

On the VPS hosting the deployment package, paste the entire block and enter the absolute path to the archive. **Enter `y` if Node shares the VPS with Web, or press Enter for a standalone Node:**

```bash
(
  set -e
  umask 077
  read -r -p 'Absolute path to deployment package > ' bundle
  [[ "$bundle" == /* && "${bundle##*/}" == tpnext-node-*.tar.gz && -f "$bundle" ]] ||
    { printf '%s\n' 'Enter the absolute path to the uploaded tpnext-node-*.tar.gz file.' >&2; exit 1; }
  read -r -p 'Is Node on the same VPS as Web? [y/N] > ' colocated
  apt-get update
  apt-get install -y bash curl ca-certificates grep coreutils util-linux tar gzip
  install -d -m 700 /root/tpnext-node
  cd /root/tpnext-node
  chmod 600 -- "$bundle"
  tar -xzf "$bundle"
  bash ./tpnext/install-dependencies.sh
  case "$colocated" in
    y|Y)
      yq -i '
        .trojanpanelnext.mariadb_host = "127.0.0.1" |
        .trojanpanelnext.redis_host = "127.0.0.1" |
        .trojanpanelnext.pki_bundle_dir = "/tpdata/trojan-panel-core/pki-bootstrap"
      ' ./tpnext/node.yaml
      ;;
  esac
  chmod 600 -- ./tpnext/node.yaml
  bash ./tpnext/install-node.sh
)
```

Return to **Server Manage** in the panel and confirm the Node is **online** with mTLS metrics reporting normally.

### 4. Create a proxy node

Open **Node Manage** and create a proxy node. Enter the **public Node domain** reachable by clients, and open the protocol's TCP/UDP port in your firewall (see [Proxy ports and forwarding](docs/port-forwarding_EN.md)).

> **Important tips**
> - **Single-server port**: Avoid port `443` (already used by the Web panel); for example, use `8443` and allow it in your firewall.
> - **Xray inbound tag**: When creating an Xray proxy node, keep the inbound tag as the default `user` (or leave it blank to use the default) so account synchronization loads properly.

### 5. Configure routing rules and import subscription

- **Routing rules (optional, works out of the box)**: The panel unifies legacy subscription templates and node-group routing under **System Config → Routing Rules**. A ready-to-use profile is enabled by default. When needed, you can switch/activate profiles, import `dae` configs, manage the node pool (panel nodes + custom/local nodes), proxy groups, traffic routing rules, DNS split rules, Geo source sync & client base templates, and verify changes with live multi-client preview and the route/DNS simulator.
- **One-click client subscription**: Open **Export Subscription** in the panel and copy the recommended **Smart Subscribe (Auto-detect)** URL (`/api/auth/subscribe/<token>`). The URL serves the full configuration and routing rules for the client's User-Agent.
- **Manual subscription formats**: You can also export for **`Clash / Mihomo`**, **`v2rayN / Xray`** (full routing JSON / standalone routing ruleset / node links only), **`Shadowrocket`**, or **`dae`**. Import the configuration into your client to verify proxy, direct, and block routing.

## Scaling and maintenance

- **Add more Nodes**: Register each additional VPS in the same panel and repeat [Step 2A](#quick-install-separate) and [Step 3](#3-install-node-and-verify-connection).
- **Keep configuration files**: Store `/root/tpnext-web/web.yaml`, each node's `/root/tpnext-node/tpnext/node.yaml`, and the deployment archives privately (`0600`) for future updates and removal.
- **Further reading**: [Complete deployment guide](docs/deployment_EN.md) · [Image updates](docs/deployment_EN.md#updates) · [Removal](docs/deployment_EN.md#removal) · [Port forwarding](docs/port-forwarding_EN.md)

## Project origin

This project is independently maintained from [TrojanPanel](https://github.com/trojanpanel). See [NOTICE.md](NOTICE.md) for attribution.
