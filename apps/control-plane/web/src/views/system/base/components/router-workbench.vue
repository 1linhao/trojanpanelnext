<template>
  <div class="router-workbench">
    <div v-if="loading" class="router-loading-state">
      正在加载路由规则工作台...
    </div>

    <div v-else-if="loadError" class="router-error-state">
      <p role="alert">{{ loadError }}</p>
      <button class="cap primary small" type="button" @click="initialize">
        <app-icon name="refresh" />重新加载
      </button>
    </div>

    <template v-else>
      <!-- Top Profile Toolbar -->
      <div class="router-toolbar">
        <div class="router-toolbar__left">
          <div class="router-profile-picker">
            <label class="router-sr-only" for="router-profile-select">选择路由方案</label>
            <liquid-select
              id="router-profile-select"
              size="sm"
              :value="selectedProfileId"
              :disabled="!profiles.length || busy"
              placeholder="选择方案"
              @input="handleProfileSwitch"
            >
              <option
                v-for="item in profiles"
                :key="item.id"
                :value="item.id"
                :label="`${item.name} (${item.id})${item.is_active ? ' · 当前启用' : ''}`"
              />
            </liquid-select>
          </div>

          <span v-if="draft && draft.profile.is_active" class="chip ok">
            当前全局启用
          </span>
          <span v-else-if="draft" class="chip">未启用</span>
          <span v-if="isDirty" class="chip warn">● 未保存</span>
        </div>

        <div class="router-toolbar__right">
          <button
            class="cap small"
            type="button"
            :disabled="busy"
            @click="openCreateProfile"
          >
            <app-icon name="plus" />新建方案
          </button>
          <button
            v-if="draft && !draft.profile.is_active"
            class="cap small"
            type="button"
            :disabled="busy || activating"
            @click="handleActivateProfile"
          >
            <app-icon name="check" />设为当前启用
          </button>
          <button
            v-if="draft"
            class="cap small router-danger-btn"
            type="button"
            :disabled="busy || draft.profile.is_active || profiles.length <= 1"
            :title="draft.profile.is_active ? '当前全局启用方案不可删除' : profiles.length <= 1 ? '至少保留一个方案' : '删除当前方案'"
            @click="handleDeleteProfile"
          >
            <app-icon name="delete" />删除方案
          </button>
          <button
            class="cap small"
            type="button"
            :disabled="busy"
            @click="openImportDae"
          >
            <app-icon name="import" />导入 dae
          </button>
          <button
            v-if="isDirty"
            class="cap small"
            type="button"
            :disabled="busy"
            @click="revertDraft"
          >
            <app-icon name="refresh-left" />还原
          </button>
          <button
            class="cap primary small"
            type="button"
            :disabled="!draft || saving || busy"
            @click="handleSaveDraft"
          >
            <app-icon :name="saving ? 'loading' : 'check'" />
            {{ saving ? '保存中...' : '保存方案' }}
          </button>
        </div>
      </div>

      <!-- Profile Meta Bar -->
      <div v-if="draft" class="router-meta-bar">
        <label class="router-meta-field">
          <span class="router-muted">方案名称</span>
          <input
            type="text"
            class="router-native-input"
            :value="draft.profile.name"
            placeholder="请输入方案名称"
            @input="updateProfileField('name', $event.target.value)"
          />
        </label>
        <div class="router-meta-info">
          <span>ID：<strong class="router-mono">{{ draft.profile.id }}</strong></span>
          <span v-if="draft.profile.updated_at">
            最近更新：{{ formatSyncTime(draft.profile.updated_at) }}
          </span>
        </div>
      </div>

      <!-- 5 Config Module Switcher -->
      <div v-if="draft" class="router-module-bar" role="tablist" aria-label="路由规则配置模块">
        <button
          v-for="mod in moduleItems"
          :key="mod.id"
          type="button"
          role="tab"
          :aria-selected="String(activeModule === mod.id)"
          class="cap small router-module-btn"
          :class="{ primary: activeModule === mod.id }"
          @click="activeModule = mod.id"
        >
          <app-icon :name="mod.icon" />
          <span>{{ mod.label }}</span>
          <span class="router-module-count">{{ mod.count }}</span>
          <span v-if="tabDiagnostics[mod.id].errors" class="chip bad">
            {{ tabDiagnostics[mod.id].errors }}
          </span>
          <span v-else-if="tabDiagnostics[mod.id].warnings" class="chip warn">
            {{ tabDiagnostics[mod.id].warnings }}
          </span>
        </button>
      </div>

      <!-- Workspace Split Layout -->
      <div v-if="draft" class="router-split">
        <div class="router-split__editor">
          <router-nodes-tab
            v-if="activeModule === 'nodes'"
            :draft="draft"
            :all-nodes="allNodes"
            :locate-target="locateTarget"
            :on-save-node="handleSaveNode"
            :on-delete-node="handleDeleteNode"
            @toggle-all-panel="handleToggleAllPanel"
            @toggle-binding="handleToggleBinding"
          />

          <router-groups-tab
            v-else-if="activeModule === 'groups'"
            :draft="draft"
            :effective-nodes="effectiveNodes"
            :locate-target="locateTarget"
            @change="handleUpdateGroups"
          />

          <router-routing-tab
            v-else-if="activeModule === 'routing'"
            :draft="draft"
            :effective-nodes="effectiveNodes"
            :active-geo-source="activeGeoSource"
            :locate-target="locateTarget"
            @change-routing="handleUpdateRouting"
            @change-fallback="updateProfileField('routing_fallback', $event)"
          />

          <router-dns-tab
            v-else-if="activeModule === 'dns'"
            :dns="draft.dns"
            :active-geo-source="activeGeoSource"
            :locate-target="locateTarget"
            @change="handleUpdateDns"
          />

          <router-geo-templates-tab
            v-else
            :draft="draft"
            :geo-sources="geoSources"
            :default-templates="defaultTemplates"
            :locate-target="locateTarget"
            :on-save-geo-source="handleSaveGeoSource"
            :on-delete-geo-source="handleDeleteGeoSource"
            :on-sync-geo-source="handleSyncGeoSource"
            @change-geo-source="updateProfileField('geo_source_id', $event)"
            @change-templates="handleUpdateTemplates"
          />
        </div>

        <div class="router-split__inspector">
          <router-inspector-panel
            :draft="draft"
            :effective-nodes="effectiveNodes"
            :target="previewTarget"
            :platform="previewPlatform"
            :preview="previewResult"
            :preview-loading="previewLoading"
            :preview-error="previewError"
            @change-target="handleTargetChange"
            @change-platform="previewPlatform = $event"
            @locate="handleLocate"
          />
        </div>
      </div>

      <div v-else class="router-empty-workbench">
        <p>当前尚未初始化路由方案，可点击「新建方案」或「导入 dae」开始配置。</p>
      </div>
    </template>

    <!-- Create Profile Dialog -->
    <ui-dialog
      append-to-body
      title="新建路由方案"
      :visible.sync="createDialogOpen"
      width="92%"
      custom-class="router-dialog"
    >
      <div class="router-form-grid">
        <label class="router-field">
          <span>方案 ID</span>
          <liquid-input
            v-model.trim="createForm.id"
            placeholder="例如：office 或 gaming"
          />
        </label>
        <label class="router-field">
          <span>方案名称</span>
          <liquid-input
            v-model.trim="createForm.name"
            placeholder="例如：办公网络分流方案"
          />
        </label>
      </div>
      <div slot="footer" class="dialog-footer">
        <liquid-button @click="createDialogOpen = false">取消</liquid-button>
        <liquid-button type="primary" :loading="creatingProfile" @click="submitCreateProfile">
          创建方案
        </liquid-button>
      </div>
    </ui-dialog>

    <!-- Import dae Dialog -->
    <ui-dialog
      append-to-body
      title="导入 dae 配置 (config.dae)"
      :visible.sync="importDialogOpen"
      width="92%"
      custom-class="router-dialog"
    >
      <div class="router-form-grid">
        <p class="router-muted">
          粘贴现有的 dae 配置内容，后端将解析节点、代理组、DNS 与路由规则并保存为对应方案。
        </p>
        <div class="router-field-row">
          <label class="router-field">
            <span>目标方案 ID</span>
            <liquid-input
              v-model.trim="importForm.profile_id"
              placeholder="例如：default 或 dae-imported"
            />
          </label>
          <label class="router-field">
            <span>方案名称</span>
            <liquid-input
              v-model.trim="importForm.name"
              placeholder="dae 导入方案"
            />
          </label>
        </div>
        <div class="router-field">
          <div class="router-field__head">
            <span>config.dae 内容</span>
            <label class="cap small router-file-label">
              <app-icon name="upload2" />从文件载入
              <input
                type="file"
                accept=".dae,.conf,.txt"
                class="router-sr-only"
                @change="handleDaeFileSelect"
              />
            </label>
          </div>
          <textarea
            v-model="importForm.content"
            class="router-textarea router-mono"
            rows="12"
            spellcheck="false"
            placeholder="node { ... }&#10;group { ... }&#10;dns { ... }&#10;routing { ... }"
          />
        </div>
      </div>
      <div slot="footer" class="dialog-footer">
        <liquid-button @click="importDialogOpen = false">取消</liquid-button>
        <liquid-button type="primary" :loading="importingDae" @click="submitImportDae">
          解析并导入
        </liquid-button>
      </div>
    </ui-dialog>
  </div>
</template>

<script>
import axios from 'axios'
import {
  activateRouterProfile,
  deleteRouterGeoSource,
  deleteRouterNode,
  deleteRouterProfile,
  getRouterProfile,
  importRouterDae,
  previewRouterConfig,
  routerBootstrap,
  saveRouterGeoSource,
  saveRouterNode,
  saveRouterProfile,
  syncRouterGeoSource
} from '@/api/router'
import { Message, MessageBox } from '@/utils/liquid-feedback'
import RouterNodesTab from './router/RouterNodesTab.vue'
import RouterGroupsTab from './router/RouterGroupsTab.vue'
import RouterRoutingTab from './router/RouterRoutingTab.vue'
import RouterDnsTab from './router/RouterDnsTab.vue'
import RouterGeoTemplatesTab from './router/RouterGeoTemplatesTab.vue'
import RouterInspectorPanel from './router/RouterInspectorPanel.vue'
import {
  ID_PATTERN,
  TARGET_OPTIONS,
  createNewProfileDraft,
  deepClone,
  formatSyncTime,
  normalizeDraft,
  syncEffectiveNodes,
  uniqueId
} from './router/constants'

export default {
  name: 'RouterWorkbench',
  components: {
    RouterNodesTab,
    RouterGroupsTab,
    RouterRoutingTab,
    RouterDnsTab,
    RouterGeoTemplatesTab,
    RouterInspectorPanel
  },
  data() {
    return {
      loading: true,
      loadError: '',
      busy: false,
      saving: false,
      activating: false,
      profiles: [],
      activeProfileId: '',
      selectedProfileId: '',
      allNodes: [],
      geoSources: [],
      defaultTemplates: {},
      draft: null,
      savedSnapshot: '',
      activeModule: 'routing',
      previewTarget: 'clash',
      previewPlatform: 'linux',
      previewResult: null,
      previewLoading: false,
      previewError: '',
      previewTimer: null,
      previewSeq: 0,
      previewCancelSource: null,
      locateTarget: null,
      locateSeq: 0,
      createDialogOpen: false,
      creatingProfile: false,
      createForm: { id: '', name: '' },
      importDialogOpen: false,
      importingDae: false,
      importForm: { profile_id: 'default', name: 'dae 导入方案', content: '' }
    }
  },
  computed: {
    isDirty() {
      if (!this.draft || !this.savedSnapshot) return false
      return JSON.stringify(this.draft) !== this.savedSnapshot
    },
    effectiveNodes() {
      return syncEffectiveNodes(this.draft, this.allNodes)
    },
    activeGeoSource() {
      const id = this.draft?.profile?.geo_source_id
      if (!id) return null
      return this.geoSources.find((g) => g.id === id) || null
    },
    moduleItems() {
      const routingRulesCount = (this.draft?.routing || []).reduce(
        (sum, g) => sum + (Array.isArray(g.rules) ? g.rules.length : 0),
        0
      )
      const dnsRulesCount = (this.draft?.dns?.rules || []).reduce(
        (sum, g) => sum + (Array.isArray(g.rules) ? g.rules.length : 0),
        0
      )
      return [
        { id: 'nodes', label: '节点池', icon: 'nodes', count: this.effectiveNodes.length },
        { id: 'groups', label: '代理组', icon: 'server', count: (this.draft?.groups || []).length },
        { id: 'routing', label: '流量路由', icon: 'connection', count: routingRulesCount },
        { id: 'dns', label: 'DNS 分流', icon: 'monitor', count: dnsRulesCount },
        { id: 'geo', label: 'Geo 源与模板', icon: 'document', count: this.geoSources.length }
      ]
    },
    tabDiagnostics() {
      const counts = {
        nodes: { errors: 0, warnings: 0 },
        groups: { errors: 0, warnings: 0 },
        routing: { errors: 0, warnings: 0 },
        dns: { errors: 0, warnings: 0 },
        geo: { errors: 0, warnings: 0 }
      }
      if (!this.previewResult) return counts
      for (const diag of this.previewResult.validation_diagnostics || []) {
        const tab = diag?.location?.tab
        if (tab && counts[tab]) counts[tab].errors += 1
      }
      for (const warn of this.previewResult.warnings || []) {
        const tab = warn?.location?.tab
        if (tab && counts[tab]) counts[tab].warnings += 1
      }
      return counts
    }
  },
  watch: {
    draft: {
      deep: true,
      handler() {
        this.schedulePreview()
      }
    },
    previewTarget() {
      this.schedulePreview()
    },
    previewPlatform() {
      this.schedulePreview()
    },
    geoSources() {
      this.schedulePreview()
    }
  },
  created() {
    this.initialize()
  },
  beforeDestroy() {
    clearTimeout(this.previewTimer)
    if (this.previewCancelSource) {
      this.previewCancelSource.cancel('unmounted')
      this.previewCancelSource = null
    }
  },
  methods: {
    formatSyncTime,
    async initialize() {
      this.loading = true
      this.loadError = ''
      try {
        const res = await routerBootstrap()
        const data = (res && res.data) || {}
        this.profiles = Array.isArray(data.profiles) ? data.profiles : []
        this.activeProfileId = data.active_profile_id || ''
        this.allNodes = Array.isArray(data.nodes) ? data.nodes : []
        this.geoSources = Array.isArray(data.geo_sources) ? data.geo_sources : []
        this.defaultTemplates = data.default_templates || {}
        const preferred =
          this.profiles.find((p) => p.id === this.activeProfileId) ||
          this.profiles.find((p) => p.is_active) ||
          this.profiles[0]
        if (preferred) {
          await this.loadProfile(preferred.id)
        } else {
          this.selectedProfileId = ''
          this.draft = null
          this.savedSnapshot = ''
        }
      } catch (err) {
        this.loadError = (err && err.message) || '加载路由规则工作台失败'
      } finally {
        this.loading = false
      }
    },
    async refreshBootstrapMeta() {
      const res = await routerBootstrap()
      const data = (res && res.data) || {}
      this.profiles = Array.isArray(data.profiles) ? data.profiles : []
      this.activeProfileId = data.active_profile_id || ''
      this.allNodes = Array.isArray(data.nodes) ? data.nodes : []
      this.geoSources = Array.isArray(data.geo_sources) ? data.geo_sources : []
      if (data.default_templates) {
        this.defaultTemplates = data.default_templates
      }
    },
    async loadProfile(id) {
      const res = await getRouterProfile(id)
      const data = (res && res.data) || {}
      if (data.default_templates) {
        this.defaultTemplates = data.default_templates
      }
      const normalized = normalizeDraft(data)
      normalized.nodes = syncEffectiveNodes(normalized, this.allNodes)
      this.selectedProfileId = normalized.profile.id
      this.draft = normalized
      this.savedSnapshot = JSON.stringify(normalized)
    },
    async handleProfileSwitch(nextId) {
      if (!nextId || nextId === this.selectedProfileId) return
      if (this.isDirty) {
        try {
          await MessageBox.confirm(
            '当前方案有未保存的更改，确定放弃更改并切换方案吗？',
            '切换路由方案',
            { confirmButtonText: '放弃并切换', cancelButtonText: '取消', type: 'warning' }
          )
        } catch (_) {
          return
        }
      }
      this.busy = true
      try {
        await this.loadProfile(nextId)
      } finally {
        this.busy = false
      }
    },
    updateProfileField(field, value) {
      if (!this.draft) return
      this.$set(this.draft.profile, field, value)
      if (field === 'use_all_panel_nodes' || field === 'node_ids') {
        this.$set(this.draft, 'nodes', syncEffectiveNodes(this.draft, this.allNodes))
      }
    },
    handleToggleAllPanel(value) {
      this.updateProfileField('use_all_panel_nodes', Boolean(value))
    },
    handleToggleBinding({ nodeId, bound }) {
      if (!this.draft) return
      const current = Array.isArray(this.draft.profile.node_ids)
        ? this.draft.profile.node_ids.slice()
        : []
      const nextIds = bound
        ? Array.from(new Set([...current, nodeId]))
        : current.filter((id) => id !== nodeId)
      this.updateProfileField('node_ids', nextIds)
    },
    handleUpdateGroups(groups) {
      if (!this.draft) return
      this.$set(this.draft, 'groups', groups)
    },
    handleUpdateRouting(routing) {
      if (!this.draft) return
      this.$set(this.draft, 'routing', routing)
    },
    handleUpdateDns(dns) {
      if (!this.draft) return
      this.$set(this.draft, 'dns', dns)
    },
    handleUpdateTemplates(templates) {
      if (!this.draft) return
      this.$set(this.draft, 'templates', templates)
    },
    revertDraft() {
      if (!this.savedSnapshot) return
      this.draft = JSON.parse(this.savedSnapshot)
      Message.info('已还原至上次保存的状态')
    },
    async handleSaveDraft() {
      if (!this.draft || this.saving) return
      if (!String(this.draft.profile.name || '').trim()) {
        Message.error('请填写方案名称')
        return
      }
      this.saving = true
      try {
        const payload = deepClone(this.draft)
        payload.nodes = syncEffectiveNodes(payload, this.allNodes)
        const res = await saveRouterProfile(payload)
        const saved = normalizeDraft((res && res.data) || payload)
        await this.refreshBootstrapMeta()
        saved.nodes = syncEffectiveNodes(saved, this.allNodes)
        this.draft = saved
        this.savedSnapshot = JSON.stringify(saved)
        Message.success(`已保存方案「${saved.profile.name}」`)
      } finally {
        this.saving = false
      }
    },
    async handleActivateProfile() {
      if (!this.draft || this.activating) return
      this.activating = true
      try {
        await activateRouterProfile(this.draft.profile.id)
        await this.refreshBootstrapMeta()
        this.$set(this.draft.profile, 'is_active', true)
        if (!this.isDirty) {
          this.savedSnapshot = JSON.stringify(this.draft)
        }
        Message.success(`已将「${this.draft.profile.name}」设为全局启用方案`)
      } finally {
        this.activating = false
      }
    },
    async handleDeleteProfile() {
      if (!this.draft || this.draft.profile.is_active || this.profiles.length <= 1) return
      try {
        await MessageBox.confirm(
          `确定删除路由方案「${this.draft.profile.name}」(${this.draft.profile.id}) 吗？`,
          '删除路由方案',
          { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' }
        )
      } catch (_) {
        return
      }
      this.busy = true
      try {
        const deletedId = this.draft.profile.id
        await deleteRouterProfile(deletedId)
        await this.refreshBootstrapMeta()
        const next =
          this.profiles.find((p) => p.is_active) || this.profiles[0]
        if (next) {
          await this.loadProfile(next.id)
        } else {
          this.draft = null
          this.selectedProfileId = ''
          this.savedSnapshot = ''
        }
        Message.success(`已删除方案 ${deletedId}`)
      } finally {
        this.busy = false
      }
    },
    openCreateProfile() {
      const id = uniqueId(
        'profile',
        this.profiles.map((p) => p.id)
      )
      this.createForm = { id, name: '新路由方案' }
      this.createDialogOpen = true
    },
    async submitCreateProfile() {
      const id = String(this.createForm.id || '').trim()
      const name = String(this.createForm.name || '').trim()
      if (!ID_PATTERN.test(id)) {
        Message.error('方案 ID 仅支持字母、数字、下划线、横线和点号，且不能以点号开头')
        return
      }
      if (!name) {
        Message.error('请填写方案名称')
        return
      }
      if (this.profiles.some((p) => p.id === id)) {
        Message.error(`方案 ID「${id}」已存在`)
        return
      }
      this.creatingProfile = true
      try {
        const draft = createNewProfileDraft(id, name)
        draft.nodes = syncEffectiveNodes(draft, this.allNodes)
        await saveRouterProfile(draft)
        await this.refreshBootstrapMeta()
        await this.loadProfile(id)
        this.createDialogOpen = false
        Message.success(`已创建方案「${name}」`)
      } finally {
        this.creatingProfile = false
      }
    },
    openImportDae() {
      this.importForm = {
        profile_id: this.selectedProfileId || 'default',
        name: this.draft ? this.draft.profile.name : 'dae 导入方案',
        content: ''
      }
      this.importDialogOpen = true
    },
    handleDaeFileSelect(event) {
      const file = event.target.files && event.target.files[0]
      if (!file) return
      const reader = new FileReader()
      reader.onload = () => {
        this.importForm.content = String(reader.result || '')
      }
      reader.readAsText(file)
      event.target.value = ''
    },
    async submitImportDae() {
      const profileId = String(this.importForm.profile_id || '').trim()
      const name = String(this.importForm.name || '').trim()
      const content = String(this.importForm.content || '')
      if (!ID_PATTERN.test(profileId)) {
        Message.error('目标方案 ID 格式无效')
        return
      }
      if (!content.trim()) {
        Message.error('请粘贴或选择 config.dae 内容')
        return
      }
      this.importingDae = true
      try {
        const res = await importRouterDae({
          profile_id: profileId,
          name: name || profileId,
          content
        })
        const data = (res && res.data) || {}
        await this.refreshBootstrapMeta()
        const importedDraft = normalizeDraft(data.draft_ir || {})
        importedDraft.nodes = syncEffectiveNodes(importedDraft, this.allNodes)
        this.selectedProfileId = importedDraft.profile.id
        this.draft = importedDraft
        this.savedSnapshot = JSON.stringify(importedDraft)
        this.importDialogOpen = false
        const warnCount = Array.isArray(data.warnings) ? data.warnings.length : 0
        Message.success(
          `已导入 dae 配置至方案「${importedDraft.profile.name}」${
            warnCount ? `（含 ${warnCount} 条提示）` : ''
          }`
        )
      } finally {
        this.importingDae = false
      }
    },
    async handleSaveNode({ node, bindToProfile = false, silent = false }) {
      const res = await saveRouterNode(node)
      const saved = (res && res.data) || node
      const existsIdx = this.allNodes.findIndex((n) => n.id === saved.id)
      if (existsIdx >= 0) {
        this.$set(this.allNodes, existsIdx, saved)
      } else {
        this.allNodes.push(saved)
      }
      if (this.draft) {
        if (bindToProfile) {
          const nextIds = Array.from(new Set([...(this.draft.profile.node_ids || []), saved.id]))
          this.$set(this.draft.profile, 'node_ids', nextIds)
        }
        this.$set(this.draft, 'nodes', syncEffectiveNodes(this.draft, this.allNodes))
      }
      if (!silent) {
        Message.success(`已保存节点「${saved.name || saved.id}」`)
      }
      return saved
    },
    async handleDeleteNode(nodeId) {
      await deleteRouterNode(nodeId)
      this.allNodes = this.allNodes.filter((n) => n.id !== nodeId)
      if (this.draft) {
        this.$set(
          this.draft.profile,
          'node_ids',
          (this.draft.profile.node_ids || []).filter((id) => id !== nodeId)
        )
        this.$set(
          this.draft,
          'groups',
          (this.draft.groups || []).map((g) =>
            g.matcher_type === 'explicit' && Array.isArray(g.members)
              ? { ...g, members: g.members.filter((id) => id !== nodeId) }
              : g
          )
        )
        this.$set(this.draft, 'nodes', syncEffectiveNodes(this.draft, this.allNodes))
      }
      Message.success(`已删除节点 ${nodeId}`)
    },
    async handleSaveGeoSource(source) {
      const res = await saveRouterGeoSource(source)
      const saved = (res && res.data) || source
      const idx = this.geoSources.findIndex((g) => g.id === saved.id)
      if (idx >= 0) {
        this.$set(this.geoSources, idx, saved)
      } else {
        this.geoSources.push(saved)
      }
      Message.success(`已保存 Geo 源「${saved.name}」`)
      return saved
    },
    async handleDeleteGeoSource(id) {
      await deleteRouterGeoSource(id)
      this.geoSources = this.geoSources.filter((g) => g.id !== id)
      if (this.draft && this.draft.profile.geo_source_id === id) {
        this.$set(this.draft.profile, 'geo_source_id', null)
      }
      Message.success(`已删除 Geo 源 ${id}`)
    },
    async handleSyncGeoSource(id) {
      const res = await syncRouterGeoSource(id)
      const data = (res && res.data) || {}
      if (data.geo_source) {
        const idx = this.geoSources.findIndex((g) => g.id === data.geo_source.id)
        if (idx >= 0) {
          this.$set(this.geoSources, idx, data.geo_source)
        } else {
          this.geoSources.push(data.geo_source)
        }
      } else {
        await this.refreshBootstrapMeta()
      }
      Message.success(
        `同步完成：${data.geosite_tags_count || 0} 个 GeoSite 标签，${data.geoip_tags_count || 0} 个 GeoIP 标签`
      )
      return data
    },
    handleTargetChange(nextTarget) {
      this.previewTarget = nextTarget
      const meta = TARGET_OPTIONS.find((item) => item.value === nextTarget)
      if (meta && meta.defaultPlatform) {
        this.previewPlatform = meta.defaultPlatform
      }
    },
    handleLocate(location) {
      if (!location || !location.tab) return
      this.activeModule = location.tab
      this.locateSeq += 1
      this.locateTarget = { ...location, seq: this.locateSeq }
    },
    schedulePreview() {
      clearTimeout(this.previewTimer)
      if (!this.draft) {
        this.previewResult = null
        this.previewError = ''
        return
      }
      this.previewTimer = setTimeout(() => {
        this.runPreview()
      }, 260)
    },
    async runPreview() {
      if (!this.draft) return
      if (this.previewCancelSource) {
        this.previewCancelSource.cancel('superseded')
      }
      const source = axios.CancelToken.source()
      this.previewCancelSource = source
      const seq = ++this.previewSeq
      this.previewLoading = true
      this.previewError = ''
      const draftPayload = deepClone(this.draft)
      draftPayload.nodes = syncEffectiveNodes(draftPayload, this.allNodes)
      try {
        const res = await previewRouterConfig(
          {
            profile_id: draftPayload.profile.id,
            draft_ir: draftPayload,
            target: this.previewTarget,
            platform: this.previewPlatform
          },
          { cancelToken: source.token }
        )
        if (seq !== this.previewSeq) return
        this.previewResult = (res && res.data) || null
      } catch (err) {
        if (axios.isCancel(err) || seq !== this.previewSeq) return
        this.previewError = (err && err.message) || '配置预览生成失败'
      } finally {
        if (seq === this.previewSeq) {
          this.previewLoading = false
        }
      }
    }
  }
}
</script>

<style scoped>
.router-workbench {
  display: grid;
  gap: 14px;
  padding-top: 14px;
  color: var(--ink);
  min-width: 0;
}
.router-loading-state,
.router-error-state,
.router-empty-workbench {
  display: grid;
  justify-items: center;
  gap: 10px;
  padding: 28px 16px;
  color: var(--ink-2);
  border: 1px dashed var(--control-border);
  border-radius: var(--r-md);
}
.router-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid var(--rim);
  border-radius: var(--r-md);
  background: var(--glass);
}
.router-toolbar__left,
.router-toolbar__right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.router-profile-picker {
  width: min(100%, 260px);
}
.router-meta-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 14px;
  border: 1px solid var(--hairline);
  border-radius: var(--r-sm);
  background: var(--glass-soft);
}
.router-meta-field {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex: 1 1 240px;
  min-width: 0;
}
.router-meta-field input {
  flex: 1;
  min-width: 0;
  max-width: 320px;
}
.router-meta-info {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 12.5px;
  color: var(--ink-2);
}
.router-module-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.router-module-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.router-module-count {
  font-family: var(--mono);
  font-size: 12px;
  opacity: 0.85;
}
.router-split {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(360px, 0.95fr);
  gap: 16px;
  align-items: start;
  min-width: 0;
}
.router-split__editor,
.router-split__inspector {
  min-width: 0;
}
.router-split__inspector {
  position: sticky;
  top: 12px;
}
@media (max-width: 1180px) {
  .router-split {
    grid-template-columns: minmax(0, 1fr);
  }
  .router-split__inspector {
    position: static;
  }
}
.router-native-input {
  min-height: 36px;
  padding: 6px 10px;
  border: 1px solid var(--control-border);
  border-radius: var(--r-sm);
  background: var(--control-fill);
  color: var(--ink);
  font-size: 13px;
}
.router-textarea {
  width: 100%;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--control-border);
  background: var(--control-fill);
  color: var(--ink);
  resize: vertical;
  line-height: 1.45;
}
.router-form-grid {
  display: grid;
  gap: 12px;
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
.router-field__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-file-label {
  cursor: pointer;
}
.router-muted {
  margin: 0;
  color: var(--ink-2);
  font-size: 13px;
}
.router-mono {
  font-family: var(--mono);
  font-size: 12px;
}
.router-danger-btn {
  color: var(--bad-fg);
}
.router-sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
</style>

<style>
.router-dialog {
  max-width: 680px;
}
</style>
