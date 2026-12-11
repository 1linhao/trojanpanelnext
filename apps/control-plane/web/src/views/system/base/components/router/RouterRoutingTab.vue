<template>
  <div class="router-section">
    <div class="router-section__head">
      <div>
        <h3>流量路由</h3>
        <p class="router-muted">
          按规则分组优先级（数值越小越优先）从上到下依次匹配，支持复合条件取反、多端适用范围及 Geo 标签联想。
        </p>
      </div>
      <button class="cap primary small" type="button" @click="addGroup">
        <app-icon name="plus" />新增规则分组
      </button>
    </div>

    <div class="router-card router-card--subtle">
      <div class="router-fallback-row">
        <div>
          <strong>默认兜底动作 (routing_fallback)</strong>
          <p class="router-muted">当所有启用规则均未命中时执行的默认出口策略。</p>
        </div>
        <div class="router-fallback-select">
          <liquid-select
            :value="draft.profile.routing_fallback"
            @input="$emit('change-fallback', $event)"
          >
            <option
              v-for="opt in actionOptions"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </liquid-select>
        </div>
      </div>
    </div>

    <div v-if="!draft.routing.length" class="router-empty">
      尚未配置路由规则分组。可点击右上角新增规则分组，或使用顶部「导入 dae」快速导入。
    </div>

    <div v-else class="router-routing-groups">
      <div
        v-for="(group, gIdx) in sortedGroups"
        :id="`router-rgroup-${group.id}`"
        :key="group.id"
        class="router-card router-rgroup"
        :class="{
          'is-disabled': !group.enabled,
          'is-highlighted': highlightGroupId === group.id
        }"
      >
        <div class="router-rgroup__head">
          <div class="router-rgroup__meta">
            <label class="router-inline-field">
              <span class="router-muted">优先级</span>
              <input
                type="number"
                class="router-native-input router-native-input--num"
                :value="group.priority"
                @change="updateGroup(group.id, 'priority', Number($event.target.value) || 0)"
              />
            </label>
            <input
              type="text"
              class="router-native-input router-rgroup__name"
              :value="group.name"
              placeholder="规则分组名称（如：国内直连）"
              @input="updateGroup(group.id, 'name', $event.target.value)"
            />
            <span class="chip">{{ (group.rules || []).length }} 条规则</span>
          </div>
          <div class="router-actions">
            <liquid-switch
              :value="group.enabled"
              active-text="启用"
              inactive-text="停用"
              @input="updateGroup(group.id, 'enabled', $event)"
            />
            <button
              class="cap small"
              type="button"
              @click="toggleCollapse(group.id)"
            >
              {{ collapsedMap[group.id] ? '展开' : '收起' }}
            </button>
            <button
              class="cap small"
              type="button"
              @click="addRule(group.id)"
            >
              <app-icon name="plus" />加规则
            </button>
            <button
              class="cap small router-danger-btn"
              type="button"
              @click="removeGroup(group.id)"
            >
              <app-icon name="delete" />删除组
            </button>
          </div>
        </div>

        <div v-if="!collapsedMap[group.id]" class="router-rule-list">
          <div v-if="!group.rules || !group.rules.length" class="router-muted">
            此分组暂无规则，点击「加规则」添加。
          </div>

          <div
            v-for="(rule, rIdx) in group.rules"
            :id="`router-rrule-${rule.id}`"
            :key="rule.id"
            class="router-rule-card"
            :class="{
              'is-disabled': !rule.enabled,
              'is-highlighted': highlightRuleId === rule.id
            }"
          >
            <div class="router-rule-card__top">
              <div class="router-rule-card__left">
                <label class="router-check" title="启用/停用该规则">
                  <input
                    type="checkbox"
                    :checked="rule.enabled"
                    @change="updateRule(group.id, rIdx, 'enabled', $event.target.checked)"
                  />
                  <span class="router-mono">#{{ gIdx + 1 }}.{{ rIdx + 1 }}</span>
                </label>
                <input
                  type="text"
                  class="router-native-input router-rule-note"
                  :value="rule.note"
                  placeholder="备注（可选）"
                  @input="updateRule(group.id, rIdx, 'note', $event.target.value)"
                />
              </div>

              <div class="router-rule-card__right">
                <div class="router-action-select">
                  <liquid-select
                    :value="rule.action"
                    @input="updateRule(group.id, rIdx, 'action', $event)"
                  >
                    <option
                      v-for="opt in actionOptions"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    />
                  </liquid-select>
                </div>
                <button
                  class="cap small"
                  type="button"
                  :disabled="rIdx === 0"
                  @click="moveRule(group.id, rIdx, -1)"
                >
                  上移
                </button>
                <button
                  class="cap small"
                  type="button"
                  :disabled="rIdx === group.rules.length - 1"
                  @click="moveRule(group.id, rIdx, 1)"
                >
                  下移
                </button>
                <button
                  class="cap small router-danger-btn"
                  type="button"
                  @click="removeRule(group.id, rIdx)"
                >
                  <app-icon name="delete" />
                </button>
              </div>
            </div>

            <!-- Conditions -->
            <div class="router-conditions">
              <div
                v-for="(cond, cIdx) in rule.conditions"
                :key="`${rule.id}-c-${cIdx}`"
                class="router-cond-row"
              >
                <button
                  type="button"
                  class="cap small"
                  :class="{ primary: cond.negate }"
                  title="切换条件取反 (!)"
                  @click="updateCondition(group.id, rIdx, cIdx, 'negate', !cond.negate)"
                >
                  {{ cond.negate ? '! 取反' : '匹配' }}
                </button>
                <div class="router-cond-type">
                  <liquid-select
                    :value="cond.type"
                    @input="updateCondition(group.id, rIdx, cIdx, 'type', $event)"
                  >
                    <option
                      v-for="opt in conditionTypeOptions"
                      :key="opt.value"
                      :value="opt.value"
                      :label="opt.label"
                    />
                  </liquid-select>
                </div>
                <div class="router-cond-value">
                  <input
                    type="text"
                    class="router-native-input"
                    :value="cond.value"
                    :placeholder="conditionPlaceholder(cond.type)"
                    :list="geoDatalistId(cond.type, rule.id, cIdx)"
                    @focus="handleGeoFocus(cond.type, cond.value)"
                    @input="handleConditionValueInput(group.id, rIdx, cIdx, cond.type, $event.target.value)"
                  />
                  <datalist
                    v-if="hasGeoSuggestions(cond.type)"
                    :id="geoDatalistId(cond.type, rule.id, cIdx)"
                  >
                    <option
                      v-for="tag in suggestionsFor(cond.type)"
                      :key="tag"
                      :value="tag"
                    />
                  </datalist>
                </div>
                <button
                  type="button"
                  class="cap small router-danger-btn"
                  :disabled="rule.conditions.length <= 1"
                  title="删除条件"
                  @click="removeCondition(group.id, rIdx, cIdx)"
                >
                  <app-icon name="close" />
                </button>
              </div>
              <div class="router-cond-footer">
                <button
                  type="button"
                  class="cap small"
                  @click="addCondition(group.id, rIdx)"
                >
                  <app-icon name="plus" />追加 AND 条件
                </button>
                <div class="router-client-scope">
                  <span class="router-muted">适用端：</span>
                  <button
                    type="button"
                    class="cap small"
                    :class="{ primary: isClientSelected(rule, 'all') }"
                    @click="toggleRuleClient(group.id, rIdx, 'all')"
                  >
                    全部
                  </button>
                  <button
                    v-for="client in clientOptions"
                    :key="client.value"
                    type="button"
                    class="cap small"
                    :class="{ primary: isClientSelected(rule, client.value) }"
                    @click="toggleRuleClient(group.id, rIdx, client.value)"
                  >
                    {{ client.label }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { searchRouterGeoTags } from '@/api/router'
import {
  CLIENT_OPTIONS,
  CONDITION_TYPE_OPTIONS,
  deepClone,
  moveItem,
  uniqueId
} from './constants'

export default {
  name: 'RouterRoutingTab',
  props: {
    draft: { type: Object, required: true },
    effectiveNodes: { type: Array, default: () => [] },
    activeGeoSource: { type: Object, default: null },
    locateTarget: { type: Object, default: null }
  },
  data() {
    return {
      clientOptions: CLIENT_OPTIONS,
      conditionTypeOptions: CONDITION_TYPE_OPTIONS,
      collapsedMap: {},
      geoSuggestions: { geosite: [], geoip: [] },
      geoQueryTimer: null,
      highlightGroupId: null,
      highlightRuleId: null,
      highlightTimer: null
    }
  },
  computed: {
    sortedGroups() {
      return [...(this.draft.routing || [])].sort(
        (a, b) => (Number(a.priority) || 0) - (Number(b.priority) || 0)
      )
    },
    actionOptions() {
      const base = [
        { value: 'direct', label: '直连 (direct)' },
        { value: 'must_direct', label: '强制直连 (must_direct)' },
        { value: 'block', label: '拦截 (block)' }
      ]
      const groups = (this.draft.groups || []).map((g) => ({
        value: `group:${g.id}`,
        label: `代理组：${g.name || g.id} (group:${g.id})`
      }))
      const nodes = (this.effectiveNodes || []).map((n) => ({
        value: `node:${n.id}`,
        label: `节点：${n.name || n.id} (node:${n.id})`
      }))
      return [...base, ...groups, ...nodes]
    },
    geoSynced() {
      return Boolean(
        this.activeGeoSource &&
          (this.activeGeoSource.last_synced_at ||
            (this.activeGeoSource.available_geosite_tags &&
              this.activeGeoSource.available_geosite_tags.length) ||
            (this.activeGeoSource.available_geoip_tags &&
              this.activeGeoSource.available_geoip_tags.length))
      )
    }
  },
  watch: {
    activeGeoSource: {
      immediate: true,
      handler(src) {
        if (!src) {
          this.geoSuggestions = { geosite: [], geoip: [] }
          return
        }
        this.geoSuggestions = {
          geosite: (src.available_geosite_tags || []).slice(0, 100),
          geoip: (src.available_geoip_tags || []).slice(0, 100)
        }
      }
    },
    locateTarget: {
      immediate: true,
      handler(target) {
        if (!target || target.tab !== 'routing') return
        if (target.group_id) {
          this.$set(this.collapsedMap, target.group_id, false)
          this.highlightGroupId = target.group_id
        }
        this.highlightRuleId = target.rule_id || null
        this.$nextTick(() => {
          const domId = target.rule_id
            ? `router-rrule-${target.rule_id}`
            : target.group_id
              ? `router-rgroup-${target.group_id}`
              : ''
          const el = domId ? document.getElementById(domId) : null
          if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'center' })
        })
        clearTimeout(this.highlightTimer)
        this.highlightTimer = setTimeout(() => {
          this.highlightGroupId = null
          this.highlightRuleId = null
        }, 3000)
      }
    }
  },
  beforeDestroy() {
    clearTimeout(this.geoQueryTimer)
    clearTimeout(this.highlightTimer)
  },
  methods: {
    emitRouting(next) {
      this.$emit('change-routing', next)
    },
    toggleCollapse(groupId) {
      this.$set(this.collapsedMap, groupId, !this.collapsedMap[groupId])
    },
    addGroup() {
      const next = deepClone(this.draft.routing || [])
      const maxP = next.reduce((m, g) => Math.max(m, Number(g.priority) || 0), 0)
      const id = uniqueId(
        'routing',
        next.map((g) => g.id)
      )
      next.push({
        id,
        priority: maxP + 10,
        name: `规则组 ${next.length + 1}`,
        enabled: true,
        rules: [
          {
            id: uniqueId('rule', this.allRuleIds()),
            enabled: true,
            note: '',
            conditions: [{ type: 'domain_suffix', value: '', negate: false }],
            action: this.draft.profile.routing_fallback || 'direct',
            clients: ['all']
          }
        ]
      })
      this.emitRouting(next)
    },
    allRuleIds() {
      return (this.draft.routing || []).flatMap((g) => (g.rules || []).map((r) => r.id))
    },
    updateGroup(groupId, field, value) {
      const next = deepClone(this.draft.routing || [])
      const target = next.find((g) => g.id === groupId)
      if (!target) return
      target[field] = value
      this.emitRouting(next)
    },
    removeGroup(groupId) {
      const next = deepClone(this.draft.routing || []).filter((g) => g.id !== groupId)
      this.emitRouting(next)
    },
    addRule(groupId) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group) return
      this.$set(this.collapsedMap, groupId, false)
      group.rules = group.rules || []
      group.rules.push({
        id: uniqueId('rule', this.allRuleIds()),
        enabled: true,
        note: '',
        conditions: [{ type: 'geosite', value: 'cn', negate: false }],
        action: 'direct',
        clients: ['all']
      })
      this.emitRouting(next)
    },
    updateRule(groupId, ruleIdx, field, value) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group || !group.rules[ruleIdx]) return
      group.rules[ruleIdx][field] = value
      this.emitRouting(next)
    },
    moveRule(groupId, ruleIdx, delta) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group) return
      group.rules = moveItem(group.rules, ruleIdx, ruleIdx + delta)
      this.emitRouting(next)
    },
    removeRule(groupId, ruleIdx) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group) return
      group.rules.splice(ruleIdx, 1)
      this.emitRouting(next)
    },
    addCondition(groupId, ruleIdx) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group || !group.rules[ruleIdx]) return
      group.rules[ruleIdx].conditions.push({ type: 'domain_suffix', value: '', negate: false })
      this.emitRouting(next)
    },
    updateCondition(groupId, ruleIdx, condIdx, field, value) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group || !group.rules[ruleIdx] || !group.rules[ruleIdx].conditions[condIdx]) return
      group.rules[ruleIdx].conditions[condIdx][field] = value
      this.emitRouting(next)
    },
    removeCondition(groupId, ruleIdx, condIdx) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group || !group.rules[ruleIdx] || group.rules[ruleIdx].conditions.length <= 1) return
      group.rules[ruleIdx].conditions.splice(condIdx, 1)
      this.emitRouting(next)
    },
    isClientSelected(rule, client) {
      const list = Array.isArray(rule.clients) && rule.clients.length ? rule.clients : ['all']
      return list.includes(client)
    },
    toggleRuleClient(groupId, ruleIdx, client) {
      const next = deepClone(this.draft.routing || [])
      const group = next.find((g) => g.id === groupId)
      if (!group || !group.rules[ruleIdx]) return
      if (client === 'all') {
        group.rules[ruleIdx].clients = ['all']
      } else {
        const current = (group.rules[ruleIdx].clients || []).filter((c) => c !== 'all')
        const updated = current.includes(client)
          ? current.filter((c) => c !== client)
          : [...current, client]
        group.rules[ruleIdx].clients = updated.length ? updated : ['all']
      }
      this.emitRouting(next)
    },
    conditionPlaceholder(type) {
      const opt = this.conditionTypeOptions.find((item) => item.value === type)
      return opt ? opt.placeholder : ''
    },
    hasGeoSuggestions(type) {
      return (type === 'geosite' || type === 'geoip') && this.geoSynced
    },
    geoDatalistId(type, ruleId, condIdx) {
      if (!this.hasGeoSuggestions(type)) return undefined
      return `geo-list-${type}-${ruleId}-${condIdx}`
    },
    suggestionsFor(type) {
      if (type === 'geosite') return this.geoSuggestions.geosite || []
      if (type === 'geoip') return this.geoSuggestions.geoip || []
      return []
    },
    handleGeoFocus(type, value) {
      if (!this.hasGeoSuggestions(type)) return
      this.fetchGeoTagSuggestions(value || '')
    },
    handleConditionValueInput(groupId, ruleIdx, condIdx, type, value) {
      this.updateCondition(groupId, ruleIdx, condIdx, 'value', value)
      if (this.hasGeoSuggestions(type)) {
        this.fetchGeoTagSuggestions(value)
      }
    },
    fetchGeoTagSuggestions(keyword) {
      if (!this.activeGeoSource || !this.activeGeoSource.id) return
      clearTimeout(this.geoQueryTimer)
      const sourceId = this.activeGeoSource.id
      this.geoQueryTimer = setTimeout(() => {
        searchRouterGeoTags(sourceId, String(keyword || '').trim())
          .then((res) => {
            if (!res || !res.data) return
            this.geoSuggestions = {
              geosite: Array.isArray(res.data.geosite) ? res.data.geosite : [],
              geoip: Array.isArray(res.data.geoip) ? res.data.geoip : []
            }
          })
          .catch(() => {})
      }, 180)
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
.router-fallback-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.router-fallback-select {
  width: min(100%, 280px);
}
.router-routing-groups {
  display: grid;
  gap: 12px;
}
.router-rgroup.is-disabled,
.router-rule-card.is-disabled {
  opacity: 0.68;
}
.router-rgroup.is-highlighted,
.router-rule-card.is-highlighted {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 30%, transparent);
}
.router-rgroup__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.router-rgroup__meta,
.router-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.router-inline-field {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.router-native-input {
  min-height: 36px;
  padding: 6px 10px;
  border: 1px solid var(--control-border);
  border-radius: var(--r-sm);
  background: var(--control-fill);
  color: var(--ink);
  font-size: 13px;
  min-width: 0;
}
.router-native-input--num {
  width: 78px;
}
.router-rgroup__name {
  width: 190px;
}
.router-rule-list {
  display: grid;
  gap: 10px;
  padding-top: 8px;
  border-top: 1px solid var(--hairline);
}
.router-rule-card {
  display: grid;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--hairline);
  border-radius: var(--r-sm);
  background: var(--glass);
}
.router-rule-card__top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-rule-card__left,
.router-rule-card__right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.router-rule-note {
  width: 200px;
}
.router-action-select {
  width: 220px;
}
.router-conditions {
  display: grid;
  gap: 8px;
}
.router-cond-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.router-cond-type {
  width: 155px;
}
.router-cond-value {
  flex: 1 1 200px;
  min-width: 0;
}
.router-cond-value input {
  width: 100%;
}
.router-cond-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-top: 4px;
}
.router-client-scope {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.router-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}
.router-mono {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--ink-2);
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
