<template>
  <div class="router-section">
    <div class="router-section__head">
      <div>
        <h3>Geo 源与底座模板</h3>
        <p class="router-muted">
          绑定 GeoSite / GeoIP 规则数据源并同步标签索引；按需覆盖四端客户端底座模板。
        </p>
      </div>
      <div class="router-actions">
        <button
          type="button"
          class="cap small"
          :class="{ primary: subTab === 'geo' }"
          @click="subTab = 'geo'"
        >
          Geo 数据源 ({{ geoSources.length }})
        </button>
        <button
          type="button"
          class="cap small"
          :class="{ primary: subTab === 'templates' }"
          @click="subTab = 'templates'"
        >
          客户端底座模板 ({{ enabledTemplatesCount }}/4)
        </button>
      </div>
    </div>

    <!-- Geo Sources Sub-tab -->
    <template v-if="subTab === 'geo'">
      <div
        id="router-geo-binding"
        class="router-card router-card--subtle"
        :class="{ 'is-highlighted': highlightKey === 'geo-binding' }"
      >
        <div class="router-binding-row">
          <div>
            <strong>当前方案绑定的 Geo 源 (geo_source_id)</strong>
            <p class="router-muted">
              绑定并同步后，路由与 DNS 规则支持 GeoSite / GeoIP 标签联想，且 Shadowrocket 可自动切片下发。
            </p>
          </div>
          <div class="router-binding-select">
            <liquid-select
              :value="draft.profile.geo_source_id || ''"
              @input="$emit('change-geo-source', $event || null)"
            >
              <option value="" label="不绑定 Geo 源" />
              <option
                v-for="src in geoSources"
                :key="src.id"
                :value="src.id"
                :label="`${src.name} (${src.id})`"
              />
            </liquid-select>
          </div>
        </div>
      </div>

      <div class="router-subhead">
        <strong>全局 Geo 源列表</strong>
        <button class="cap primary small" type="button" @click="openCreateGeo">
          <app-icon name="plus" />新增 Geo 源
        </button>
      </div>

      <div v-if="!geoSources.length" class="router-empty">
        暂无 Geo 数据源，点击右上角「新增 Geo 源」创建（默认预填 Loyalsoldier 规则源地址）。
      </div>

      <div v-else class="router-geo-list">
        <div
          v-for="src in geoSources"
          :key="src.id"
          class="router-card"
        >
          <div class="router-geo-head">
            <div class="router-geo-title">
              <strong>{{ src.name }}</strong>
              <span class="router-mono">{{ src.id }}</span>
              <span v-if="draft.profile.geo_source_id === src.id" class="chip ok">当前已绑定</span>
              <span class="chip info">GeoSite: {{ geositeCount(src) }}</span>
              <span class="chip violet">GeoIP: {{ geoipCount(src) }}</span>
            </div>
            <div class="router-actions">
              <button
                class="cap small"
                type="button"
                :disabled="syncingId === src.id"
                @click="handleSync(src.id)"
              >
                <app-icon :name="syncingId === src.id ? 'loading' : 'refresh'" />
                {{ syncingId === src.id ? '同步中...' : '立即同步' }}
              </button>
              <button
                class="cap small"
                type="button"
                @click="toggleTagBrowser(src.id)"
              >
                <app-icon name="search" />
                {{ inspectSourceId === src.id ? '收起标签' : '查标签' }}
              </button>
              <button class="cap small" type="button" @click="openEditGeo(src)">
                <app-icon name="edit" />编辑
              </button>
              <button
                class="cap small router-danger-btn"
                type="button"
                @click="confirmDeleteGeo(src)"
              >
                <app-icon name="delete" />删除
              </button>
            </div>
          </div>

          <div class="router-geo-meta">
            <span>上次同步：{{ formatSyncTime(src.last_synced_at) }}</span>
            <span>自动同步间隔：{{ src.auto_sync_hours || 24 }} 小时</span>
          </div>
          <div class="router-geo-urls">
            <div v-if="src.geosite_dat_url"><span class="router-muted">geosite.dat：</span><span class="router-mono">{{ src.geosite_dat_url }}</span></div>
            <div v-if="src.geoip_dat_url"><span class="router-muted">geoip.dat：</span><span class="router-mono">{{ src.geoip_dat_url }}</span></div>
            <div v-if="src.geoip_mmdb_url"><span class="router-muted">Country.mmdb：</span><span class="router-mono">{{ src.geoip_mmdb_url }}</span></div>
          </div>

          <!-- Tag Browser -->
          <div v-if="inspectSourceId === src.id" class="router-tag-browser">
            <div class="search-box">
              <app-icon name="search" />
              <input
                v-model.trim="tagQuery"
                placeholder="输入关键词检索已同步的 GeoSite / GeoIP 标签..."
                @input="scheduleTagSearch"
              />
            </div>
            <div v-if="tagsLoading" class="router-muted">正在检索标签...</div>
            <div v-else-if="tagResult" class="router-tag-columns">
              <div>
                <div class="router-muted">GeoSite 匹配 ({{ (tagResult.geosite || []).length }})</div>
                <div class="router-tag-chips">
                  <span v-for="t in (tagResult.geosite || []).slice(0, 40)" :key="'gs-' + t" class="chip">
                    {{ t }}
                  </span>
                  <span v-if="!(tagResult.geosite || []).length" class="router-muted">无匹配</span>
                </div>
              </div>
              <div>
                <div class="router-muted">GeoIP 匹配 ({{ (tagResult.geoip || []).length }})</div>
                <div class="router-tag-chips">
                  <span v-for="t in (tagResult.geoip || []).slice(0, 40)" :key="'gi-' + t" class="chip">
                    {{ t }}
                  </span>
                  <span v-if="!(tagResult.geoip || []).length" class="router-muted">无匹配</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Client Base Templates Sub-tab -->
    <template v-else>
      <div class="router-actions">
        <button
          v-for="client in clientOptions"
          :key="client.value"
          type="button"
          class="cap small"
          :class="{ primary: selectedClient === client.value }"
          @click="selectedClient = client.value"
        >
          {{ client.label }}
          <span v-if="isTemplateEnabled(client.value)">●</span>
        </button>
      </div>

      <div
        :id="`router-template-${selectedClient}`"
        class="router-card"
        :class="{ 'is-highlighted': highlightKey === `template:${selectedClient}` }"
      >
        <div class="router-template-head">
          <div>
            <strong>{{ selectedClientMeta.label }} 底座模板覆盖</strong>
            <p class="router-muted">{{ selectedClientMeta.desc }}</p>
          </div>
          <div class="router-actions">
            <liquid-switch
              :value="Boolean(activeOverride && activeOverride.enabled)"
              active-text="启用覆盖"
              inactive-text="使用内置"
              @input="toggleTemplateOverride($event)"
            />
            <button class="cap small" type="button" @click="loadDefaultTemplate">
              <app-icon name="refresh-left" />载入默认模板
            </button>
            <button
              v-if="activeOverride"
              class="cap small router-danger-btn"
              type="button"
              @click="clearTemplateOverride"
            >
              <app-icon name="delete" />移除覆盖
            </button>
          </div>
        </div>

        <div class="router-vars-box">
          <span class="router-muted">可用占位变量：</span>
          <span
            v-for="v in selectedVariables"
            :key="v.name"
            class="chip"
            :title="v.desc"
          >
            {{ v.name }} · {{ v.desc }}
          </span>
        </div>

        <textarea
          class="router-textarea router-mono"
          rows="14"
          spellcheck="false"
          :value="currentTemplateContent"
          placeholder="点击「载入默认模板」或直接输入自定义客户端底座模板..."
          @input="updateTemplateContent($event.target.value)"
        />
      </div>
    </template>

    <!-- Geo Source Create / Edit Dialog -->
    <ui-dialog
      append-to-body
      :title="isNewGeo ? '新增 Geo 数据源' : '编辑 Geo 数据源'"
      :visible.sync="geoDialogOpen"
      width="92%"
      custom-class="router-dialog"
    >
      <div v-if="editingGeo" class="router-form-grid">
        <div class="router-field-row">
          <label class="router-field">
            <span>数据源 ID</span>
            <liquid-input
              v-model.trim="editingGeo.id"
              :disabled="!isNewGeo"
              placeholder="例如：loyalsoldier"
            />
          </label>
          <label class="router-field">
            <span>名称</span>
            <liquid-input v-model.trim="editingGeo.name" placeholder="Loyalsoldier 规则源" />
          </label>
          <label class="router-field router-field--narrow">
            <span>自动同步周期（小时）</span>
            <liquid-number-input v-model.number="editingGeo.auto_sync_hours" :min="1" :max="720" />
          </label>
        </div>

        <label class="router-field">
          <span>geosite.dat 下载地址</span>
          <liquid-input
            v-model.trim="editingGeo.geosite_dat_url"
            placeholder="https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat"
          />
        </label>
        <label class="router-field">
          <span>geoip.dat 下载地址</span>
          <liquid-input
            v-model.trim="editingGeo.geoip_dat_url"
            placeholder="https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat"
          />
        </label>
        <label class="router-field">
          <span>Country.mmdb 下载地址（可选）</span>
          <liquid-input
            v-model.trim="editingGeo.geoip_mmdb_url"
            placeholder="https://github.com/Loyalsoldier/geoip/releases/latest/download/Country.mmdb"
          />
        </label>
        <label class="router-field">
          <span>Shadowrocket RULE-SET URL 模板（可选，留空使用面板内置切片）</span>
          <liquid-input
            v-model.trim="editingGeo.sr_ruleset_url_template"
            placeholder="留空默认由面板 /api/auth/geo/sr/... 自动切片"
          />
        </label>
      </div>

      <div slot="footer" class="dialog-footer">
        <liquid-button @click="geoDialogOpen = false">取消</liquid-button>
        <liquid-button type="primary" :loading="savingGeo" @click="submitGeoSource">
          保存数据源
        </liquid-button>
      </div>
    </ui-dialog>
  </div>
</template>

<script>
import { searchRouterGeoTags } from '@/api/router'
import { Message, MessageBox } from '@/utils/liquid-feedback'
import {
  CLIENT_OPTIONS,
  FALLBACK_DEFAULT_TEMPLATES,
  ID_PATTERN,
  TEMPLATE_VARIABLES,
  deepClone,
  formatSyncTime,
  uniqueId
} from './constants'

export default {
  name: 'RouterGeoTemplatesTab',
  props: {
    draft: { type: Object, required: true },
    geoSources: { type: Array, default: () => [] },
    defaultTemplates: { type: Object, default: () => ({}) },
    locateTarget: { type: Object, default: null },
    onSaveGeoSource: { type: Function, required: true },
    onDeleteGeoSource: { type: Function, required: true },
    onSyncGeoSource: { type: Function, required: true }
  },
  data() {
    return {
      subTab: 'geo',
      selectedClient: 'clash',
      clientOptions: CLIENT_OPTIONS,
      geoDialogOpen: false,
      isNewGeo: false,
      editingGeo: null,
      savingGeo: false,
      syncingId: '',
      inspectSourceId: '',
      tagQuery: '',
      tagResult: null,
      tagsLoading: false,
      tagTimer: null,
      highlightKey: '',
      highlightTimer: null
    }
  },
  computed: {
    enabledTemplatesCount() {
      return (this.draft.templates || []).filter((t) => t.enabled).length
    },
    selectedClientMeta() {
      return (
        this.clientOptions.find((c) => c.value === this.selectedClient) || this.clientOptions[0]
      )
    },
    selectedVariables() {
      return TEMPLATE_VARIABLES[this.selectedClient] || []
    },
    activeOverride() {
      return (this.draft.templates || []).find((t) => t.client_type === this.selectedClient) || null
    },
    currentTemplateContent() {
      if (this.activeOverride) return this.activeOverride.template_content || ''
      return this.resolvedDefaultTemplate(this.selectedClient)
    }
  },
  watch: {
    locateTarget: {
      immediate: true,
      handler(target) {
        if (!target || target.tab !== 'geo') return
        if (target.entity_id && String(target.entity_id).startsWith('template:')) {
          const client = String(target.entity_id).slice('template:'.length)
          this.subTab = 'templates'
          if (this.clientOptions.some((c) => c.value === client)) {
            this.selectedClient = client
          }
          this.highlightKey = target.entity_id
        } else {
          this.subTab = 'geo'
          this.highlightKey = 'geo-binding'
        }
        clearTimeout(this.highlightTimer)
        this.highlightTimer = setTimeout(() => {
          this.highlightKey = ''
        }, 3000)
      }
    }
  },
  beforeDestroy() {
    clearTimeout(this.tagTimer)
    clearTimeout(this.highlightTimer)
  },
  methods: {
    formatSyncTime,
    geositeCount(src) {
      return Array.isArray(src.available_geosite_tags) ? src.available_geosite_tags.length : 0
    },
    geoipCount(src) {
      return Array.isArray(src.available_geoip_tags) ? src.available_geoip_tags.length : 0
    },
    resolvedDefaultTemplate(client) {
      return (
        (this.defaultTemplates && this.defaultTemplates[client]) ||
        FALLBACK_DEFAULT_TEMPLATES[client] ||
        ''
      )
    },
    isTemplateEnabled(client) {
      return (this.draft.templates || []).some((t) => t.client_type === client && t.enabled)
    },
    openCreateGeo() {
      this.isNewGeo = true
      this.editingGeo = {
        id: uniqueId('loyalsoldier', this.geoSources.map((g) => g.id)),
        name: 'Loyalsoldier 规则源',
        geosite_dat_url:
          'https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geosite.dat',
        geoip_dat_url:
          'https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/geoip.dat',
        geoip_mmdb_url:
          'https://github.com/Loyalsoldier/geoip/releases/latest/download/Country.mmdb',
        sr_ruleset_url_template: '',
        auto_sync_hours: 24
      }
      this.geoDialogOpen = true
    },
    openEditGeo(src) {
      this.isNewGeo = false
      this.editingGeo = {
        id: src.id,
        name: src.name || '',
        geosite_dat_url: src.geosite_dat_url || '',
        geoip_dat_url: src.geoip_dat_url || '',
        geoip_mmdb_url: src.geoip_mmdb_url || '',
        sr_ruleset_url_template: src.sr_ruleset_url_template || '',
        auto_sync_hours: Number(src.auto_sync_hours) || 24
      }
      this.geoDialogOpen = true
    },
    async submitGeoSource() {
      if (!this.editingGeo) return
      if (!ID_PATTERN.test(this.editingGeo.id || '')) {
        Message.error('Geo 源 ID 格式无效，请使用字母、数字、下划线或横线')
        return
      }
      if (!String(this.editingGeo.name || '').trim()) {
        Message.error('请填写数据源名称')
        return
      }
      this.savingGeo = true
      try {
        const payload = {
          id: this.editingGeo.id.trim(),
          name: this.editingGeo.name.trim(),
          geosite_dat_url: String(this.editingGeo.geosite_dat_url || '').trim(),
          geoip_dat_url: String(this.editingGeo.geoip_dat_url || '').trim(),
          geoip_mmdb_url: String(this.editingGeo.geoip_mmdb_url || '').trim(),
          sr_ruleset_url_template: String(this.editingGeo.sr_ruleset_url_template || '').trim(),
          auto_sync_hours: Math.max(1, Number(this.editingGeo.auto_sync_hours) || 24)
        }
        const saved = await this.onSaveGeoSource(payload)
        if (this.isNewGeo && !this.draft.profile.geo_source_id && saved && saved.id) {
          this.$emit('change-geo-source', saved.id)
        }
        this.geoDialogOpen = false
      } finally {
        this.savingGeo = false
      }
    },
    async handleSync(id) {
      this.syncingId = id
      try {
        await this.onSyncGeoSource(id)
        if (this.inspectSourceId === id) {
          this.fetchTagsNow()
        }
      } finally {
        this.syncingId = ''
      }
    },
    async confirmDeleteGeo(src) {
      try {
        await MessageBox.confirm(
          `确定删除 Geo 源「${src.name}」(${src.id}) 及其本地缓存吗？`,
          '删除 Geo 源',
          { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' }
        )
        await this.onDeleteGeoSource(src.id)
        if (this.inspectSourceId === src.id) {
          this.inspectSourceId = ''
          this.tagResult = null
        }
      } catch (_) {
        // canceled
      }
    },
    toggleTagBrowser(id) {
      if (this.inspectSourceId === id) {
        this.inspectSourceId = ''
        this.tagResult = null
        return
      }
      this.inspectSourceId = id
      this.tagQuery = ''
      this.fetchTagsNow()
    },
    scheduleTagSearch() {
      clearTimeout(this.tagTimer)
      this.tagTimer = setTimeout(() => {
        this.fetchTagsNow()
      }, 180)
    },
    fetchTagsNow() {
      if (!this.inspectSourceId) return
      const id = this.inspectSourceId
      this.tagsLoading = true
      searchRouterGeoTags(id, this.tagQuery)
        .then((res) => {
          if (this.inspectSourceId !== id) return
          this.tagResult = res && res.data ? res.data : { geosite: [], geoip: [] }
        })
        .catch(() => {
          if (this.inspectSourceId === id) this.tagResult = { geosite: [], geoip: [] }
        })
        .finally(() => {
          if (this.inspectSourceId === id) this.tagsLoading = false
        })
    },
    upsertTemplate(patch) {
      const next = deepClone(this.draft.templates || [])
      const idx = next.findIndex((t) => t.client_type === this.selectedClient)
      if (idx >= 0) {
        next[idx] = { ...next[idx], ...patch }
      } else {
        next.push({
          client_type: this.selectedClient,
          template_content:
            patch.template_content !== undefined
              ? patch.template_content
              : this.resolvedDefaultTemplate(this.selectedClient),
          enabled: patch.enabled !== undefined ? patch.enabled : true
        })
      }
      this.$emit('change-templates', next)
    },
    toggleTemplateOverride(enabled) {
      this.upsertTemplate({ enabled })
    },
    updateTemplateContent(content) {
      this.upsertTemplate({
        template_content: content,
        enabled: this.activeOverride ? this.activeOverride.enabled : true
      })
    },
    loadDefaultTemplate() {
      this.upsertTemplate({
        template_content: this.resolvedDefaultTemplate(this.selectedClient),
        enabled: this.activeOverride ? this.activeOverride.enabled : true
      })
      Message.success(`已载入 ${this.selectedClientMeta.label} 默认底座模板`)
    },
    clearTemplateOverride() {
      const next = deepClone(this.draft.templates || []).filter(
        (t) => t.client_type !== this.selectedClient
      )
      this.$emit('change-templates', next)
    }
  }
}
</script>

<style scoped>
.router-section {
  display: grid;
  gap: 14px;
}
.router-section__head,
.router-subhead,
.router-geo-head,
.router-template-head,
.router-binding-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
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
.router-geo-title,
.router-geo-meta,
.router-vars-box,
.router-tag-chips {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.router-card {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--rim);
  border-radius: var(--r-sm);
  background: var(--glass-soft);
}
.router-card--subtle {
  background: var(--glass);
}
.router-card.is-highlighted {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 30%, transparent);
}
.router-binding-select {
  width: min(100%, 280px);
}
.router-geo-list {
  display: grid;
  gap: 12px;
}
.router-geo-meta {
  color: var(--ink-2);
  font-size: 12.5px;
}
.router-geo-urls {
  display: grid;
  gap: 4px;
  overflow-wrap: anywhere;
}
.router-tag-browser {
  display: grid;
  gap: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--hairline);
}
.router-tag-columns {
  display: grid;
  gap: 10px;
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
.router-mono {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--ink-2);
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
  flex: 1 1 200px;
  min-width: 0;
  font-size: 13px;
}
.router-field--narrow {
  flex: 0 1 160px;
}
.router-danger-btn {
  color: var(--bad-fg);
}
.router-empty {
  padding: 24px 16px;
  text-align: center;
  color: var(--ink-2);
  border: 1px dashed var(--control-border);
  border-radius: var(--r-sm);
}
</style>
