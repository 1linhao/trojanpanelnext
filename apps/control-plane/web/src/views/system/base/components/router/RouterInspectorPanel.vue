<template>
  <aside class="router-inspector">
    <div class="router-inspector__top">
      <div class="router-target-pills" role="group" aria-label="目标客户端格式">
        <button
          v-for="opt in targetOptions"
          :key="opt.value"
          type="button"
          class="cap small"
          :class="{ primary: target === opt.value }"
          :title="opt.desc"
          @click="$emit('change-target', opt.value)"
        >
          {{ opt.shortLabel }}
        </button>
      </div>

      <div class="router-inspector__controls">
        <div class="router-platform-select">
          <liquid-select
            size="sm"
            :value="platform"
            aria-label="目标平台"
            @input="$emit('change-platform', $event)"
          >
            <option
              v-for="p in platformOptions"
              :key="p.value"
              :value="p.value"
              :label="p.label"
            />
          </liquid-select>
        </div>

        <div class="router-status-badges">
          <span v-if="previewLoading" class="chip info">编译中...</span>
          <span v-else-if="previewError" class="chip bad">预览异常</span>
          <template v-else-if="preview">
            <span v-if="preview.valid" class="chip ok">校验通过</span>
            <span v-else class="chip bad">{{ diagnosticItems.length }} 错误</span>
            <span v-if="warningItems.length" class="chip warn">
              {{ warningItems.length }} 提示
            </span>
          </template>
        </div>
      </div>
    </div>

    <div class="router-inspector__tabs" role="tablist" aria-label="预览与调试面板">
      <button
        type="button"
        class="cap small"
        :class="{ primary: inspectorTab === 'preview' }"
        @click="inspectorTab = 'preview'"
      >
        <app-icon name="document" />实时预览
      </button>
      <button
        type="button"
        class="cap small"
        :class="{ primary: inspectorTab === 'diagnostics' }"
        @click="inspectorTab = 'diagnostics'"
      >
        <app-icon name="warning-outline" />诊断与告警 ({{ diagnosticItems.length + warningItems.length }})
      </button>
      <button
        type="button"
        class="cap small"
        :class="{ primary: inspectorTab === 'simulator' }"
        @click="inspectorTab = 'simulator'"
      >
        <app-icon name="connection" />命中模拟
      </button>
    </div>

    <!-- Real-time Preview Tab -->
    <div v-if="inspectorTab === 'preview'" class="router-inspector__body">
      <div class="router-code-toolbar">
        <div class="search-box router-code-search">
          <app-icon name="search" />
          <input v-model.trim="codeSearch" placeholder="查找预览内容..." />
        </div>
        <div class="router-actions">
          <span v-if="codeSearch" class="router-muted">{{ matchingLineCount }} 行</span>
          <button
            v-if="target === 'v2ray-links'"
            type="button"
            class="cap small"
            :class="{ primary: decodeLinks }"
            @click="decodeLinks = !decodeLinks"
          >
            {{ decodeLinks ? '解码视图' : 'Base64' }}
          </button>
          <button
            type="button"
            class="cap small"
            :class="{ primary: wrapLines }"
            @click="wrapLines = !wrapLines"
          >
            换行
          </button>
          <button
            type="button"
            class="cap small"
            :disabled="!displayedContent"
            @click="copyPreview"
          >
            <app-icon name="document-copy" />复制
          </button>
          <button
            type="button"
            class="cap small"
            :disabled="!preview || !preview.content"
            @click="downloadPreview"
          >
            <app-icon name="download" />下载
          </button>
        </div>
      </div>

      <div v-if="previewError" class="router-alert is-bad">
        {{ previewError }}
      </div>
      <div v-else-if="!displayedContent" class="router-empty">
        {{ previewLoading ? '正在生成多端配置预览...' : '暂无可预览内容' }}
      </div>
      <pre
        v-else
        class="router-code-box"
        :class="{ 'is-wrap': wrapLines }"
      ><code>{{ filteredPreviewText }}</code></pre>
    </div>

    <!-- Diagnostics & Warnings Tab -->
    <div v-else-if="inspectorTab === 'diagnostics'" class="router-inspector__body">
      <div class="router-diag-head">
        <span class="router-muted">检查当前渲染目标的语法校验与降级提示</span>
        <button
          type="button"
          class="cap small"
          :disabled="auditing || !draft"
          @click="runFourClientAudit"
        >
          <app-icon :name="auditing ? 'loading' : 'refresh'" />
          {{ auditing ? '体检中...' : '四端体检' }}
        </button>
      </div>

      <div v-if="auditResults" class="router-audit-grid">
        <div
          v-for="item in auditResults"
          :key="item.client"
          class="router-audit-card"
        >
          <strong>{{ item.label }}</strong>
          <div class="router-actions">
            <span class="chip" :class="item.valid ? 'ok' : 'bad'">
              {{ item.valid ? '通过' : `${item.errors} 错误` }}
            </span>
            <span v-if="item.warnings" class="chip warn">{{ item.warnings }} 提示</span>
          </div>
        </div>
      </div>

      <div v-if="!diagnosticItems.length && !warningItems.length" class="router-empty">
        当前目标配置校验通过，无错误或降级告警。
      </div>

      <div v-if="diagnosticItems.length" class="router-diag-group">
        <strong>校验错误 ({{ diagnosticItems.length }})</strong>
        <div
          v-for="(diag, idx) in diagnosticItems"
          :key="'err-' + idx"
          class="router-diag-item is-bad"
        >
          <div class="router-diag-msg">{{ diag.message }}</div>
          <button
            v-if="diag.location && diag.location.tab"
            type="button"
            class="cap small"
            @click="$emit('locate', diag.location)"
          >
            定位到 {{ tabLabel(diag.location.tab) }}
          </button>
        </div>
      </div>

      <div v-if="warningItems.length" class="router-diag-group">
        <strong>降级 / 跳过告警 ({{ warningItems.length }})</strong>
        <div
          v-for="(warn, idx) in warningItems"
          :key="'warn-' + idx"
          class="router-diag-item is-warn"
        >
          <div class="router-diag-msg">
            <span v-if="warn.code" class="router-mono">[{{ warn.code }}] </span>
            {{ warn.message }}
          </div>
          <button
            v-if="warn.location && warn.location.tab"
            type="button"
            class="cap small"
            @click="$emit('locate', warn.location)"
          >
            定位到 {{ tabLabel(warn.location.tab) }}
          </button>
        </div>
      </div>
    </div>

    <!-- Routing & DNS Hit Simulator Tab -->
    <div v-else class="router-inspector__body">
      <div class="router-sim-presets">
        <span class="router-muted">快速测试：</span>
        <button
          v-for="preset in simPresets"
          :key="preset.label"
          type="button"
          class="cap small"
          @click="applyPreset(preset)"
        >
          {{ preset.label }}
        </button>
      </div>

      <div class="router-sim-grid">
        <label class="router-sim-field">
          <span>域名 (domain)</span>
          <input v-model.trim="sim.domain" class="router-native-input" placeholder="www.google.com" />
        </label>
        <label class="router-sim-field">
          <span>目标 IP (dst_ip)</span>
          <input v-model.trim="sim.dst_ip" class="router-native-input" placeholder="如 192.168.1.1" />
        </label>
        <div class="router-sim-field">
          <span>IP 版本</span>
          <liquid-select v-model="sim.ip_version" size="sm">
            <option value="" label="自动" />
            <option value="4" label="IPv4" />
            <option value="6" label="IPv6" />
          </liquid-select>
        </div>
        <div class="router-sim-field">
          <span>传输协议</span>
          <liquid-select v-model="sim.protocol" size="sm">
            <option value="tcp" label="TCP" />
            <option value="udp" label="UDP" />
          </liquid-select>
        </div>
        <label class="router-sim-field">
          <span>目标端口</span>
          <input v-model.trim="sim.port" type="number" class="router-native-input" placeholder="443" />
        </label>
        <label class="router-sim-field">
          <span>进程名 / 包名</span>
          <input v-model.trim="sim.process_name" class="router-native-input" placeholder="curl / com.example" />
        </label>
        <label class="router-sim-field">
          <span>DNS 查询类型</span>
          <input v-model.trim="sim.dns_qtype" class="router-native-input" placeholder="A / AAAA / HTTPS" />
        </label>
      </div>

      <div class="router-actions">
        <button
          type="button"
          class="cap primary small"
          :disabled="simLoading || !draft"
          @click="runSimulation()"
        >
          <app-icon :name="simLoading ? 'loading' : 'connection'" />
          {{ simLoading ? '模拟计算中...' : '运行命中模拟' }}
        </button>
      </div>

      <div v-if="simError" class="router-alert is-bad">{{ simError }}</div>

      <div v-if="simResult" class="router-sim-results">
        <div class="router-sim-card">
          <div class="router-sim-card__head">
            <strong>流量路由命中结果</strong>
            <span class="chip info">{{ formatRoutingAction(simResult.routing && simResult.routing.action) }}</span>
          </div>
          <div class="router-muted">
            <template v-if="simResult.routing && simResult.routing.rule_id">
              命中规则：<span class="router-mono">{{ simResult.routing.rule_id }}</span>
              <span v-if="simResult.routing.group_id">（分组 <span class="router-mono">{{ simResult.routing.group_id }}</span>）</span>
            </template>
            <template v-else>未命中具体规则，走默认兜底策略 (routing_fallback)</template>
          </div>
          <div v-if="simResult.routing && simResult.routing.rule_id">
            <button
              type="button"
              class="cap small"
              @click="$emit('locate', { tab: 'routing', group_id: simResult.routing.group_id, rule_id: simResult.routing.rule_id })"
            >
              定位命中路由规则
            </button>
          </div>
        </div>

        <div v-if="simResult.dns" class="router-sim-card">
          <div class="router-sim-card__head">
            <strong>DNS 分流命中结果</strong>
            <span class="chip violet">{{ simResult.dns.action }}</span>
          </div>
          <div class="router-muted">
            <template v-if="simResult.dns.rule_id">
              命中规则：<span class="router-mono">{{ simResult.dns.rule_id }}</span>
              <span v-if="simResult.dns.group_id">（分组 <span class="router-mono">{{ simResult.dns.group_id }}</span>）</span>
            </template>
            <template v-else>未命中具体 DNS 规则，走默认兜底上游</template>
          </div>
          <div v-if="simResult.dns.rule_id">
            <button
              type="button"
              class="cap small"
              @click="$emit('locate', { tab: 'dns', group_id: simResult.dns.group_id, rule_id: simResult.dns.rule_id })"
            >
              定位命中 DNS 规则
            </button>
          </div>
        </div>
      </div>
    </div>
  </aside>
</template>

<script>
import copy from 'copy-to-clipboard'
import { previewRouterConfig, simulateRouterFlow } from '@/api/router'
import { Message } from '@/utils/liquid-feedback'
import {
  CLIENT_OPTIONS,
  PLATFORM_OPTIONS,
  TARGET_OPTIONS,
  decodeBase64Safe,
  formatActionLabel
} from './constants'

const TAB_LABELS = {
  nodes: '节点池',
  groups: '代理组',
  routing: '流量路由',
  dns: 'DNS 分流',
  geo: 'Geo 源与模板'
}

export default {
  name: 'RouterInspectorPanel',
  props: {
    draft: { type: Object, default: null },
    effectiveNodes: { type: Array, default: () => [] },
    target: { type: String, required: true },
    platform: { type: String, required: true },
    preview: { type: Object, default: null },
    previewLoading: { type: Boolean, default: false },
    previewError: { type: String, default: '' }
  },
  data() {
    return {
      inspectorTab: 'preview',
      targetOptions: TARGET_OPTIONS,
      platformOptions: PLATFORM_OPTIONS,
      codeSearch: '',
      wrapLines: false,
      decodeLinks: true,
      auditing: false,
      auditResults: null,
      simLoading: false,
      simError: '',
      simResult: null,
      sim: {
        domain: 'www.google.com',
        dst_ip: '',
        ip_version: '',
        protocol: 'tcp',
        port: '443',
        process_name: '',
        dns_qtype: 'A'
      },
      simPresets: [
        { label: '海外域名', flow: { domain: 'www.google.com', dst_ip: '', ip_version: '4', protocol: 'tcp', port: '443', process_name: '', dns_qtype: 'A' } },
        { label: '国内域名', flow: { domain: 'www.baidu.com', dst_ip: '', ip_version: '4', protocol: 'tcp', port: '443', process_name: '', dns_qtype: 'A' } },
        { label: 'IPv6 DNS', flow: { domain: 'api.github.com', dst_ip: '', ip_version: '6', protocol: 'tcp', port: '443', process_name: '', dns_qtype: 'AAAA' } },
        { label: '局域网 IP', flow: { domain: '', dst_ip: '192.168.1.1', ip_version: '4', protocol: 'tcp', port: '80', process_name: '', dns_qtype: '' } },
        { label: 'QUIC UDP/443', flow: { domain: 'youtube.com', dst_ip: '', ip_version: '4', protocol: 'udp', port: '443', process_name: '', dns_qtype: 'A' } }
      ]
    }
  },
  computed: {
    targetMeta() {
      return this.targetOptions.find((t) => t.value === this.target) || this.targetOptions[0]
    },
    displayedContent() {
      const raw = (this.preview && this.preview.content) || ''
      if (this.target === 'v2ray-links' && this.decodeLinks && raw) {
        return decodeBase64Safe(raw)
      }
      return raw
    },
    matchingLineCount() {
      const q = this.codeSearch.toLowerCase()
      if (!q || !this.displayedContent) return 0
      return this.displayedContent
        .split('\n')
        .filter((line) => line.toLowerCase().includes(q)).length
    },
    filteredPreviewText() {
      const q = this.codeSearch.toLowerCase()
      if (!q) return this.displayedContent
      return this.displayedContent
        .split('\n')
        .filter((line) => line.toLowerCase().includes(q))
        .join('\n')
    },
    diagnosticItems() {
      if (!this.preview) return []
      if (Array.isArray(this.preview.validation_diagnostics) && this.preview.validation_diagnostics.length) {
        return this.preview.validation_diagnostics
      }
      if (Array.isArray(this.preview.validation_errors) && this.preview.validation_errors.length) {
        return this.preview.validation_errors.map((message) => ({ message, location: null }))
      }
      return []
    },
    warningItems() {
      return this.preview && Array.isArray(this.preview.warnings) ? this.preview.warnings : []
    }
  },
  methods: {
    tabLabel(tab) {
      return TAB_LABELS[tab] || tab
    },
    formatRoutingAction(action) {
      return formatActionLabel(action, this.draft?.groups || [], this.effectiveNodes)
    },
    copyPreview() {
      if (!this.displayedContent) return
      if (copy(this.displayedContent)) {
        Message.success('已复制配置内容到剪贴板')
      } else {
        Message.error('复制失败，请手动复制')
      }
    },
    downloadPreview() {
      if (!this.preview || !this.preview.content || !this.draft) return
      const blob = new Blob([this.preview.content], {
        type: this.preview.media_type || 'text/plain;charset=utf-8'
      })
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `${this.draft.profile.id}.${this.targetMeta.ext}`
      document.body.appendChild(anchor)
      anchor.click()
      anchor.remove()
      URL.revokeObjectURL(url)
    },
    async runFourClientAudit() {
      if (!this.draft) return
      this.auditing = true
      try {
        const results = await Promise.all(
          CLIENT_OPTIONS.map(async (client) => {
            const plat = client.value === 'shadowrocket' ? 'ios' : 'linux'
            const res = await previewRouterConfig({
              profile_id: this.draft.profile.id,
              draft_ir: this.draft,
              target: client.value,
              platform: plat
            })
            const data = res && res.data ? res.data : {}
            return {
              client: client.value,
              label: client.label,
              valid: Boolean(data.valid),
              errors: (data.validation_diagnostics || data.validation_errors || []).length,
              warnings: (data.warnings || []).length
            }
          })
        )
        this.auditResults = results
      } catch (err) {
        Message.error((err && err.message) || '四端兼容性体检失败')
      } finally {
        this.auditing = false
      }
    },
    applyPreset(preset) {
      this.sim = { ...preset.flow }
      this.runSimulation()
    },
    async runSimulation() {
      if (!this.draft) return
      this.simLoading = true
      this.simError = ''
      const flow = {
        domain: this.sim.domain || null,
        dst_ip: this.sim.dst_ip || null,
        ip_version: this.sim.ip_version ? Number(this.sim.ip_version) : null,
        protocol: this.sim.protocol || null,
        port: this.sim.port !== '' ? Number(this.sim.port) : null,
        process_name: this.sim.process_name || '',
        dns_qtype: this.sim.dns_qtype || null
      }
      try {
        const res = await simulateRouterFlow({
          profile_id: this.draft.profile.id,
          draft_ir: this.draft,
          flow
        })
        this.simResult = res && res.data ? res.data : null
      } catch (err) {
        this.simError = (err && err.message) || '模拟请求失败'
        this.simResult = null
      } finally {
        this.simLoading = false
      }
    }
  }
}
</script>

<style scoped>
.router-inspector {
  display: grid;
  grid-template-rows: auto auto minmax(0, 1fr);
  gap: 10px;
  padding: 14px;
  border: 1px solid var(--rim);
  border-radius: var(--r-md);
  background: var(--glass);
  min-width: 0;
}
.router-inspector__top {
  display: grid;
  gap: 10px;
}
.router-target-pills,
.router-inspector__tabs,
.router-actions,
.router-status-badges,
.router-sim-presets {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.router-inspector__controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-platform-select {
  width: 132px;
}
.router-inspector__tabs {
  padding-top: 8px;
  border-top: 1px solid var(--hairline);
}
.router-inspector__body {
  display: grid;
  gap: 10px;
  align-content: start;
  min-width: 0;
}
.router-code-toolbar,
.router-diag-head,
.router-sim-card__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-code-search {
  flex: 1 1 140px;
  min-width: 0;
}
.router-code-box {
  margin: 0;
  padding: 12px;
  border: 1px solid var(--control-border);
  border-radius: var(--r-sm);
  background: var(--control-fill);
  color: var(--ink);
  font-family: var(--mono);
  font-size: 12px;
  line-height: 1.5;
  max-height: 540px;
  overflow: auto;
  white-space: pre;
}
.router-code-box.is-wrap {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.router-audit-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 8px;
}
.router-audit-card,
.router-sim-card {
  display: grid;
  gap: 8px;
  padding: 10px 12px;
  border: 1px solid var(--hairline);
  border-radius: var(--r-sm);
  background: var(--glass-soft);
}
.router-diag-group,
.router-sim-results {
  display: grid;
  gap: 8px;
}
.router-diag-item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--hairline);
  font-size: 13px;
}
.router-diag-item.is-bad,
.router-alert.is-bad {
  color: var(--bad-fg);
  background: var(--bad-bg);
}
.router-diag-item.is-warn {
  color: var(--warn-fg);
  background: var(--warn-bg);
}
.router-alert {
  padding: 10px 12px;
  border-radius: var(--r-sm);
  font-size: 13px;
}
.router-diag-msg {
  flex: 1 1 180px;
  min-width: 0;
  overflow-wrap: anywhere;
}
.router-sim-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(155px, 1fr));
  gap: 10px;
}
.router-sim-field {
  display: grid;
  gap: 5px;
  font-size: 12.5px;
  min-width: 0;
}
.router-native-input {
  width: 100%;
  min-height: 36px;
  padding: 6px 10px;
  border: 1px solid var(--control-border);
  border-radius: var(--r-sm);
  background: var(--control-fill);
  color: var(--ink);
  font-size: 13px;
}
.router-muted {
  color: var(--ink-2);
  font-size: 12.5px;
}
.router-mono {
  font-family: var(--mono);
  font-size: 12px;
}
.router-empty {
  padding: 20px 14px;
  text-align: center;
  color: var(--ink-2);
  border: 1px dashed var(--control-border);
  border-radius: var(--r-sm);
}
</style>
