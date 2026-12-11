export const CLIENT_OPTIONS = [
  { value: 'dae', label: 'dae', desc: 'Linux eBPF 透明代理' },
  { value: 'clash', label: 'Clash / Mihomo', desc: 'Clash Verge / FlClash / Mihomo' },
  { value: 'xray', label: 'Xray / v2ray', desc: 'v2rayN / v2rayNG 完整配置' },
  { value: 'shadowrocket', label: 'Shadowrocket', desc: 'iOS 小火箭配置文件' }
]

export const TARGET_OPTIONS = [
  { value: 'clash', label: 'Clash / Mihomo', shortLabel: 'Clash', ext: 'yaml', defaultPlatform: 'linux', desc: 'Clash Verge / Mihomo YAML' },
  { value: 'xray', label: 'Xray 完整配置', shortLabel: 'Xray', ext: 'json', defaultPlatform: 'linux', desc: 'Xray JSON 多节点数组' },
  { value: 'v2ray-rules', label: 'v2ray 独立规则', shortLabel: 'v2ray规则', ext: 'json', defaultPlatform: 'windows', desc: 'v2rayN / v2rayNG RulesItem JSON' },
  { value: 'v2ray-links', label: '裸节点订阅', shortLabel: '裸链接', ext: 'txt', defaultPlatform: 'android', desc: 'Base64 编码节点 URI 列表' },
  { value: 'dae', label: 'dae 配置', shortLabel: 'dae', ext: 'dae', defaultPlatform: 'linux', desc: 'Linux 透明代理完整配置' },
  { value: 'shadowrocket', label: 'Shadowrocket', shortLabel: '小火箭', ext: 'conf', defaultPlatform: 'ios', desc: 'iOS Shadowrocket .conf' }
]

export const PLATFORM_OPTIONS = [
  { value: 'linux', label: 'Linux' },
  { value: 'windows', label: 'Windows' },
  { value: 'android', label: 'Android' },
  { value: 'ios', label: 'iOS' }
]

export const PROTOCOL_OPTIONS = [
  { value: 'vless', label: 'VLESS' },
  { value: 'trojan', label: 'Trojan' },
  { value: 'vmess', label: 'VMess' },
  { value: 'hysteria2', label: 'Hysteria2' },
  { value: 'ss', label: 'Shadowsocks' },
  { value: 'socks5', label: 'SOCKS5' },
  { value: 'http', label: 'HTTP' },
  { value: 'wireguard', label: 'WireGuard' }
]

export const STRATEGY_OPTIONS = [
  { value: 'url_test', label: '延迟优选 (url_test)', desc: '自动测速选择最低延迟节点' },
  { value: 'select', label: '手动选择 (select)', desc: '由用户手动指定出口节点' },
  { value: 'fallback', label: '故障转移 (fallback)', desc: '按顺序优先使用首个可用节点' },
  { value: 'load_balance', label: '负载均衡 (load_balance)', desc: '将流量分散到组内多个节点' }
]

export const CONDITION_TYPE_OPTIONS = [
  { value: 'domain_suffix', label: '域名后缀', placeholder: 'google.com, github.com' },
  { value: 'domain_full', label: '完整域名', placeholder: 'api.example.com' },
  { value: 'domain_keyword', label: '域名关键词', placeholder: 'openai, claude' },
  { value: 'domain_regex', label: '域名正则', placeholder: '^ad\\..*\\.example\\.com$' },
  { value: 'geosite', label: 'GeoSite 标签', placeholder: 'cn, geolocation-!cn, category-ads-all' },
  { value: 'ip_cidr', label: 'IP / CIDR', placeholder: '192.168.0.0/16, 10.0.0.0/8' },
  { value: 'geoip', label: 'GeoIP 标签', placeholder: 'cn, private' },
  { value: 'ip_version', label: 'IP 版本', placeholder: '4 或 6' },
  { value: 'l4_proto', label: '传输协议', placeholder: 'tcp, udp' },
  { value: 'dst_port', label: '目标端口', placeholder: '443, 80, 1000-2000' },
  { value: 'process_name', label: '进程名 / 包名', placeholder: 'curl 或 com.example.app' }
]

export const DNS_CONDITION_TYPE_OPTIONS = [
  { value: 'geosite', label: 'GeoSite 标签', placeholder: 'cn, category-ads-all' },
  { value: 'domain_suffix', label: '域名后缀', placeholder: 'cn, baidu.com' },
  { value: 'domain_full', label: '完整域名', placeholder: 'dns.google' },
  { value: 'domain_keyword', label: '域名关键词', placeholder: 'google' },
  { value: 'domain_regex', label: '域名正则', placeholder: '^.*\\.local$' },
  { value: 'qtype', label: 'DNS 查询类型', placeholder: 'AAAA, HTTPS, A' }
]

export const DNS_UPSTREAM_PRESETS = [
  { id: 'alidns', address: '223.5.5.5', label: '阿里 DNS' },
  { id: 'dnspod', address: '119.29.29.29', label: '腾讯 DNSPod' },
  { id: 'alidoh', address: 'https://dns.alidns.com/dns-query', label: '阿里 DoH' },
  { id: 'googledns', address: 'tcp://8.8.8.8:53', label: 'Google TCP' },
  { id: 'cloudflare', address: 'https://1.1.1.1/dns-query', label: 'Cloudflare DoH' },
  { id: 'cf_dot', address: 'tls://1.1.1.1:853', label: 'Cloudflare DoT' }
]

export const TEMPLATE_VARIABLES = {
  dae: [
    { name: '{{ nodes }}', desc: '节点定义行' },
    { name: '{{ groups }}', desc: '代理组定义块' },
    { name: '{{ upstreams }}', desc: 'DNS 上游列表' },
    { name: '{{ dns_rules }}', desc: 'DNS 分流规则与 fallback' },
    { name: '{{ routing }}', desc: '路由规则与 fallback' }
  ],
  clash: [
    { name: '{{ body }}', desc: 'proxies / proxy-groups / geox-url / dns / rules YAML' }
  ],
  xray: [
    { name: '{{ body }}', desc: '占位符或含 log / inbounds 的 JSON 覆盖对象' }
  ],
  shadowrocket: [
    { name: '{{ general }}', desc: 'update-url / ipv6 / dns-server 配置' },
    { name: '{{ nodes }}', desc: '代理节点列表' },
    { name: '{{ groups }}', desc: '策略组列表' },
    { name: '{{ rules }}', desc: '路由规则与 FINAL' }
  ]
}

export const FALLBACK_DEFAULT_TEMPLATES = {
  dae: `global {\n  log_level: info\n  tproxy_port: 12345\n  dial_mode: ip\n}\nnode {\n{{ nodes }}\n}\ngroup {\n{{ groups }}\n}\ndns {\n  upstream {\n{{ upstreams }}\n  }\n  routing {\n    request {\n{{ dns_rules }}\n    }\n    response {\n      fallback: accept\n    }\n  }\n}\nrouting {\n{{ routing }}\n}\n`,
  clash: `mixed-port: 7890\nallow-lan: false\nmode: rule\nlog-level: info\n{{ body }}\n`,
  xray: `{\n  "log": {\n    "loglevel": "warning"\n  }\n}\n`,
  shadowrocket: `[General]\n{{ general }}\n\n[Proxy]\n{{ nodes }}\n\n[Proxy Group]\n{{ groups }}\n\n[Rule]\n{{ rules }}\n`
}

export const ID_PATTERN = /^[a-zA-Z0-9_-][a-zA-Z0-9_.-]*$/

export function deepClone(value) {
  return JSON.parse(JSON.stringify(value))
}

export function slugifyId(input, fallbackPrefix = 'item') {
  const cleaned = String(input || '')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_.-]+/g, '-')
    .replace(/^[^a-z0-9_-]+/, '')
    .replace(/-+/g, '-')
    .replace(/-$/, '')
  return cleaned || `${fallbackPrefix}-${Math.random().toString(36).slice(2, 7)}`
}

export function uniqueId(base, existing = []) {
  const set = new Set(existing)
  const clean = slugifyId(base)
  if (!set.has(clean)) return clean
  let i = 2
  while (set.has(`${clean}-${i}`)) i += 1
  return `${clean}-${i}`
}

export function moveItem(items, fromIndex, toIndex) {
  if (toIndex < 0 || toIndex >= items.length || fromIndex === toIndex) return items
  const next = items.slice()
  const [moved] = next.splice(fromIndex, 1)
  next.splice(toIndex, 0, moved)
  return next
}

export function isPanelNode(node) {
  return Boolean(node && (node.source === 'panel' || String(node.id || '').startsWith('tp-')))
}

export function formatActionLabel(action, groups = [], nodes = []) {
  if (!action) return '未设置'
  if (action === 'direct') return '直连 (direct)'
  if (action === 'must_direct') return '强制直连 (must_direct)'
  if (action === 'block') return '拦截 (block)'
  if (action.startsWith('group:')) {
    const id = action.slice(6)
    const found = groups.find((g) => g.id === id)
    return found ? `代理组: ${found.name} (${id})` : `代理组: ${id}`
  }
  if (action.startsWith('node:')) {
    const id = action.slice(5)
    const found = nodes.find((n) => n.id === id)
    return found ? `节点: ${found.name} (${id})` : `节点: ${id}`
  }
  return action
}

export function formatSyncTime(iso) {
  if (!iso) return '从未同步'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return String(iso)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

export function decodeBase64Safe(value) {
  try {
    const bin = atob(String(value || '').trim())
    const bytes = Uint8Array.from(bin, (ch) => ch.charCodeAt(0))
    return new TextDecoder().decode(bytes)
  } catch (_) {
    return String(value || '')
  }
}

export function normalizeDraft(raw) {
  const src = raw || {}
  const profile = {
    id: 'default',
    name: '默认路由方案',
    is_active: false,
    use_all_panel_nodes: true,
    geo_source_id: null,
    node_ids: [],
    routing_fallback: 'group:default',
    updated_at: '',
    ...(src.profile || {})
  }
  if (!Array.isArray(profile.node_ids)) profile.node_ids = []
  if (profile.geo_source_id === '') profile.geo_source_id = null
  if (typeof profile.use_all_panel_nodes !== 'boolean') profile.use_all_panel_nodes = true

  const dnsRaw = src.dns || {}
  const dns = {
    upstreams: Array.isArray(dnsRaw.upstreams) ? dnsRaw.upstreams : [],
    rules: Array.isArray(dnsRaw.rules)
      ? dnsRaw.rules.map((group) => ({
          id: group.id || uniqueId('dns-group'),
          priority: Number.isFinite(Number(group.priority)) ? Number(group.priority) : 10,
          name: group.name || '',
          enabled: group.enabled !== false,
          rules: Array.isArray(group.rules)
            ? group.rules.map((rule) => ({
                id: rule.id || uniqueId('dns-rule'),
                enabled: rule.enabled !== false,
                conditions: Array.isArray(rule.conditions) ? rule.conditions : [],
                action: rule.action || 'as-is'
              }))
            : []
        }))
      : [],
    fallback_upstream: dnsRaw.fallback_upstream || null,
    disable_ipv6: Boolean(dnsRaw.disable_ipv6)
  }

  const routing = Array.isArray(src.routing)
    ? src.routing.map((group) => ({
        id: group.id || uniqueId('routing-group'),
        priority: Number.isFinite(Number(group.priority)) ? Number(group.priority) : 100,
        name: group.name || '',
        enabled: group.enabled !== false,
        rules: Array.isArray(group.rules)
          ? group.rules.map((rule) => ({
              id: rule.id || uniqueId('rule'),
              enabled: rule.enabled !== false,
              note: rule.note || '',
              conditions: Array.isArray(rule.conditions) ? rule.conditions : [],
              action: rule.action || 'direct',
              clients: Array.isArray(rule.clients) && rule.clients.length ? rule.clients : ['all']
            }))
          : []
      }))
    : []

  const groups = Array.isArray(src.groups)
    ? src.groups.map((g, index) => ({
        id: g.id || uniqueId('group'),
        name: g.name || '',
        strategy: g.strategy || 'url_test',
        matcher_type: g.matcher_type || 'regex',
        members:
          g.matcher_type === 'explicit'
            ? Array.isArray(g.members)
              ? g.members
              : []
            : typeof g.members === 'string'
              ? g.members
              : '.*',
        test_url: g.test_url || 'https://www.gstatic.com/generate_204',
        interval_sec: Number(g.interval_sec) || 300,
        sort_order: Number.isFinite(Number(g.sort_order)) ? Number(g.sort_order) : index
      }))
    : []

  const templates = Array.isArray(src.templates)
    ? src.templates.map((t) => ({
        client_type: t.client_type,
        template_content: t.template_content || '',
        enabled: Boolean(t.enabled)
      }))
    : []

  const nodes = Array.isArray(src.nodes) ? src.nodes : []

  return {
    profile,
    nodes,
    groups,
    routing,
    dns,
    templates
  }
}

export function createNewProfileDraft(id, name) {
  return normalizeDraft({
    profile: {
      id,
      name,
      is_active: false,
      use_all_panel_nodes: true,
      geo_source_id: null,
      node_ids: [],
      routing_fallback: 'group:default',
      updated_at: new Date().toISOString()
    },
    nodes: [],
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
    routing: [],
    dns: {
      upstreams: [
        { id: 'alidns', address: '223.5.5.5' },
        { id: 'googledns', address: 'tcp://8.8.8.8:53' }
      ],
      rules: [],
      fallback_upstream: 'alidns',
      disable_ipv6: false
    },
    templates: []
  })
}

export function syncEffectiveNodes(draft, allNodes) {
  if (!draft) return []
  const nodeIds = new Set(draft.profile.node_ids || [])
  const useAllPanel = Boolean(draft.profile.use_all_panel_nodes)
  return (allNodes || []).filter((node) => {
    if (isPanelNode(node)) {
      return useAllPanel ? node.enabled !== false : nodeIds.has(node.id)
    }
    return nodeIds.has(node.id)
  })
}

function decodeBase64Url(input) {
  const normalized = String(input || '').replace(/-/g, '+').replace(/_/g, '/')
  const padded = normalized + '='.repeat((4 - (normalized.length % 4)) % 4)
  const bin = atob(padded)
  const bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0))
  return new TextDecoder().decode(bytes)
}

export function parseProxyUri(rawLine, existingIds) {
  const line = String(rawLine || '').trim()
  if (!line || line.startsWith('#')) return null

  const makeCustomId = (hint) => {
    let candidate = uniqueId(hint, existingIds)
    if (candidate.startsWith('tp-')) {
      candidate = uniqueId(`custom-${candidate}`, existingIds)
    }
    return candidate
  }

  if (line.startsWith('vmess://')) {
    try {
      const payload = JSON.parse(decodeBase64Url(line.slice('vmess://'.length)))
      const server = String(payload.add || '')
      const port = Number(payload.port)
      if (!server || !port) return null
      const name = String(payload.ps || `${server}:${port}`)
      const params = {
        uuid: String(payload.id || ''),
        alterId: Number(payload.aid ?? 0),
        type: String(payload.net || 'tcp')
      }
      if (payload.path) params.path = String(payload.path)
      if (payload.host) params.host = String(payload.host)
      if (payload.tls) params.security = String(payload.tls)
      if (payload.sni) params.sni = String(payload.sni)
      return {
        id: makeCustomId(name),
        name,
        source: 'custom',
        protocol: 'vmess',
        server,
        port,
        params,
        is_local_only: false,
        platforms: ['all'],
        enabled: true
      }
    } catch (_) {
      return null
    }
  }

  let parsed
  try {
    parsed = new URL(line)
  } catch (_) {
    return null
  }

  const scheme = parsed.protocol.replace(/:$/, '').toLowerCase()
  const protocolMap = {
    trojan: 'trojan',
    vless: 'vless',
    hysteria2: 'hysteria2',
    hy2: 'hysteria2',
    ss: 'ss',
    socks5: 'socks5',
    socks: 'socks5',
    http: 'http'
  }
  const protocol = protocolMap[scheme]
  if (!protocol) return null

  const server = parsed.hostname.replace(/^\[|\]$/g, '')
  const port = Number(parsed.port || (protocol === 'http' ? 80 : 443))
  if (!server || !Number.isFinite(port) || port < 1 || port > 65535) return null

  const rawName = parsed.hash ? decodeURIComponent(parsed.hash.slice(1)) : `${protocol}-${server}`
  const name = rawName.trim() || `${protocol}-${server}`
  const params = {}

  parsed.searchParams.forEach((value, key) => {
    params[key] = value
  })

  if (protocol === 'ss') {
    const userinfo = decodeURIComponent(parsed.username)
    if (parsed.password) {
      params.method = userinfo
      params.password = decodeURIComponent(parsed.password)
    } else if (userinfo) {
      try {
        const decoded = decodeBase64Url(userinfo)
        const idx = decoded.indexOf(':')
        if (idx > 0) {
          params.method = decoded.slice(0, idx)
          params.password = decoded.slice(idx + 1)
        }
      } catch (_) {
        params.password = userinfo
      }
    }
  } else if (protocol === 'vless') {
    if (parsed.username) params.uuid = decodeURIComponent(parsed.username)
  } else if (protocol === 'trojan' || protocol === 'hysteria2') {
    if (parsed.username) params.password = decodeURIComponent(parsed.username)
  } else if (protocol === 'socks5' || protocol === 'http') {
    if (parsed.username) params.username = decodeURIComponent(parsed.username)
    if (parsed.password) params.password = decodeURIComponent(parsed.password)
  }

  return {
    id: makeCustomId(name),
    name,
    source: 'custom',
    protocol,
    server,
    port,
    params,
    is_local_only: false,
    platforms: ['all'],
    enabled: true
  }
}

export function parseMultipleUris(text, existingIds = []) {
  const used = new Set(existingIds)
  let rawText = String(text || '').trim()
  if (rawText && !rawText.includes('://') && /^[A-Za-z0-9+/=_\-\s]+$/.test(rawText)) {
    try {
      const decoded = decodeBase64Url(rawText.replace(/\s+/g, ''))
      if (decoded.includes('://')) rawText = decoded
    } catch (_) {
      // ignore non-base64 content
    }
  }
  const lines = rawText.split(/\r?\n/).map((line) => line.trim()).filter(Boolean)
  const nodes = []
  let failed = 0
  for (const line of lines) {
    const parsed = parseProxyUri(line, used)
    if (parsed) {
      used.add(parsed.id)
      nodes.push(parsed)
    } else {
      failed += 1
    }
  }
  return { nodes, failed }
}
