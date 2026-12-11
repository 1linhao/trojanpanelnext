# TrojanPanel Next

简体中文 | [English](README_EN.md)

TrojanPanel Next 是支持 Xray、Hysteria2 和 NaiveProxy 的多用户代理管理平台，内置统一**路由规则工作台**与**智能订阅导出**。以下快速部署说明面向预发布版本 **`v1.0.2-rc.13`**。

<a id="quick-install"></a>
## 快速部署

### 准备条件

- **系统环境**：运行 systemd 的 Debian 12/13 或 Ubuntu 22.04/24.04（`amd64` / `arm64`），在 **root Bash** 中执行命令（普通 SSH 用户先运行 `sudo -i`）。
- **域名解析**：准备 1 个**面板域名**和 1 个 **Node 域名**，分别解析到对应 VPS 的公网 IP（单机部署时两个域名解析到同一台 VPS；如有 AAAA 记录也需指向对应 VPS）。

| 部署模式 | 适用场景 | 执行顺序 |
| --- | --- | --- |
| **双机部署** | Web 面板与 Node 代理分机运行 | [步骤 1](#1-安装-web-面板) → [步骤 2A](#quick-install-separate) → [步骤 3](#3-安装-node-并确认上线) → [步骤 4](#4-创建代理节点) → [步骤 5](#5-配置路由规则与导入订阅) |
| **单机部署** | Web 与 Node 运行在同一台 VPS | [前置准备 Node 证书](#单机部署前置准备-node-证书) → [步骤 1](#1-安装-web-面板) → [步骤 2B](#quick-install-colocated) → [步骤 3](#3-安装-node-并确认上线) → [步骤 4](#4-创建代理节点) → [步骤 5](#5-配置路由规则与导入订阅) |

### 单机部署前置：准备 Node 证书

仅单机部署需要。如果宿主机已有匹配的完整证书链与未加密私钥，可直接跳过本步；否则先确认公网可访问 TCP `80` 且未被占用，在 root Bash 中执行以下命令，按提示输入 Node 域名和联系邮箱：

```bash
(
  set -e
  read -r -p 'Node 域名 > ' node_domain
  read -r -p '证书联系邮箱 > ' email
  [[ -n "$node_domain" && -n "$email" ]] ||
    { printf '%s\n' '请填写 Node 域名和证书联系邮箱。' >&2; exit 1; }
  apt-get update
  apt-get install -y certbot
  certbot certonly --standalone --preferred-challenges http \
    --agree-tos --email "$email" --keep-until-expiring \
    --cert-name "tpnext-node-$node_domain" -d "$node_domain"
)
```

签发后的证书链与私钥位于 `/etc/letsencrypt/live/tpnext-node-<Node域名>/`，分别为 `fullchain.pem` 和 `privkey.pem`。若已先安装 Web，后续签发与续期见 [单机证书说明](docs/deployment.md#colocated-node-certificates)。

### 1. 安装 Web 面板

在 Web VPS 开放公网 TCP `80`、`443`，复制整段命令执行，按提示输入**面板域名**和**证书联系邮箱**：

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

安装完成后，用浏览器打开面板域名的 HTTPS 地址，使用初始账户 `sysadmin`、密码 `123456` 登录，并**立即修改默认密码**。

<a id="quick-install-separate"></a>
### 2A. 双机部署：在面板登记远程 Node

1. **配置防火墙**：允许 Node VPS 访问 Web VPS 的 TCP `9507`、`6378`；允许 Web VPS 访问 Node VPS 的 TCP `8100`、`8101`；Node 使用 Caddy 自动签证时对公网开放 TCP `80`。详见 [网络要求](docs/deployment.md#network)。
2. **新增服务器**：打开 **服务器管理 → 新增 Node 服务器**：
   - **服务器名称**：2–20 个字符（如 `HK-Node-1`）
   - **Node 连接地址**：Web 可访问的 Node IP 或域名
   - **gRPC 端口**：`8100`
   - **gRPC 证书域名**：Node 域名
3. **下载部署包**：保存后在自动弹出的 **部署 Node** 向导中，选择 **Caddy 自动签发与续签** 并填写邮箱，**Node 可连接的 Web 地址**填写 Node 可访问的面板域名或 Web 私网地址，点击 **下一步 → 下载部署包**，将 `tpnext-node-*.tar.gz` 上传到 Node VPS 的管理员私有目录（例如 `/root/`）。
   - 若向导已关闭，可在该服务器行点击 **部署 Node**（按钮折叠时先展开 **操作**）重新打开。

<a id="quick-install-colocated"></a>
### 2B. 单机部署：在面板登记本机 Node

1. **配置防火墙**：确保内部端口 TCP `9507`、`6378`、`8100`、`8101` 仅限本机访问，不对外暴露。
2. **新增服务器**：打开 **服务器管理 → 新增 Node 服务器**：
   - **服务器名称**：可填 `本机 Node`
   - **Node 连接地址**：`127.0.0.1`
   - **gRPC 端口**：`8100`
   - **gRPC 证书域名**：Node 公网域名
3. **下载部署包**：保存后在 **部署 Node** 向导中，选择 **使用宿主机现有证书**，填入前置步骤准备的 `fullchain.pem` 与 `privkey.pem` 绝对路径，**Node 可连接的 Web 地址**保留面板域名，点击 **下一步 → 下载部署包**，将 `tpnext-node-*.tar.gz` 上传回这台 VPS 的管理员私有目录（例如 `/root/`）。

### 3. 安装 Node 并确认上线

在存放部署包的 VPS 上执行整段命令，按提示输入部署包的绝对路径；**单机同机部署输入 `y`，双机独立 Node 直接按 Enter**：

```bash
(
  set -e
  umask 077
  read -r -p '部署包的绝对路径 > ' bundle
  [[ "$bundle" == /* && "${bundle##*/}" == tpnext-node-*.tar.gz && -f "$bundle" ]] ||
    { printf '%s\n' '请填写已上传的 tpnext-node-*.tar.gz 绝对路径。' >&2; exit 1; }
  read -r -p 'Node 是否与 Web 在同一台 VPS？[y/N] > ' colocated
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

返回面板 **服务器管理**，确认 Node 状态变为**在线**（mTLS 指标正常采集）。

### 4. 创建代理节点

打开 **节点管理** 新增代理节点，填写客户端可访问的 **Node 公网域名**，并在防火墙开放所选协议对应的 TCP / UDP 端口（详见 [代理端口说明](docs/port-forwarding.md)）。

> **实测避坑提醒**
> - **单机部署端口**：代理端口请避开面板已占用的 `443`（例如使用 `8443` 并开放对应防火墙端口）。
> - **Xray 入站标签**：创建 Xray 代理节点时，入站标签（Tag）请保持默认 `user`（或留空使用默认值），避免自定义标签导致节点账号同步未加载。

### 5. 配置路由规则与导入订阅

- **路由规则（可选，开箱即用）**：面板已将旧版订阅模板与节点组分流整合为 **系统设置 → 路由规则** 工作台，默认即具备可用分流方案。如需自定义，可在工作台中进行多方案切换与激活、一键导入 `dae` 配置、管理节点池（面板节点 + 自定义/本地节点）、代理组、流量路由规则、DNS 分流、Geo 源同步与客户端底座模板，并使用内置实时多端配置预览及路由/DNS 命中模拟器验证效果。
- **一键导入客户端订阅**：在面板打开 **导出订阅**：
  - **推荐**：直接复制 **智能订阅 (自动识别)**（统一地址 `/api/auth/subscribe/<token>`），系统会根据客户端 User-Agent 自动下发对应的完整配置与分流规则；
  - 也可按需手动选择 **`Clash / Mihomo`**、**`v2rayN / Xray`**（完整分流 JSON / 独立路由规则集 / 仅节点链接）、**`Shadowrocket`** 或 **`dae`** 格式，导入客户端后即可验证代理、直连与拦截分流。

## 扩容与维护

- **接入更多 Node**：在同一面板中为每台新 VPS 重复 [步骤 2A](#quick-install-separate) 与 [步骤 3](#3-安装-node-并确认上线) 即可。
- **妥善保存配置文件**：请将 `/root/tpnext-web/web.yaml`、各节点的 `/root/tpnext-node/tpnext/node.yaml` 以及部署包保存在管理员私有目录（权限 `0600`），供后续更新与卸载使用。
- **进阶文档**：[完整部署指南](docs/deployment.md) · [镜像更新](docs/deployment.md#updates) · [卸载步骤](docs/deployment.md#removal) · [代理端口与转发](docs/port-forwarding.md)

## 项目来源

本项目基于 [TrojanPanel](https://github.com/trojanpanel) 独立维护。来源说明见 [NOTICE.md](NOTICE.md)。
