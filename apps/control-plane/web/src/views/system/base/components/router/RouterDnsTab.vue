<template>
  <div class="router-section">
    <div class="router-section__head">
      <div>
        <h3>DNS 分流</h3>
        <p class="router-muted">
          配置上游 DNS 服务器、默认兜底上游、IPv6 解析策略及按优先级组织的 DNS 分流规则。
        </p>
      </div>
      <button class="cap primary small" type="button" @click="addRuleGroup">
        <app-icon name="plus" />新增 DNS 规则组
      </button>
    </div>

    <div class="router-card router-card--subtle">
      <div class="router-dns-top">
        <div class="router-field">
          <span>默认兜底上游 (fallback_upstream)</span>
          <liquid-select
            :value="dns.fallback_upstream || ''"
            @input="updateDnsField('fallback_upstream', $event || null)"
          >
            <option value="" label="不指定（自动）" />
            <option
              v-for="u in dns.upstreams"
              :key="u.id"
              :value="u.id"
              :label="`${u.id} (${u.address})`"
            />
          </liquid-select>
        </div>
        <div class="router-field router-field--auto">
          <span>屏蔽 IPv6 (disable_ipv6)</span>
          <liquid-switch
            :value="dns.disable_ipv6"
            active-text="屏蔽 AAAA"
            inactive-text="允许 IPv6"
            @input="updateDnsField('disable_ipv6', $event)"
          />
        </div>
      </div>
    </div>

    <!-- DNS Upstreams -->
    <div class="router-card">
      <div class="router-subhead">
        <strong>上游服务器列表 ({{ dns.upstreams.length }})</strong>
        <button class="cap small" type="button" @click="addUpstream()">
          <app-icon name="plus" />添加上游
        </button>
      </div>

      <div class="router-preset-row">
        <span class="router-muted">快速预设：</span>
        <button
          v-for="preset in upstreamPresets"
          :key="preset.id"
          type="button"
          class="cap small"
          @click="addUpstream(preset)"
        >
          + {{ preset.label }}
        </button>
      </div>

      <div v-if="!dns.upstreams.length" class="router-muted">
        暂无 DNS 上游，请点击上方按钮或预设添加。
      </div>

      <div v-else class="router-upstream-list">
        <div
          v-for="(item, idx) in dns.upstreams"
          :id="`router-dns-upstream-${item.id}`"
          :key="idx"
          class="router-upstream-row"
        >
          <input
            type="text"
            class="router-native-input router-upstream-id"
            :value="item.id"
            placeholder="上游 ID（如 alidns）"
            @input="updateUpstream(idx, 'id', $event.target.value.trim())"
          />
          <input
            type="text"
            class="router-native-input router-upstream-addr"
            :value="item.address"
            placeholder="例如 223.5.5.5 或 tcp://8.8.8.8:53 或 https://dns.alidns.com/dns-query"
            @input="updateUpstream(idx, 'address', $event.target.value.trim())"
          />
          <button
            type="button"
            class="cap small router-danger-btn"
            @click="removeUpstream(idx)"
          >
            <app-icon name="delete" />删除
          </button>
        </div>
      </div>
    </div>

    <!-- DNS Rule Groups -->
    <div v-if="!dns.rules.length" class="router-empty">
      尚未配置 DNS 分流规则分组。
    </div>

    <div v-else class="router-dns-groups">
      <div
        v-for="(group, gIdx) in sortedGroups"
        :id="`router-dgroup-${group.id}`"
        :key="group.id"
        class="router-card"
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
                @change="updateRuleGroup(group.id, 'priority', Number($event.target.value) || 0)"
              />
            </label>
            <input
              type="text"
              class="router-native-input router-rgroup__name"
              :value="group.name"
              placeholder="DNS 规则组名称"
              @input="updateRuleGroup(group.id, 'name', $event.target.value)"
            />
            <span class="chip">{{ (group.rules || []).length }} 条规则</span>
          </div>
          <div class="router-actions">
            <liquid-switch
              :value="group.enabled"
              active-text="启用"
              inactive-text="停用"
              @input="updateRuleGroup(group.id, 'enabled', $event)"
            />
            <button class="cap small" type="button" @click="addRule(group.id)">
              <app-icon name="plus" />加规则
            </button>
            <button
              class="cap small router-danger-btn"
              type="button"
              @click="removeRuleGroup(group.id)"
            >
              <app-icon name="delete" />删除组
            </button>
          </div>
        </div>

        <div class="router-rule-list">
          <div v-if="!group.rules || !group.rules.length" class="router-muted">
            此分组暂无 DNS 规则。
          </div>

          <div
            v-for="(rule, rIdx) in group.rules"
            :id="`router-drule-${rule.id}`"
            :key="rule.id"
            class="router-rule-card"
            :class="{
              'is-disabled': !rule.enabled,
              'is-highlighted': highlightRuleId === rule.id
            }"
          >
            <div class="router-rule-card__top">
              <label class="router-check">
                <input
                  type="checkbox"
                  :checked="rule.enabled"
                  @change="updateRule(group.id, rIdx, 'enabled', $event.target.checked)"
                />
                <span class="router-mono">#{{ gIdx + 1 }}.{{ rIdx + 1 }}</span>
              </label>

              <div class="router-actions">
                <div class="router-action-select">
                  <liquid-select
                    :value="rule.action"
                    @input="updateRule(group.id, rIdx, 'action', $event)"
                  >
                    <option
                      v-for="opt in dnsActionOptions"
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

            <div class="router-conditions">
              <div
                v-for="(cond, cIdx) in rule.conditions"
                :key="`${rule.id}-dc-${cIdx}`"
                class="router-cond-row"
              >
                <button
                  type="button"
                  class="cap small"
                  :class="{ primary: cond.negate }"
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
                      v-for="opt in dnsConditionTypeOptions"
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
                    :list="cond.type === 'geosite' && geositeSuggestions.length ? `dns-geo-${rule.id}-${cIdx}` : undefined"
                    @focus="cond.type === 'geosite' && fetchGeosite(cond.value)"
                    @input="handleConditionInput(group.id, rIdx, cIdx, cond.type, $event.target.value)"
                  />
                  <datalist
                    v-if="cond.type === 'geosite' && geositeSuggestions.length"
                    :id="`dns-geo-${rule.id}-${cIdx}`"
                  >
                    <option v-for="tag in geositeSuggestions" :key="tag" :value="tag" />
                  </datalist>
                </div>
                <button
                  type="button"
                  class="cap small router-danger-btn"
                  :disabled="rule.conditions.length <= 1"
                  @click="removeCondition(group.id, rIdx, cIdx)"
                >
                  <app-icon name="close" />
                </button>
              </div>
              <div>
                <button type="button" class="cap small" @click="addCondition(group.id, rIdx)">
                  <app-icon name="plus" />追加 AND 条件
                </button>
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
  DNS_CONDITION_TYPE_OPTIONS,
  DNS_UPSTREAM_PRESETS,
  deepClone,
  moveItem,
  uniqueId
} from './constants'

export default {
  name: 'RouterDnsTab',
  props: {
    dns: { type: Object, required: true },
    activeGeoSource: { type: Object, default: null },
    locateTarget: { type: Object, default: null }
  },
  data() {
    return {
      dnsConditionTypeOptions: DNS_CONDITION_TYPE_OPTIONS,
      upstreamPresets: DNS_UPSTREAM_PRESETS,
      geositeSuggestions: [],
      geoTimer: null,
      highlightGroupId: null,
      highlightRuleId: null,
      highlightTimer: null
    }
  },
  computed: {
    sortedGroups() {
      return [...(this.dns.rules || [])].sort(
        (a, b) => (Number(a.priority) || 0) - (Number(b.priority) || 0)
      )
    },
    dnsActionOptions() {
      const upstreams = (this.dns.upstreams || []).map((u) => ({
        value: u.id,
        label: `上游：${u.id}`
      }))
      return [
        ...upstreams,
        { value: 'reject', label: '拒绝解析 (reject)' },
        { value: 'as-is', label: '保持原样 (as-is)' }
      ]
    }
  },
  watch: {
    activeGeoSource: {
      immediate: true,
      handler(src) {
        this.geositeSuggestions = src && Array.isArray(src.available_geosite_tags)
          ? src.available_geosite_tags.slice(0, 100)
          : []
      }
    },
    locateTarget: {
      immediate: true,
      handler(target) {
        if (!target || target.tab !== 'dns') return
        this.highlightGroupId = target.group_id || null
        this.highlightRuleId = target.rule_id || null
        this.$nextTick(() => {
          const domId = target.rule_id
            ? `router-drule-${target.rule_id}`
            : target.group_id
              ? `router-dgroup-${target.group_id}`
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
    clearTimeout(this.geoTimer)
    clearTimeout(this.highlightTimer)
  },
  methods: {
    emitDns(next) {
      this.$emit('change', next)
    },
    updateDnsField(field, value) {
      const next = deepClone(this.dns)
      next[field] = value
      this.emitDns(next)
    },
    addUpstream(preset = null) {
      const next = deepClone(this.dns)
      const existing = next.upstreams.map((u) => u.id)
      const id = preset ? uniqueId(preset.id, existing) : uniqueId('dns', existing)
      next.upstreams.push({
        id,
        address: preset ? preset.address : '223.5.5.5'
      })
      if (!next.fallback_upstream) {
        next.fallback_upstream = id
      }
      this.emitDns(next)
    },
    updateUpstream(index, field, value) {
      const next = deepClone(this.dns)
      if (!next.upstreams[index]) return
      next.upstreams[index][field] = value
      this.emitDns(next)
    },
    removeUpstream(index) {
      const next = deepClone(this.dns)
      const removed = next.upstreams[index]
      next.upstreams.splice(index, 1)
      if (removed && next.fallback_upstream === removed.id) {
        next.fallback_upstream = next.upstreams[0]?.id || null
      }
      this.emitDns(next)
    },
    allRuleIds() {
      return (this.dns.rules || []).flatMap((g) => (g.rules || []).map((r) => r.id))
    },
    addRuleGroup() {
      const next = deepClone(this.dns)
      const maxP = next.rules.reduce((m, g) => Math.max(m, Number(g.priority) || 0), 0)
      const defaultAction = next.fallback_upstream || next.upstreams[0]?.id || 'as-is'
      next.rules.push({
        id: uniqueId('dns-group', next.rules.map((g) => g.id)),
        priority: maxP + 10,
        name: `DNS 规则组 ${next.rules.length + 1}`,
        enabled: true,
        rules: [
          {
            id: uniqueId('dns-rule', this.allRuleIds()),
            enabled: true,
            conditions: [{ type: 'geosite', value: 'cn', negate: false }],
            action: defaultAction
          }
        ]
      })
      this.emitDns(next)
    },
    updateRuleGroup(groupId, field, value) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group) return
      group[field] = value
      this.emitDns(next)
    },
    removeRuleGroup(groupId) {
      const next = deepClone(this.dns)
      next.rules = next.rules.filter((g) => g.id !== groupId)
      this.emitDns(next)
    },
    addRule(groupId) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group) return
      const defaultAction = next.fallback_upstream || next.upstreams[0]?.id || 'as-is'
      group.rules = group.rules || []
      group.rules.push({
        id: uniqueId('dns-rule', this.allRuleIds()),
        enabled: true,
        conditions: [{ type: 'domain_suffix', value: '', negate: false }],
        action: defaultAction
      })
      this.emitDns(next)
    },
    updateRule(groupId, rIdx, field, value) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group || !group.rules[rIdx]) return
      group.rules[rIdx][field] = value
      this.emitDns(next)
    },
    moveRule(groupId, rIdx, delta) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group) return
      group.rules = moveItem(group.rules, rIdx, rIdx + delta)
      this.emitDns(next)
    },
    removeRule(groupId, rIdx) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group) return
      group.rules.splice(rIdx, 1)
      this.emitDns(next)
    },
    addCondition(groupId, rIdx) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group || !group.rules[rIdx]) return
      group.rules[rIdx].conditions.push({ type: 'domain_suffix', value: '', negate: false })
      this.emitDns(next)
    },
    updateCondition(groupId, rIdx, cIdx, field, value) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group || !group.rules[rIdx] || !group.rules[rIdx].conditions[cIdx]) return
      group.rules[rIdx].conditions[cIdx][field] = value
      this.emitDns(next)
    },
    removeCondition(groupId, rIdx, cIdx) {
      const next = deepClone(this.dns)
      const group = next.rules.find((g) => g.id === groupId)
      if (!group || !group.rules[rIdx] || group.rules[rIdx].conditions.length <= 1) return
      group.rules[rIdx].conditions.splice(cIdx, 1)
      this.emitDns(next)
    },
    conditionPlaceholder(type) {
      const found = this.dnsConditionTypeOptions.find((item) => item.value === type)
      return found ? found.placeholder : ''
    },
    handleConditionInput(groupId, rIdx, cIdx, type, value) {
      this.updateCondition(groupId, rIdx, cIdx, 'value', value)
      if (type === 'geosite') this.fetchGeosite(value)
    },
    fetchGeosite(keyword) {
      if (!this.activeGeoSource || !this.activeGeoSource.id) return
      clearTimeout(this.geoTimer)
      const id = this.activeGeoSource.id
      this.geoTimer = setTimeout(() => {
        searchRouterGeoTags(id, String(keyword || '').trim())
          .then((res) => {
            if (res && res.data && Array.isArray(res.data.geosite)) {
              this.geositeSuggestions = res.data.geosite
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
.router-card.is-disabled,
.router-rule-card.is-disabled {
  opacity: 0.68;
}
.router-card.is-highlighted,
.router-rule-card.is-highlighted {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 30%, transparent);
}
.router-dns-top {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 16px;
}
.router-field {
  display: grid;
  gap: 6px;
  flex: 1 1 220px;
  font-size: 13px;
}
.router-field--auto {
  flex: 0 0 auto;
}
.router-subhead,
.router-preset-row,
.router-rgroup__head,
.router-rgroup__meta,
.router-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-preset-row,
.router-rgroup__meta,
.router-actions {
  justify-content: flex-start;
}
.router-upstream-list,
.router-dns-groups,
.router-rule-list,
.router-conditions {
  display: grid;
  gap: 10px;
}
.router-upstream-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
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
.router-upstream-id {
  width: 150px;
}
.router-upstream-addr {
  flex: 1 1 240px;
}
.router-inline-field {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.router-native-input--num {
  width: 78px;
}
.router-rgroup__name {
  width: 190px;
}
.router-rule-list {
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
.router-action-select {
  width: 210px;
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
