<template>
  <div class="router-section">
    <div class="router-section__head">
      <div>
        <h3>节点池</h3>
        <p class="router-muted">
          面板节点来自「节点管理」自动同步，可配置适用平台与启用状态；自定义节点支持本地代理（如 SOCKS5）或外部节点。
        </p>
      </div>
      <div class="router-actions">
        <button class="cap small" type="button" @click="uriDialogOpen = true">
          <app-icon name="import" />批量导入链接
        </button>
        <button class="cap primary small" type="button" @click="openCreateCustom">
          <app-icon name="plus" />新增自定义节点
        </button>
      </div>
    </div>

    <div class="router-card router-card--subtle">
      <div class="router-toggle-row">
        <div>
          <strong>自动包含全部已启用的面板节点</strong>
          <p class="router-muted">
            开启后，该方案会自动纳入所有启用的面板节点（`tp-*`）及下方勾选的自定义节点；关闭后仅纳入显式勾选的节点。
          </p>
        </div>
        <liquid-switch
          :value="draft.profile.use_all_panel_nodes"
          active-text="自动包含"
          inactive-text="手动勾选"
          @input="$emit('toggle-all-panel', $event)"
        />
      </div>
    </div>

    <div class="router-filter-bar">
      <div class="search-box">
        <app-icon name="search" />
        <input v-model.trim="query" placeholder="按名称、ID、地址或协议搜索节点" />
      </div>
      <div class="router-pills" role="group" aria-label="节点来源筛选">
        <button
          v-for="item in filterOptions"
          :key="item.value"
          type="button"
          class="cap small"
          :class="{ primary: sourceFilter === item.value }"
          @click="sourceFilter = item.value"
        >
          {{ item.label }} ({{ item.count }})
        </button>
      </div>
    </div>

    <div v-if="!filteredNodes.length" class="router-empty">
      暂无符合条件的节点。面板节点可在「节点管理」创建，本地/外部节点可点击右上角新增。
    </div>

    <div v-else class="router-node-list">
      <div
        v-for="node in filteredNodes"
        :id="`router-node-${node.id}`"
        :key="node.id"
        class="router-card router-node-card"
        :class="{
          'is-highlighted': highlightId === node.id,
          'is-disabled': node.enabled === false
        }"
      >
        <div class="router-node-card__main">
          <div class="router-node-card__check">
            <label
              v-if="showBindingCheckbox(node)"
              class="router-check"
              :title="isBound(node) ? '取消绑定到当前方案' : '绑定到当前方案'"
            >
              <input
                type="checkbox"
                :checked="isBound(node)"
                @change="$emit('toggle-binding', { nodeId: node.id, bound: $event.target.checked })"
              />
              <span>绑定</span>
            </label>
            <span v-else class="chip ok">自动纳入</span>
          </div>

          <div class="router-node-card__info">
            <div class="router-node-card__title">
              <strong>{{ node.name || node.id }}</strong>
              <span class="router-mono">{{ node.id }}</span>
              <span class="chip" :class="isPanel(node) ? 'info' : 'violet'">
                {{ isPanel(node) ? '面板节点' : '自定义节点' }}
              </span>
              <span class="chip">{{ String(node.protocol || '').toUpperCase() }}</span>
              <span v-if="node.is_local_only" class="chip warn">仅本地</span>
              <span v-if="node.enabled === false" class="chip bad">已停用</span>
            </div>
            <div class="router-node-card__meta">
              <span class="router-mono">{{ node.server }}:{{ node.port }}</span>
              <span v-if="node.server_name">服务器：{{ node.server_name }}</span>
              <span>适用平台：{{ formatPlatforms(node.platforms) }}</span>
            </div>
          </div>
        </div>

        <div class="router-node-card__actions">
          <button
            class="cap small"
            type="button"
            @click="openEdit(node)"
          >
            <app-icon name="edit" />{{ isPanel(node) ? '作用域' : '编辑' }}
          </button>
          <button
            v-if="!isPanel(node)"
            class="cap small router-danger-btn"
            type="button"
            @click="confirmDelete(node)"
          >
            <app-icon name="delete" />删除
          </button>
        </div>
      </div>
    </div>

    <!-- Node Create / Edit Dialog -->
    <ui-dialog
      append-to-body
      :title="dialogTitle"
      :visible.sync="editDialogOpen"
      width="92%"
      custom-class="router-dialog"
    >
      <div v-if="editingNode" class="router-form-grid">
        <div v-if="isPanel(editingNode)" class="router-panel-readonly">
          <div><strong>面板节点：</strong>{{ editingNode.name }} (<span class="router-mono">{{ editingNode.id }}</span>)</div>
          <div class="router-muted">
            {{ String(editingNode.protocol || '').toUpperCase() }} · {{ editingNode.server }}:{{ editingNode.port }}
            <span v-if="editingNode.server_name"> · {{ editingNode.server_name }}</span>
          </div>
          <p class="router-muted">协议与地址由「节点管理」维护，此处可调整其在路由工作台中的启用状态、本地标记与适用平台。</p>
        </div>

        <template v-else>
          <div class="router-field-row">
            <label class="router-field">
              <span>节点 ID</span>
              <liquid-input
                v-model.trim="editingNode.id"
                :disabled="!isNewNode"
                placeholder="例如：yakit 或 jp-edge"
              />
            </label>
            <label class="router-field">
              <span>显示名称</span>
              <liquid-input v-model.trim="editingNode.name" placeholder="例如：本地 Yakit 代理" />
            </label>
          </div>

          <div class="router-field-row">
            <div class="router-field">
              <span>协议</span>
              <liquid-select v-model="editingNode.protocol">
                <option
                  v-for="p in protocolOptions"
                  :key="p.value"
                  :value="p.value"
                  :label="p.label"
                />
              </liquid-select>
            </div>
            <label class="router-field">
              <span>服务器地址</span>
              <liquid-input v-model.trim="editingNode.server" placeholder="127.0.0.1 或 example.com" />
            </label>
            <label class="router-field router-field--narrow">
              <span>端口</span>
              <liquid-number-input v-model.number="editingNode.port" :min="1" :max="65535" />
            </label>
          </div>

          <div class="router-field-row" v-if="editingNode.protocol === 'vless' || editingNode.protocol === 'vmess'">
            <label class="router-field">
              <span>UUID</span>
              <liquid-input :value="editingNode.params.uuid || ''" @input="setParam('uuid', $event)" placeholder="UUID" />
            </label>
            <label class="router-field">
              <span>SNI</span>
              <liquid-input :value="editingNode.params.sni || ''" @input="setParam('sni', $event)" placeholder="可选 SNI" />
            </label>
          </div>

          <div class="router-field-row" v-if="editingNode.protocol === 'trojan' || editingNode.protocol === 'hysteria2'">
            <label class="router-field">
              <span>密码</span>
              <liquid-input :value="editingNode.params.password || ''" @input="setParam('password', $event)" placeholder="连接密码" />
            </label>
            <label class="router-field">
              <span>SNI</span>
              <liquid-input :value="editingNode.params.sni || ''" @input="setParam('sni', $event)" placeholder="可选 SNI" />
            </label>
          </div>

          <div class="router-field-row" v-if="editingNode.protocol === 'ss'">
            <label class="router-field">
              <span>加密方式 (method)</span>
              <liquid-input :value="editingNode.params.method || ''" @input="setParam('method', $event)" placeholder="aes-256-gcm" />
            </label>
            <label class="router-field">
              <span>密码</span>
              <liquid-input :value="editingNode.params.password || ''" @input="setParam('password', $event)" placeholder="密码" />
            </label>
          </div>

          <div class="router-field-row" v-if="editingNode.protocol === 'socks5' || editingNode.protocol === 'http'">
            <label class="router-field">
              <span>用户名（可选）</span>
              <liquid-input :value="editingNode.params.username || ''" @input="setParam('username', $event)" placeholder="留空表示免认证" />
            </label>
            <label class="router-field">
              <span>密码（可选）</span>
              <liquid-input :value="editingNode.params.password || ''" @input="setParam('password', $event)" placeholder="留空表示免认证" />
            </label>
          </div>

          <div class="router-field">
            <div class="router-field__head">
              <span>扩展参数 (params JSON)</span>
              <button class="cap small" type="button" @click="rawParamsOpen = !rawParamsOpen">
                {{ rawParamsOpen ? '收起 JSON' : '编辑 JSON' }}
              </button>
            </div>
            <textarea
              v-if="rawParamsOpen"
              v-model="rawParamsText"
              class="router-textarea router-mono"
              rows="5"
              spellcheck="false"
            />
          </div>
        </template>

        <div class="router-field-row">
          <div class="router-field">
            <span>节点状态</span>
            <liquid-switch v-model="editingNode.enabled" active-text="启用" inactive-text="停用" />
          </div>
          <div class="router-field">
            <span>仅本地代理（跳过外部客户端）</span>
            <liquid-switch v-model="editingNode.is_local_only" active-text="仅本地" inactive-text="通用" />
          </div>
        </div>

        <div class="router-field">
          <span>适用平台</span>
          <div class="router-pills">
            <button
              type="button"
              class="cap small"
              :class="{ primary: isPlatformActive('all') }"
              @click="togglePlatform('all')"
            >
              全部平台
            </button>
            <button
              v-for="p in platformOptions"
              :key="p.value"
              type="button"
              class="cap small"
              :class="{ primary: isPlatformActive(p.value) }"
              @click="togglePlatform(p.value)"
            >
              {{ p.label }}
            </button>
          </div>
        </div>

        <label v-if="isNewNode && !isPanel(editingNode)" class="router-check">
          <input v-model="bindOnCreate" type="checkbox" />
          <span>保存后立即绑定到当前路由方案</span>
        </label>
      </div>

      <div slot="footer" class="dialog-footer">
        <liquid-button @click="editDialogOpen = false">取消</liquid-button>
        <liquid-button type="primary" :loading="savingNode" @click="submitNode">
          保存节点
        </liquid-button>
      </div>
    </ui-dialog>

    <!-- Batch URI Import Dialog -->
    <ui-dialog
      append-to-body
      title="批量导入节点分享链接"
      :visible.sync="uriDialogOpen"
      width="92%"
      custom-class="router-dialog"
    >
      <p class="router-muted">
        支持每行一条 `vless://`、`trojan://`、`vmess://`、`hysteria2://`、`ss://`、`socks5://`、`http://` 链接，或直接粘贴 Base64 订阅内容。
      </p>
      <textarea
        v-model="uriText"
        class="router-textarea router-mono"
        rows="7"
        spellcheck="false"
        placeholder="socks5://127.0.0.1:8999#yakit&#10;vless://..."
      />
      <div slot="footer" class="dialog-footer">
        <liquid-button @click="uriDialogOpen = false">取消</liquid-button>
        <liquid-button type="primary" :loading="importingUris" @click="submitUriImport">
          解析并导入
        </liquid-button>
      </div>
    </ui-dialog>
  </div>
</template>

<script>
import { Message, MessageBox } from '@/utils/liquid-feedback'
import {
  ID_PATTERN,
  PLATFORM_OPTIONS,
  PROTOCOL_OPTIONS,
  deepClone,
  isPanelNode,
  parseMultipleUris,
  uniqueId
} from './constants'

export default {
  name: 'RouterNodesTab',
  props: {
    draft: { type: Object, required: true },
    allNodes: { type: Array, default: () => [] },
    locateTarget: { type: Object, default: null },
    onSaveNode: { type: Function, required: true },
    onDeleteNode: { type: Function, required: true }
  },
  data() {
    return {
      query: '',
      sourceFilter: 'all',
      highlightId: null,
      highlightTimer: null,
      editDialogOpen: false,
      editingNode: null,
      isNewNode: false,
      bindOnCreate: true,
      rawParamsOpen: false,
      rawParamsText: '{}',
      savingNode: false,
      uriDialogOpen: false,
      uriText: '',
      importingUris: false,
      platformOptions: PLATFORM_OPTIONS,
      protocolOptions: PROTOCOL_OPTIONS
    }
  },
  computed: {
    boundSet() {
      return new Set(this.draft.profile.node_ids || [])
    },
    panelNodesCount() {
      return this.allNodes.filter((n) => isPanelNode(n)).length
    },
    customNodesCount() {
      return this.allNodes.filter((n) => !isPanelNode(n)).length
    },
    filterOptions() {
      return [
        { value: 'all', label: '全部', count: this.allNodes.length },
        { value: 'panel', label: '面板节点', count: this.panelNodesCount },
        { value: 'custom', label: '自定义节点', count: this.customNodesCount }
      ]
    },
    filteredNodes() {
      const q = this.query.toLowerCase()
      return this.allNodes.filter((node) => {
        if (this.sourceFilter === 'panel' && !isPanelNode(node)) return false
        if (this.sourceFilter === 'custom' && isPanelNode(node)) return false
        if (!q) return true
        return (
          String(node.name || '').toLowerCase().includes(q) ||
          String(node.id || '').toLowerCase().includes(q) ||
          String(node.server || '').toLowerCase().includes(q) ||
          String(node.protocol || '').toLowerCase().includes(q)
        )
      })
    },
    dialogTitle() {
      if (!this.editingNode) return '节点配置'
      if (isPanelNode(this.editingNode)) return '编辑面板节点作用域'
      return this.isNewNode ? '新增自定义节点' : '编辑自定义节点'
    }
  },
  watch: {
    locateTarget: {
      immediate: true,
      handler(target) {
        if (!target || target.tab !== 'nodes' || !target.entity_id) return
        this.sourceFilter = 'all'
        this.query = ''
        this.highlightId = target.entity_id
        this.$nextTick(() => {
          const el = document.getElementById(`router-node-${target.entity_id}`)
          if (el && el.scrollIntoView) {
            el.scrollIntoView({ behavior: 'smooth', block: 'center' })
          }
        })
        clearTimeout(this.highlightTimer)
        this.highlightTimer = setTimeout(() => {
          this.highlightId = null
        }, 3000)
      }
    }
  },
  beforeDestroy() {
    clearTimeout(this.highlightTimer)
  },
  methods: {
    isPanel(node) {
      return isPanelNode(node)
    },
    showBindingCheckbox(node) {
      if (!isPanelNode(node)) return true
      return !this.draft.profile.use_all_panel_nodes
    },
    isBound(node) {
      return this.boundSet.has(node.id)
    },
    formatPlatforms(platforms) {
      if (!Array.isArray(platforms) || !platforms.length || platforms.includes('all')) {
        return '全部平台'
      }
      return platforms.join(', ')
    },
    openCreateCustom() {
      const id = uniqueId(
        'custom',
        this.allNodes.map((n) => n.id)
      )
      this.editingNode = {
        id,
        name: '本地代理',
        source: 'custom',
        protocol: 'socks5',
        server: '127.0.0.1',
        port: 7890,
        params: {},
        is_local_only: true,
        platforms: ['linux', 'windows'],
        enabled: true
      }
      this.isNewNode = true
      this.bindOnCreate = true
      this.rawParamsOpen = false
      this.rawParamsText = '{}'
      this.editDialogOpen = true
    },
    openEdit(node) {
      const cloned = deepClone(node)
      if (!cloned.params || typeof cloned.params !== 'object') cloned.params = {}
      if (!Array.isArray(cloned.platforms) || !cloned.platforms.length) cloned.platforms = ['all']
      this.editingNode = cloned
      this.isNewNode = false
      this.rawParamsOpen = false
      this.rawParamsText = JSON.stringify(cloned.params, null, 2)
      this.editDialogOpen = true
    },
    setParam(key, value) {
      if (!this.editingNode) return
      const next = { ...(this.editingNode.params || {}) }
      if (value === '' || value === undefined || value === null) {
        delete next[key]
      } else {
        next[key] = value
      }
      this.$set(this.editingNode, 'params', next)
      this.rawParamsText = JSON.stringify(next, null, 2)
    },
    isPlatformActive(platform) {
      const list = this.editingNode?.platforms || ['all']
      return list.includes(platform)
    },
    togglePlatform(platform) {
      if (!this.editingNode) return
      if (platform === 'all') {
        this.$set(this.editingNode, 'platforms', ['all'])
        return
      }
      const current = (this.editingNode.platforms || []).filter((item) => item !== 'all')
      const next = current.includes(platform)
        ? current.filter((item) => item !== platform)
        : [...current, platform]
      this.$set(this.editingNode, 'platforms', next.length ? next : ['all'])
    },
    async submitNode() {
      const node = this.editingNode
      if (!node) return
      if (!isPanelNode(node)) {
        if (!ID_PATTERN.test(node.id || '')) {
          Message.error('节点 ID 仅支持字母、数字、下划线、横线和点号，且不能以点号开头')
          return
        }
        if (String(node.id).startsWith('tp-')) {
          Message.error('自定义节点 ID 不能以 tp- 开头')
          return
        }
        if (!String(node.server || '').trim()) {
          Message.error('请填写服务器地址')
          return
        }
        const port = Number(node.port)
        if (!Number.isInteger(port) || port < 1 || port > 65535) {
          Message.error('端口必须在 1 ~ 65535 之间')
          return
        }
        if (this.rawParamsOpen) {
          try {
            const parsed = JSON.parse(this.rawParamsText || '{}')
            if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
              Message.error('扩展参数必须是 JSON 对象')
              return
            }
            node.params = parsed
          } catch (_) {
            Message.error('扩展参数 JSON 格式有误')
            return
          }
        }
      }

      this.savingNode = true
      try {
        await this.onSaveNode({
          node: { ...node, port: Number(node.port) },
          bindToProfile: this.isNewNode && !isPanelNode(node) && this.bindOnCreate
        })
        this.editDialogOpen = false
      } finally {
        this.savingNode = false
      }
    },
    async confirmDelete(node) {
      try {
        await MessageBox.confirm(
          `确定删除自定义节点「${node.name || node.id}」(${node.id}) 吗？`,
          '删除节点',
          { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' }
        )
        await this.onDeleteNode(node.id)
      } catch (_) {
        // user canceled
      }
    },
    async submitUriImport() {
      const { nodes, failed } = parseMultipleUris(
        this.uriText,
        this.allNodes.map((n) => n.id)
      )
      if (!nodes.length) {
        Message.warning('未能解析出有效节点链接')
        return
      }
      this.importingUris = true
      try {
        for (const node of nodes) {
          await this.onSaveNode({ node, bindToProfile: true, silent: true })
        }
        Message.success(
          `已导入并绑定 ${nodes.length} 个自定义节点${failed ? `（跳过 ${failed} 条无效行）` : ''}`
        )
        this.uriText = ''
        this.uriDialogOpen = false
      } finally {
        this.importingUris = false
      }
    }
  }
}
</script>

<style scoped>
.router-section {
  display: grid;
  gap: 14px;
}
.router-section__head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}
.router-section__head h3 {
  font-size: 1rem;
  margin: 0 0 4px;
}
.router-muted {
  margin: 0;
  color: var(--ink-2);
  font-size: 13px;
}
.router-actions,
.router-pills {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.router-card {
  padding: 12px 14px;
  border: 1px solid var(--rim);
  border-radius: var(--r-sm);
  background: var(--glass-soft);
}
.router-card--subtle {
  background: var(--glass);
}
.router-toggle-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.router-filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.router-node-list {
  display: grid;
  gap: 10px;
}
.router-node-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.router-node-card.is-highlighted {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 30%, transparent);
}
.router-node-card.is-disabled {
  opacity: 0.72;
}
.router-node-card__main {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  flex: 1 1 280px;
}
.router-node-card__check {
  padding-top: 2px;
  flex-shrink: 0;
}
.router-node-card__info {
  min-width: 0;
  flex: 1;
  display: grid;
  gap: 6px;
}
.router-node-card__title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.router-node-card__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  color: var(--ink-2);
  font-size: 12.5px;
}
.router-node-card__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.router-mono {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--ink-2);
}
.router-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  cursor: pointer;
}
.router-empty {
  padding: 24px 16px;
  text-align: center;
  color: var(--ink-2);
  border: 1px dashed var(--control-border);
  border-radius: var(--r-sm);
}
.router-form-grid {
  display: grid;
  gap: 14px;
}
.router-field-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.router-field {
  display: grid;
  gap: 6px;
  flex: 1 1 180px;
  min-width: 0;
  font-size: 13px;
}
.router-field--narrow {
  flex: 0 1 130px;
}
.router-field__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-panel-readonly {
  padding: 10px 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--hairline);
  background: var(--glass-soft);
  display: grid;
  gap: 4px;
}
.router-textarea {
  width: 100%;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--control-border);
  background: var(--control-fill);
  color: var(--ink);
  resize: vertical;
}
.router-danger-btn {
  color: var(--bad-fg);
}
</style>
