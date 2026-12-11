const http = require('http')
const fs = require('fs')
const pathModule = require('path')
const zlib = require('zlib')
const productVersion = fs.readFileSync(pathModule.join(__dirname, '../public/version'), 'utf8').trim().replace(/^v/, '')

const ok = (data) =>
  JSON.stringify({ code: 20000, type: 'success', message: '', data })
const page = (key, rows) => ({
  [key]: rows,
  pageNum: 1,
  pageSize: 20,
  total: rows.length
})

const account = {
  id: 2,
  username: 'glassdemo',
  email: 'demo@gmail.com',
  roleId: 3,
  roles: ['user'],
  deleted: 0,
  quota: 107374182400,
  download: 12884901888,
  upload: 4294967296,
  expireTime: Date.now() + 30 * 86400000,
  createTime: '2026-08-01T12:00:00+08:00'
}

const accounts = Array.from({ length: 36 }, (_, index) => ({
  ...account,
  id: index + 2,
  username: index === 0 ? account.username : `glassuser${index + 1}`,
  email: index === 0 ? account.email : `user${index + 1}@gmail.com`,
  download: account.download + index * 268435456,
  upload: account.upload + index * 67108864,
  remark: index === 0 ? '续费前联系客户确认套餐。' : index === 1 ? '<img src=x onerror=alert(1)>仅供系统管理员查看' : ''
}))
const accountLoginLimits = new Map(accounts.map((account) => [account.username, {
  failedAttempts: account.id === 2 ? -1 : account.id === 3 ? 4 : 0,
  lockedUntil: account.id === 2 ? Date.now() + 30 * 60000 : 0
}]))

const captchaSvg =
  'data:image/svg+xml;charset=utf-8,' +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="236" height="84" viewBox="0 0 236 84"><path d="M4 62C42 7 76 79 118 28s74 39 114-6" fill="none" stroke="#0a7cff" stroke-opacity=".28" stroke-width="3"/><path d="M8 24l218 42M18 72L216 14" stroke="#8d56d9" stroke-opacity=".2" stroke-width="2"/><text x="118" y="57" text-anchor="middle" font-family="ui-monospace,monospace" font-size="39" font-weight="700" font-style="italic" letter-spacing="10" fill="#1767ba">K7M4</text></svg>'
  )

const logoSvg = Buffer.from(
  '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><text x="32" y="39" text-anchor="middle" font-family="Arial,sans-serif" font-size="22" font-weight="700" fill="#1767ba">TP</text></svg>'
)

const node = {
  id: 1,
  nodeServerId: 1,
  nodeSubId: 1,
  nodeTypeId: 1,
  name: 'Tokyo Reality',
  domain: 'jp.example.com',
  port: 8443,
  externalPort: 443,
  priority: 100,
  clients: ['sing-box', 'clash-meta', 'v2ray', 'shadowrocket'],
  status: 1,
  createTime: '2026-08-01T12:00:00+08:00',
  serverTraffic: {
    period: 'month',
    limitMode: 'combined',
    totalLimit: 1099511627776,
    totalRemaining: 824633720832
  }
}

const nodes = [
  node,
  {
    ...node,
    id: 2,
    nodeServerId: 2,
    nodeSubId: 2,
    name: 'Singapore WebSocket',
    domain: 'sg.example.com',
    port: 8443,
    externalPort: 0,
    priority: 90,
    clients: ['sing-box', 'clash-meta', 'v2ray']
  },
  {
    ...node,
    id: 3,
    nodeServerId: 3,
    nodeSubId: 3,
    nodeTypeId: 5,
    name: 'Frankfurt Hysteria2 High Performance',
    domain: 'de.example.com',
    port: 2443,
    externalPort: 0,
    priority: 80,
    clients: ['sing-box', 'shadowrocket']
  },
  {
    ...node,
    id: 4,
    nodeServerId: 4,
    nodeSubId: 4,
    nodeTypeId: 4,
    name: 'San Francisco NaiveProxy',
    domain: 'us.example.com',
    port: 443,
    externalPort: 0,
    priority: 70,
    clients: ['sing-box', 'v2ray']
  },
  {
    ...node,
    id: 5,
    nodeServerId: 5,
    nodeSubId: 5,
    name: 'Hong Kong VLESS Reality',
    domain: 'hk.example.com',
    port: 10443,
    externalPort: 0,
    priority: 60,
    clients: ['sing-box', 'clash-meta', 'shadowrocket']
  }
]

const nodeServers = [
  { id: 1, name: 'Tokyo', ip: 'jp.example.com', grpcPort: 8100, grpcTLSMode: 'mtls', grpcTLSServerName: 'core-jp.example.com', trafficPeriod: 'month', trafficLimitMode: 'combined', trafficTotalLimit: 1099511627776, trafficUploadLimit: 0, trafficDownloadLimit: 0, status: 1, trojanPanelCoreVersion: '2.3.0', kernelSummary: 'xray 25.8.3' },
  { id: 2, name: 'Singapore', ip: 'sg.example.com', grpcPort: 8101, grpcTLSMode: 'tls', grpcTLSServerName: 'core-sg.example.com', trafficPeriod: 'day', trafficLimitMode: 'separate', trafficTotalLimit: 0, trafficUploadLimit: 322122547200, trafficDownloadLimit: 536870912000, status: 1, trojanPanelCoreVersion: '2.3.0', kernelSummary: 'xray 25.8.3' },
  { id: 3, name: 'Frankfurt', ip: 'de.example.com', grpcPort: 8102, grpcTLSMode: 'mtls', grpcTLSServerName: 'core-de.example.com', trafficPeriod: 'year', trafficLimitMode: 'combined', trafficTotalLimit: 2199023255552, trafficUploadLimit: 0, trafficDownloadLimit: 0, status: 1, trojanPanelCoreVersion: '2.2.9', kernelSummary: 'hysteria2 2.6.3' },
  { id: 4, name: 'San Francisco', ip: 'us.example.com', grpcPort: 8103, grpcTLSMode: 'legacy', grpcTLSServerName: '', trafficPeriod: 'month', trafficLimitMode: 'combined', trafficTotalLimit: 879609302220, trafficUploadLimit: 0, trafficDownloadLimit: 0, status: 0, trojanPanelCoreVersion: '2.2.8', kernelSummary: 'naiveproxy 132.0' },
  { id: 5, name: 'Hong Kong', ip: 'hk.example.com', grpcPort: 8104, grpcTLSMode: 'mtls', grpcTLSServerName: 'core-hk.example.com', trafficPeriod: 'month', trafficLimitMode: 'combined', trafficTotalLimit: 1649267441664, trafficUploadLimit: 0, trafficDownloadLimit: 0, status: 1, trojanPanelCoreVersion: '2.3.0', kernelSummary: 'xray 25.8.3' }
]

// Container state changes only in the local fixture; no host operations run.
const containerStates = new Map(nodeServers.map((server) => [server.id, {
  currentVersion: server.id === 5 ? productVersion : '1.0', job: null, queuedAt: 0,
  outcome: server.id === 2 ? 'failed' : 'succeeded'
}]))
let containerJobId = 0
const containerSnapshot = (id) => {
  const state = containerStates.get(id)
  if (!state) throw new Error('Node server not found')
  if (id === 3) throw new Error('Old Node: upgrade Node and host maintenance service using CLI')
  if (id === 4) throw new Error('Node is offline; restore connectivity before updating')
  if (state.job && ['queued', 'running'].includes(state.job.status)) {
    const elapsed = Date.now() - state.queuedAt
    if (elapsed >= Number(process.env.MOCK_CONTAINER_UPDATE_MS || 5000)) {
      state.job.status = state.outcome
      state.job.finishedAt = new Date().toISOString()
      if (state.outcome === 'succeeded') state.currentVersion = state.job.targetVersion
      else state.job.error = 'Fixture health check failed; previous Agent container restored'
    } else if (elapsed >= 500) {
      state.job.status = 'running'
      state.job.startedAt = new Date(state.queuedAt + 500).toISOString()
    }
  }
  return {
    nodeId: id, currentVersion: state.currentVersion,
    image: `ghcr.io/1linhao/trojanpanelnext-node-agent:${state.currentVersion}`,
    updateSupported: true, targetVersion: productVersion,
    job: state.job ? { ...state.job } : null
  }
}
const startContainerUpdate = (id) => {
  const inventory = containerSnapshot(id)
  if (inventory.job && ['queued', 'running'].includes(inventory.job.status)) throw new Error('Node container update already in progress')
  const state = containerStates.get(id)
  state.queuedAt = Date.now()
  state.job = { id: ++containerJobId, fromVersion: state.currentVersion, targetVersion: productVersion,
    status: 'queued', error: '', startedAt: '', finishedAt: '' }
  return { ...state.job }
}

let serverTrafficDisplay = { enabled: false, serverIds: [] }
const clearedServerTraffic = new Set()
const serverTrafficStatus = (server) => {
  const unlimited = server.trafficPeriod === 'none'
  const usage = [0.18, 0.42, 0.05, 0.73, 0.31]
  const ratio = clearedServerTraffic.has(server.id) ? 0 : usage[(server.id - 1) % usage.length]
  const separate = !unlimited && server.trafficLimitMode === 'separate'
  const combinedUsage = (unlimited ? 107374182400 : server.trafficTotalLimit) * ratio
  const uploadUsed = separate ? Math.round(server.trafficUploadLimit * ratio) : Math.round(combinedUsage * 0.4)
  const downloadUsed = separate ? Math.round(server.trafficDownloadLimit * ratio) : Math.round(combinedUsage * 0.6)
  const totalUsed = uploadUsed + downloadUsed
  const reached = !unlimited && ratio >= 1
  return {
    nodeServerId: server.id,
    nodeServerName: server.name,
    period: server.trafficPeriod,
    limitMode: server.trafficLimitMode,
    uploadUsed,
    downloadUsed,
    totalUsed,
    uploadLimit: server.trafficUploadLimit,
    downloadLimit: server.trafficDownloadLimit,
    totalLimit: server.trafficTotalLimit,
    uploadRemaining: Math.max(0, server.trafficUploadLimit - uploadUsed),
    downloadRemaining: Math.max(0, server.trafficDownloadLimit - downloadUsed),
    totalRemaining: Math.max(0, server.trafficTotalLimit - totalUsed),
    reached
  }
}

const deploymentInfo = (server) => ({
  id: server.id,
  name: server.name,
  ip: server.ip,
  grpcPort: server.grpcPort,
  grpcTlsServerName: server.grpcTlsServerName || server.grpcTLSServerName,
  version: productVersion,
  webHost: 'panel.example.com',
  mariadbHost: 'panel.example.com',
  mariadbUsesWebHost: true,
  mariadbPort: 9507,
  redisHost: 'panel.example.com',
  redisUsesWebHost: true,
  redisPort: 6378,
  docsUrl: `https://github.com/1linhao/trojanpanelnext/blob/v${productVersion}/docs/deployment.md#node-deployment-package`
})

// A real gzip/tar fixture keeps downloads and archive checks exercisable. All
// credentials/CA contents are fixture-only and never copied from live hosts.
const deploymentArchive = (nodeServer, options) => {
  const info = deploymentInfo(nodeServer)
  const entries = {
    'tpnext/': '',
    'tpnext/node.yaml': `trojanpanelnext:\n  release: "${productVersion}"\n  schema_version: 1\n  purpose: node\n  hostname: ${info.grpcTlsServerName}\n  node_server_id: ${info.id}\n  mariadb_host: ${options.webHost}\n  mariadb_password: fixture-only-database-password\n  redis_host: ${options.webHost}\n  redis_password: fixture-only-redis-password\n  node_certificate_mode: ${options.certificateMode}\n`,
    'tpnext/client-ca.crt': '-----BEGIN CERTIFICATE-----\nfixture-only-public-CA\n-----END CERTIFICATE-----\n',
    'tpnext/install-dependencies.sh': '#!/usr/bin/env bash\nprintf "Mock fixture: no host dependency installation is performed.\\n"\n',
    'tpnext/install-node.sh': '#!/usr/bin/env bash\nprintf "Mock fixture: no host installation is performed.\\n"\n',
    'tpnext/README.md': '# Local UI fixture\nThis archive is for UI tests. Do not deploy it.\n\nTarget: root Bash, Debian 12/13 or Ubuntu 22.04/24.04, amd64/arm64, running systemd. HTTPS access to GitHub, GHCR and APT repositories is required. apt-get and dpkg come from the system.\n\n1. Prepare base tools:\n   apt-get update && apt-get install -y bash curl ca-certificates grep coreutils util-linux tar gzip\n2. Transfer the package securely to the target Node, then extract it privately:\n   umask 077 && chmod 600 tpnext-node-' + info.id + '.tar.gz && tar -xzf tpnext-node-' + info.id + '.tar.gz\n3. Install Docker, mikefarah/yq v4, OpenSSL, findutils and awk; Docker must be running before step 4:\n   bash ./tpnext/install-dependencies.sh\n4. Install Node:\n   bash ./tpnext/install-node.sh\n'
  }
  const modes = { 'tpnext/': 0o700, 'tpnext/node.yaml': 0o600, 'tpnext/client-ca.crt': 0o644, 'tpnext/install-dependencies.sh': 0o700, 'tpnext/install-node.sh': 0o700, 'tpnext/README.md': 0o600 }
  const chunks = []
  for (const [name, text] of Object.entries(entries)) {
    const content = Buffer.from(text)
    const header = Buffer.alloc(512)
    header.write(name, 0, 100)
    header.write(modes[name].toString(8).padStart(7, '0') + '\0', 100, 8)
    header.write('0000000\0', 108, 8)
    header.write('0000000\0', 116, 8)
    header.write(content.length.toString(8).padStart(11, '0') + '\0', 124, 12)
    header.write('00000000000\0', 136, 12)
    header.fill(32, 148, 156)
    header.write(name.endsWith('/') ? '5' : '0', 156, 1)
    header.write('ustar\0', 257, 6)
    header.write('00', 263, 2)
    const checksum = header.reduce((sum, byte) => sum + byte, 0)
    header.write(checksum.toString(8).padStart(6, '0') + '\0 ', 148, 8)
    chunks.push(header, content, Buffer.alloc((512 - content.length % 512) % 512))
  }
  return zlib.gzipSync(Buffer.concat([...chunks, Buffer.alloc(1024)]))
}

const routerDefaultTemplates = {
  dae: 'global {\n  log_level: info\n}\nnode {\n{{ nodes }}\n}\ngroup {\n{{ groups }}\n}\nrouting {\n{{ routing }}\n}\n',
  clash: 'mixed-port: 7890\nallow-lan: false\nmode: rule\n{{ body }}\n',
  xray: '{"log":{"loglevel":"warning"}}',
  shadowrocket: '[General]\n{{ general }}\n\n[Proxy]\n{{ nodes }}\n\n[Proxy Group]\n{{ groups }}\n\n[Rule]\n{{ rules }}\n'
}
const routerCustomNodes = []
const routerPanelMeta = new Map()
const routerGeoSources = [
  {
    id: 'loyalsoldier',
    name: 'Loyalsoldier 规则源',
    geosite_dat_url: 'https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat',
    geoip_dat_url: 'https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat',
    geoip_mmdb_url: '',
    sr_ruleset_url_template: '',
    auto_sync_hours: 24,
    last_synced_at: '2026-12-10T10:00:00Z',
    available_geosite_tags: ['cn', 'google', 'category-ads-all'],
    available_geoip_tags: ['cn', 'private']
  }
]
let routerActiveProfileId = 'default'
const routerProfiles = new Map([
  ['default', {
    profile: {
      id: 'default',
      name: '默认路由方案',
      is_active: true,
      use_all_panel_nodes: true,
      geo_source_id: 'loyalsoldier',
      node_ids: [],
      routing_fallback: 'group:default',
      updated_at: '2026-12-10T14:50:00Z'
    },
    groups: [
      {
        id: 'default',
        name: '默认代理',
        strategy: 'url_test',
        matcher_type: 'regex',
        members: '.*',
        test_url: 'https://www.gstatic.com/generate_204',
        interval_sec: 300,
        sort_order: 0
      }
    ],
    routing: [
      {
        id: 'routing-100',
        priority: 100,
        name: '国内直连',
        enabled: true,
        rules: [
          {
            id: 'rule-cn',
            enabled: true,
            note: '大陆域名直连',
            conditions: [{ type: 'geosite', value: 'cn', negate: false }],
            action: 'direct',
            clients: ['all']
          }
        ]
      }
    ],
    dns: {
      upstreams: [
        { id: 'alidns', address: '223.5.5.5' },
        { id: 'googledns', address: 'tcp://8.8.8.8:53' }
      ],
      rules: [],
      fallback_upstream: 'alidns',
      disable_ipv6: true
    },
    templates: []
  }]
])
const allRouterNodes = () => [
  ...nodes.map((n) => {
    const id = `tp-${n.id}`
    const meta = routerPanelMeta.get(id) || { platforms: ['all'], is_local_only: false, enabled: true }
    return {
      id,
      name: n.name,
      source: 'panel',
      panel_node_id: n.id,
      server_name: nodeServers.find((s) => s.id === n.nodeServerId)?.name || '',
      protocol: n.nodeTypeId === 5 ? 'hysteria2' : 'vless',
      server: n.domain,
      port: n.externalPort || n.port,
      params: {},
      ...meta
    }
  }),
  ...routerCustomNodes
]

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://127.0.0.1')
  const path = url.pathname.replace(/^\/api/, '')
  const trafficRankDate = url.searchParams.get('date') || 'total'
  const isUserSession = req.headers.authorization === 'Bearer user-token'
  const isAdminSession = req.headers.authorization === 'Bearer admin-token'
  const isSysadminSession = !isUserSession && !isAdminSession
  const accountForRole = (account) => {
    const result = { ...account }
    if (!isSysadminSession) delete result.remark
    return result
  }
  const isUserLogin = (req.headers.referer || '').startsWith(
    'http://localhost:'
  )
  res.setHeader('Access-Control-Allow-Origin', '*')
  if (path === '/image/logo') {
    res.setHeader('Content-Type', 'image/svg+xml')
    res.setHeader('Content-Length', logoSvg.length)
    res.end(logoSvg)
    return
  }
  res.setHeader('Content-Type', 'application/json; charset=utf-8')

  if (path === '/node/serverTrafficDisplay') {
    if (isUserSession) { res.end(JSON.stringify({ code: 50401, message: 'Administrator required' })); return }
    if (req.method === 'GET') {
      res.end(ok({ ...serverTrafficDisplay, servers: nodeServers.map(({ id, name }) => ({ id, name })) }))
      return
    }
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      try {
        const { enabled, serverIds } = JSON.parse(body)
        if (req.method !== 'POST' || typeof enabled !== 'boolean' || !Array.isArray(serverIds)) {
          throw new Error('Invalid traffic display settings')
        }
        if (serverIds.some((id) => !nodeServers.some((server) => server.id === id))) {
          throw new Error('a selected server does not exist or is being removed')
        }
        serverTrafficDisplay = { enabled, serverIds }
        res.end(ok(null))
      } catch (error) { res.end(JSON.stringify({ code: 50000, message: error.message })) }
    })
    return
  }

  if (path === '/node/serverTrafficSummaries') {
    res.end(ok(nodeServers.filter((server) => serverTrafficDisplay.enabled && serverTrafficDisplay.serverIds.includes(server.id))
      .map((server) => {
        const status = serverTrafficStatus(server)
        const summary = { serverId: server.id, serverName: server.name, period: status.period, totalUsed: status.totalUsed, totalLimit: 0 }
        if (status.period === 'none') return summary
        if (status.limitMode === 'separate') {
          summary.upload = { used: status.uploadUsed, limit: status.uploadLimit }
          summary.download = { used: status.downloadUsed, limit: status.downloadLimit }
        } else {
          summary.totalLimit = status.totalLimit
        }
        return summary
      })))
    return
  }

  if (path === '/container/inventory') {
    if (!isSysadminSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
    try {
      const id = Number(url.searchParams.get('nodeServerId'))
      if (req.method !== 'GET' || !Number.isSafeInteger(id) || id <= 0) throw new Error('Invalid node server ID')
      res.end(ok(containerSnapshot(id)))
    } catch (error) { res.end(JSON.stringify({ code: 50000, type: 'error', message: error.message })) }
    return
  }

  if (path === '/container/update') {
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      if (!isSysadminSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
      try {
        const params = JSON.parse(body || '{}')
        if (req.method !== 'POST' || Object.keys(params).length !== 1 || !Number.isSafeInteger(params.nodeServerId) || params.nodeServerId <= 0) throw new Error('Only a valid node server ID is accepted')
        res.end(ok(startContainerUpdate(params.nodeServerId)))
      } catch (error) { res.end(JSON.stringify({ code: 50000, type: 'error', message: error.message })) }
    })
    return
  }

  if (path.startsWith('/system/router/')) {
    if (!isSysadminSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
    const sub = path.slice('/system/router/'.length)
    if (req.method === 'GET' && sub === 'bootstrap') {
      res.end(ok({
        profiles: Array.from(routerProfiles.values()).map((entry) => ({
          ...entry.profile,
          is_active: entry.profile.id === routerActiveProfileId
        })),
        active_profile_id: routerActiveProfileId,
        nodes: allRouterNodes(),
        geo_sources: routerGeoSources,
        default_templates: routerDefaultTemplates
      }))
      return
    }
    if (req.method === 'GET' && sub === 'profile') {
      const id = url.searchParams.get('id') || routerActiveProfileId
      const found = routerProfiles.get(id)
      if (!found) { res.end(JSON.stringify({ code: 50000, message: 'Profile not found' })); return }
      res.end(ok({
        ...found,
        profile: { ...found.profile, is_active: found.profile.id === routerActiveProfileId },
        nodes: allRouterNodes(),
        default_templates: routerDefaultTemplates
      }))
      return
    }
    if (req.method === 'GET' && sub === 'geoSource/tags') {
      const id = url.searchParams.get('id')
      const q = (url.searchParams.get('q') || '').toLowerCase()
      const src = routerGeoSources.find((g) => g.id === id)
      const geosite = (src?.available_geosite_tags || []).filter((t) => !q || t.includes(q))
      const geoip = (src?.available_geoip_tags || []).filter((t) => !q || t.includes(q))
      res.end(ok({ geosite, geoip }))
      return
    }
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      try {
        const data = JSON.parse(body || '{}')
        if (sub === 'profile/save') {
          const id = data.profile?.id
          if (!id) throw new Error('Missing profile id')
          if (data.profile.is_active) routerActiveProfileId = id
          const saved = {
            ...data,
            profile: { ...data.profile, is_active: id === routerActiveProfileId, updated_at: new Date().toISOString() }
          }
          routerProfiles.set(id, saved)
          res.end(ok({ ...saved, nodes: allRouterNodes(), default_templates: routerDefaultTemplates }))
          return
        }
        if (sub === 'profile/activate') {
          if (!routerProfiles.has(data.id)) throw new Error('Profile not found')
          routerActiveProfileId = data.id
          res.end(ok({ active_profile_id: routerActiveProfileId }))
          return
        }
        if (sub === 'profile/delete') {
          if (data.id === routerActiveProfileId || routerProfiles.size <= 1) throw new Error('Cannot delete active or last profile')
          routerProfiles.delete(data.id)
          res.end(ok(null))
          return
        }
        if (sub === 'node/save') {
          if (data.source === 'panel' || String(data.id || '').startsWith('tp-')) {
            routerPanelMeta.set(data.id, { platforms: data.platforms || ['all'], is_local_only: Boolean(data.is_local_only), enabled: data.enabled !== false })
          } else {
            const idx = routerCustomNodes.findIndex((n) => n.id === data.id)
            if (idx >= 0) routerCustomNodes[idx] = { ...data, source: 'custom' }
            else routerCustomNodes.push({ ...data, source: 'custom' })
          }
          res.end(ok(data))
          return
        }
        if (sub === 'node/delete') {
          const idx = routerCustomNodes.findIndex((n) => n.id === data.id)
          if (idx >= 0) routerCustomNodes.splice(idx, 1)
          res.end(ok(null))
          return
        }
        if (sub === 'geoSource/save') {
          const idx = routerGeoSources.findIndex((g) => g.id === data.id)
          if (idx >= 0) Object.assign(routerGeoSources[idx], data)
          else routerGeoSources.push({ ...data, last_synced_at: null, available_geosite_tags: [], available_geoip_tags: [] })
          res.end(ok(routerGeoSources.find((g) => g.id === data.id)))
          return
        }
        if (sub === 'geoSource/delete') {
          const idx = routerGeoSources.findIndex((g) => g.id === data.id)
          if (idx >= 0) routerGeoSources.splice(idx, 1)
          res.end(ok(null))
          return
        }
        if (sub === 'geoSource/sync') {
          const src = routerGeoSources.find((g) => g.id === data.id)
          if (!src) throw new Error('Geo source not found')
          src.last_synced_at = new Date().toISOString()
          src.available_geosite_tags = ['cn', 'google', 'category-ads-all']
          src.available_geoip_tags = ['cn', 'private']
          res.end(ok({ geo_source: src, geosite_tags_count: src.available_geosite_tags.length, geoip_tags_count: src.available_geoip_tags.length }))
          return
        }
        if (sub === 'importDae') {
          const id = data.profile_id || 'default'
          const baseEntry = routerProfiles.get('default')
          const imported = {
            ...baseEntry,
            profile: { ...baseEntry.profile, id, name: data.name || id, is_active: id === routerActiveProfileId }
          }
          routerProfiles.set(id, imported)
          res.end(ok({ draft_ir: { ...imported, nodes: allRouterNodes(), default_templates: routerDefaultTemplates }, warnings: [] }))
          return
        }
        if (sub === 'preview') {
          const target = data.target || 'clash'
          res.end(ok({
            content: `# mock preview for ${target} (${data.platform || 'linux'})\nmode: rule\n`,
            media_type: target === 'xray' || target === 'v2ray-rules' ? 'application/json' : 'text/plain',
            valid: true,
            validation_errors: [],
            validation_diagnostics: [],
            warnings: []
          }))
          return
        }
        if (sub === 'simulate') {
          const domain = data.flow?.domain || ''
          const isCn = domain.endsWith('.cn') || domain.includes('baidu')
          res.end(ok({
            routing: isCn ? { action: 'direct', group_id: 'routing-100', rule_id: 'rule-cn' } : { action: 'group:default', group_id: null, rule_id: null },
            dns: { action: isCn ? 'alidns' : 'googledns', group_id: null, rule_id: null }
          }))
          return
        }
        res.end(JSON.stringify({ code: 50000, message: `Unknown router endpoint: ${sub}` }))
      } catch (e) { res.end(JSON.stringify({ code: 50000, message: e.message })) }
    })
    return
  }

  if (path === '/__fixture/accountLoginLimit') {
    if (!isSysadminSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
    const target = accounts.find((account) => account.id === Number(url.searchParams.get('id')))
    if (!target) { res.end(JSON.stringify({ code: 50000, message: 'Account not found' })); return }
    res.end(ok({ id: target.id, ...accountLoginLimits.get(target.username) }))
    return
  }

  if (path === '/account/resetAccountLoginLimit') {
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      let params
      try { params = JSON.parse(body || '{}') } catch (_) {
        res.end(JSON.stringify({ code: 50000, message: 'Invalid request JSON' })); return
      }
      if (!isSysadminSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
      const target = accounts.find((account) => account.id === params.id)
      if (req.method !== 'POST' || !Number.isSafeInteger(params.id) || params.id <= 0 || Object.keys(params).length !== 1 || !target) {
        res.end(JSON.stringify({ code: 50000, message: 'Invalid account ID' })); return
      }
      if (process.env.MOCK_LOGIN_LIMIT_RESET_ERROR) {
        res.end(JSON.stringify({ code: 50000, message: process.env.MOCK_LOGIN_LIMIT_RESET_ERROR })); return
      }
      accountLoginLimits.set(target.username, { failedAttempts: 0, lockedUntil: 0 })
      res.end(ok(null))
    })
    return
  }

  if (path === '/account/updateAccountById') {
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      let params
      try { params = JSON.parse(body || '{}') } catch (_) {
        res.end(JSON.stringify({ code: 50000, message: 'Invalid request JSON' })); return
      }
      if (!isSysadminSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
      const existing = accounts.find((account) => account.id === params.id)
      if (!existing) { res.end(JSON.stringify({ code: 50000, message: 'Account not found' })); return }
      if (params.remark !== undefined && params.remark !== null && (typeof params.remark !== 'string' || Array.from(params.remark).length > 500)) {
        res.end(JSON.stringify({ code: 50000, message: 'Remark must not exceed 500 characters' })); return
      }
      const changes = { ...params }
      if (changes.remark === undefined || changes.remark === null) delete changes.remark
      if (changes.quota > 0) changes.quota *= 1048576
      Object.assign(existing, changes)
      res.end(ok(null))
    })
    return
  }

  if (path === '/node/createNode' || path === '/node/updateNodeById') {
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      let params
      try { params = JSON.parse(body || '{}') } catch (_) {
        res.end(JSON.stringify({ code: 50000, message: 'Invalid request JSON' })); return
      }
      if (isUserSession) { res.end(JSON.stringify({ code: 50401, message: 'Administrator required' })); return }
      if (path === '/node/createNode') {
        const created = { ...params, id: Math.max(0, ...nodes.map((node) => node.id)) + 1, status: 1 }
        nodes.push(created)
      } else {
        const existing = nodes.find((node) => node.id === params.id)
        if (!existing) { res.end(JSON.stringify({ code: 50000, message: 'Node not found' })); return }
        Object.assign(existing, params)
      }
      res.end(ok(null))
    })
    return
  }

  if (path === '/nodeServer/resetNodeServerTraffic') {
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      let params
      try { params = JSON.parse(body || '{}') } catch (_) {
        res.end(JSON.stringify({ code: 50000, message: 'Invalid request JSON' })); return
      }
      if (isUserSession) { res.end(JSON.stringify({ code: 50401, message: 'Administrator required' })); return }
      if (req.method !== 'POST' || !Number.isSafeInteger(params.id) || !nodeServers.some((server) => server.id === params.id)) {
        res.end(JSON.stringify({ code: 50000, message: 'Node server not found' })); return
      }
      const deletedRows = clearedServerTraffic.has(params.id) ? 0 : 24
      clearedServerTraffic.add(params.id)
      res.end(ok({ deletedRows }))
    })
    return
  }

  if (path === '/nodeServer/createNodeServer' || path === '/nodeServer/downloadDeployment') {
    let body = ''
    req.on('data', (chunk) => { body += chunk })
    req.on('end', () => {
      let params
      try { params = JSON.parse(body || '{}') } catch (_) {
        res.end(JSON.stringify({ code: 50000, message: 'Invalid request JSON' })); return
      }
      if (isUserSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
      if (path === '/nodeServer/createNodeServer') {
        const created = { ...params, id: Math.max(0, ...nodeServers.map((server) => server.id)) + 1, status: 0, grpcTlsMode: 'mtls' }
        nodeServers.push(created)
        res.end(ok({ id: created.id, name: created.name, ip: created.ip, grpcPort: created.grpcPort, grpcTlsServerName: created.grpcTlsServerName }))
        return
      }
      const nodeServer = nodeServers.find((server) => server.id === params.id)
      if (!nodeServer) { res.end(JSON.stringify({ code: 50000, message: 'Node server not found' })); return }
      if (process.env.MOCK_DEPLOYMENT_DOWNLOAD_ERROR) {
        res.end(JSON.stringify({ code: 50000, message: process.env.MOCK_DEPLOYMENT_DOWNLOAD_ERROR })); return
      }
      const archive = deploymentArchive(nodeServer, params)
      res.setHeader('Content-Type', 'application/gzip')
      res.setHeader('Content-Disposition', `attachment; filename=tpnext-node-${nodeServer.id}.tar.gz`)
      res.setHeader('Content-Length', archive.length)
      res.end(archive)
    })
    return
  }
  if (path === '/nodeServer/deployment') {
    if (isUserSession) { res.end(JSON.stringify({ code: 50401, message: 'System administrator required' })); return }
    const nodeServer = nodeServers.find((server) => server.id === Number(url.searchParams.get('id')))
    if (!nodeServer) { res.end(JSON.stringify({ code: 50000, message: 'Node server not found' })); return }
    res.end(ok(deploymentInfo(nodeServer)))
    return
  }

  const selectedNode = nodes.find((node) => node.id === Number(url.searchParams.get('id'))) || node
  const responses = {
    '/auth/setting': {
      registerEnable: 1,
      registerQuota: 10240,
      registerExpireDays: 30,
      trafficRankEnable: 1,
      captchaEnable: 1,
      emailEnable: 0,
      systemName: 'Trojan Panel'
    },
    '/auth/generateCaptcha/': { captchaId: 'mock', captchaImg: captchaSvg },
    '/auth/generateCaptcha': { captchaId: 'mock', captchaImg: captchaSvg },
    '/auth/login': { token: isUserLogin ? 'user-token' : 'mock-token' },
    '/auth/register': null,
    '/account/getAccountInfo': isUserSession
      ? { id: account.id, username: account.username, roles: account.roles }
      : isAdminSession ? { id: 3, username: 'administrator', roles: ['admin', 'user'] } : {
          id: 1,
          username: 'sysadmin',
          roles: ['sysadmin', 'admin', 'user']
        },
    '/account/logout': null,
    '/account/selectAccountPage': page('accounts', accounts.map(accountForRole)),
    '/account/selectAccountById': accountForRole(accounts.find((account) => account.id === Number(url.searchParams.get('id'))) || accounts[0]),
    '/account/exportOptions': [
      {
        id: 'auto',
        name: '智能订阅 (自动识别)',
        templates: [{ id: 'default', name: '按客户端 UA 自动下发' }],
        formats: ['link', 'qrcode']
      },
      {
        id: 'clash',
        name: 'Clash / Mihomo',
        templates: [{ id: 'default', name: '完整分流配置 (YAML)' }],
        formats: ['link', 'file', 'qrcode']
      },
      {
        id: 'xray',
        name: 'v2rayN / Xray',
        templates: [
          { id: 'default', name: '完整分流配置 (JSON)' },
          { id: 'v2ray-rules', name: '独立路由规则集 (Rules JSON)' },
          { id: 'v2ray-links', name: '仅节点分享链接 (Base64)' }
        ],
        formats: ['link', 'file', 'qrcode']
      },
      {
        id: 'shadowrocket',
        name: 'Shadowrocket',
        templates: [{ id: 'default', name: '完整分流配置 (.conf)' }],
        formats: ['link', 'file', 'qrcode']
      },
      {
        id: 'dae',
        name: 'dae',
        templates: [{ id: 'default', name: '完整分流配置 (.dae)' }],
        formats: ['link', 'file']
      }
    ],
    '/role/selectRoleList': [
      { id: 1, name: 'sysadmin', desc: 'System Admin' },
      { id: 2, name: 'admin', desc: 'Admin' },
      { id: 3, name: 'user', desc: 'User' }
    ],
    '/dashboard/panelGroup': {
      quota: -1,
      residualFlow: -1,
      nodeCount: nodes.length,
      expireTime: 4078656000000,
      accountCount: accounts.length,
      cpuUsed: 28,
      memUsed: 43,
      diskUsed: 37,
      resetDownloadAndUploadMonth: 1
    },
    '/dashboard/trafficRank': [
      {
        username: `rank-${trafficRankDate}`,
        upload: 4294967296,
        download: 12884901888,
        trafficUsed: 17179869184
      }
    ],
    '/dashboard/serverTrafficUsage': {
      rows: nodeServers.map((item, index) => ({
          nodeServerId: item.id,
          nodeServerName: item.name,
          upload: 7516192768 + index * 1073741824,
          download: 19327352832 + index * 2147483648,
          total: 26843545600 + index * 3221225472
      })),
      pageNum: 1,
      pageSize: 20,
      total: nodeServers.length
    },
    '/dashboard/serverTrafficUserUsage': {
      rows: [
        {
          accountId: 2,
          username: 'glassdemo',
          upload: 4294967296,
          download: 12884901888,
          total: 17179869184
        },
        {
          accountId: 3,
          username: 'aurora',
          upload: 2147483648,
          download: 4294967296,
          total: 6442450944
        },
        {
          accountId: 4,
          username: 'seaglass',
          upload: 1073741824,
          download: 2147483648,
          total: 3221225472
        }
      ],
      pageNum: 1,
      pageSize: 20,
      total: 3
    },
    '/node/selectNodePage': page('nodes', nodes),
    '/node/selectNodeById': Object.assign({
      password: 'demo',
      uuid: '00000000-0000-0000-0000-000000000000',
      alterId: 0,
      xrayProtocol: 'vless',
      xraySettingsEntity: {
        fallbacks: [],
        network: 'tcp',
        accounts: [],
        udp: true
      },
      xrayStreamSettingsEntity: {
        network: 'tcp',
        security: 'reality',
        tlsSettings: {},
        realitySettings: {
          dest: 'www.apple.com:443',
          xver: 0,
          serverNames: ['www.apple.com'],
          fingerprint: 'chrome',
          privateKey: 'mock',
          shortIds: ['abcd'],
          spiderX: '/'
        },
        wsSettings: { path: '/', headers: {} }
      }
    }, selectedNode),
    '/node/selectNodeInfo': Object.assign({
      password: 'demo',
      uuid: '00000000-0000-0000-0000-000000000000',
      xrayProtocol: 'vless',
      xraySettingsEntity: { fallbacks: [] },
      xrayStreamSettingsEntity: {
        network: 'tcp',
        security: 'reality',
        tlsSettings: {},
        realitySettings: {},
        wsSettings: {}
      }
    }, selectedNode),
    '/node/nodeDefault': {
      publicKey: 'mock-public',
      privateKey: 'mock-private',
      shortId: 'abcd1234',
      spiderX: '/'
    },
    '/nodeType/selectNodeTypeList': [
      { id: 1, name: 'xray' },
      { id: 2, name: 'trojan-go' },
      { id: 3, name: 'hysteria' },
      { id: 4, name: 'naiveproxy' },
      { id: 5, name: 'hysteria2' }
    ],
    '/nodeServer/selectNodeServerList': nodeServers.map(({ id, name }) => ({ id, name })),
    '/nodeServer/selectNodeServerPage': page(
      'nodeServers',
      nodeServers.map((server) => ({ ...server, trafficStatus: serverTrafficStatus(server) }))
    ),
    '/nodeServer/selectNodeServerById': Object.assign({}, nodeServers[0], { trafficStatus: serverTrafficStatus(nodeServers[0]) }),
    '/nodeServer/nodeServerState': { cpuUsed: 28, memUsed: 43, diskUsed: 37 },
    '/kernel/releases': {
      releases: [
        { version: '25.8.3', channel: 'stable' },
        { version: '25.7.26', channel: 'stable' }
      ]
    },
    '/kernel/inventory': {
      os: 'linux',
      arch: 'amd64',
      kernels: [
        { kernel: 1, supported: true, currentVersion: '25.8.3', currentSha256: 'mock-xray', inUse: true, versions: [] },
        { kernel: 2, supported: true, currentVersion: '2.6.3', currentSha256: 'mock-hysteria2', inUse: false, versions: [] }
      ]
    },
    '/kernel/selectTaskPage': page('tasks', []),
    '/emailRecord/selectEmailRecordPage': page('emailRecords', []),
    '/system/selectSystemByName': {
      id: 1,
      registerEnable: 1,
      registerQuota: 10240,
      registerExpireDays: 30,
      resetDownloadAndUploadMonth: 0,
      trafficRankEnable: 1,
      captchaEnable: 1,
      expireWarnEnable: 0,
      expireWarnDay: 0,
      emailEnable: 0,
      emailHost: '',
      emailPort: 25,
      emailUsername: '',
      emailPassword: '',
      systemName: 'Trojan Panel',
      clashRule: '',
      singBoxTun: '{}',
      singBoxOutbound: '{}',
      xrayTemplate: '{}',
      clashTemplateName: 'Default',
      singBoxTunTemplateName: 'TUN',
      singBoxOutboundTemplateName: 'Outbound',
      xrayTemplateName: 'Default'
    }
  }

  const data = Object.prototype.hasOwnProperty.call(responses, path)
    ? responses[path]
    : null
  res.end(ok(data))
})

const port = Number(process.env.MOCK_API_PORT || 8081)
server.listen(port, '127.0.0.1', () => {
  process.stdout.write(`Mock API listening on http://127.0.0.1:${port}\n`)
})
