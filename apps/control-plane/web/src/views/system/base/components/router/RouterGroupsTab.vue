<template>
  <div class="router-section">
    <div class="router-section__head">
      <div>
        <h3>代理组</h3>
        <p class="router-muted">
          将节点组织为策略组，支持延迟优选、手动选择、故障转移与负载均衡，按显式节点列表或正则自动筛选成员。
        </p>
      </div>
      <button class="cap primary small" type="button" @click="addGroup">
        <app-icon name="plus" />新增代理组
      </button>
    </div>

    <div v-if="!draft.groups.length" class="router-empty">
      尚未配置代理组。点击「新增代理组」创建默认出口策略组。
    </div>

    <div v-else class="router-group-list">
      <div
        v-for="(group, index) in draft.groups"
        :id="`router-group-${group.id}`"
        :key="group.id + '-' + index"
        class="router-card"
        :class="{ 'is-highlighted': highlightId === group.id }"
      >
        <div class="router-group-head">
          <div class="router-group-title">
            <span class="chip info">#{{ index + 1 }}</span>
            <strong>{{ group.name || '未命名代理组' }}</strong>
            <span class="router-mono">group:{{ group.id }}</span>
          </div>
          <div class="router-actions">
            <button
              class="cap small"
              type="button"
              :disabled="index === 0"
              @click="reorder(index, -1)"
            >
              上移
            </button>
            <button
              class="cap small"
              type="button"
              :disabled="index === draft.groups.length - 1"
              @click="reorder(index, 1)"
            >
              下移
            </button>
            <button
              class="cap small router-danger-btn"
              type="button"
              @click="removeGroup(index)"
            >
              <app-icon name="delete" />删除
            </button>
          </div>
        </div>

        <div class="router-field-row">
          <label class="router-field">
            <span>组 ID</span>
            <liquid-input
              :value="group.id"
              placeholder="例如：default / hk / ai"
              @input="updateGroupField(index, 'id', $event.trim())"
            />
          </label>
          <label class="router-field">
            <span>显示名称</span>
            <liquid-input
              :value="group.name"
              placeholder="例如：默认代理"
              @input="updateGroupField(index, 'name', $event)"
            />
          </label>
          <div class="router-field">
            <span>选路策略</span>
            <liquid-select
              :value="group.strategy"
              @input="updateGroupField(index, 'strategy', $event)"
            >
              <option
                v-for="item in strategyOptions"
                :key="item.value"
                :value="item.value"
                :label="item.label"
              />
            </liquid-select>
          </div>
          <div class="router-field">
            <span>成员匹配方式</span>
            <liquid-select
              :value="group.matcher_type"
              @input="changeMatcherType(index, $event)"
            >
              <option value="regex" label="正则匹配 (regex)" />
              <option value="explicit" label="显式多选 (explicit)" />
            </liquid-select>
          </div>
        </div>

        <div class="router-field-row">
          <label class="router-field">
            <span>测速 URL</span>
            <liquid-input
              :value="group.test_url || ''"
              placeholder="https://www.gstatic.com/generate_204"
              @input="updateGroupField(index, 'test_url', $event.trim() || null)"
            />
          </label>
          <label class="router-field router-field--narrow">
            <span>测速间隔（秒）</span>
            <liquid-number-input
              :value="group.interval_sec"
              :min="10"
              :max="86400"
              @input="updateGroupField(index, 'interval_sec', Number($event) || 300)"
            />
          </label>
        </div>

        <div v-if="group.matcher_type === 'regex'" class="router-members-box">
          <label class="router-field">
            <span>成员正则表达式（按节点名称或 ID 匹配）</span>
            <liquid-input
              :value="typeof group.members === 'string' ? group.members : ''"
              placeholder="例如：.* 或 香港|HK"
              @input="updateGroupField(index, 'members', $event)"
            />
          </label>
          <div class="router-match-preview">
            <span class="router-muted">
              当前匹配到 {{ regexMatchedNodes(group).length }} / {{ effectiveNodes.length }} 个节点：
            </span>
            <span v-if="regexError(group)" class="router-error-text">{{ regexError(group) }}</span>
            <template v-else>
              <span
                v-for="node in regexMatchedNodes(group).slice(0, 12)"
                :key="node.id"
                class="chip"
              >
                {{ node.name || node.id }}
              </span>
              <span v-if="regexMatchedNodes(group).length > 12" class="router-muted">
                等 {{ regexMatchedNodes(group).length }} 个
              </span>
            </template>
          </div>
        </div>

        <div v-else class="router-members-box">
          <div class="router-muted">勾选组内显式节点成员（已选 {{ explicitMembers(group).length }} 个）：</div>
          <div v-if="!effectiveNodes.length" class="router-muted">
            当前方案暂无可用节点，请先在「节点池」中启用或绑定节点。
          </div>
          <div v-else class="router-member-checks">
            <label v-for="node in effectiveNodes" :key="node.id" class="router-check">
              <input
                type="checkbox"
                :checked="explicitMembers(group).includes(node.id)"
                @change="toggleExplicitMember(index, node.id, $event.target.checked)"
              />
              <span>{{ node.name || node.id }}</span>
              <span class="router-mono">({{ node.id }})</span>
            </label>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { STRATEGY_OPTIONS, deepClone, moveItem, uniqueId } from './constants'

export default {
  name: 'RouterGroupsTab',
  props: {
    draft: { type: Object, required: true },
    effectiveNodes: { type: Array, default: () => [] },
    locateTarget: { type: Object, default: null }
  },
  data() {
    return {
      strategyOptions: STRATEGY_OPTIONS,
      highlightId: null,
      highlightTimer: null
    }
  },
  watch: {
    locateTarget: {
      immediate: true,
      handler(target) {
        if (!target || target.tab !== 'groups') return
        const id = target.entity_id || target.group_id
        if (!id) return
        this.highlightId = id
        this.$nextTick(() => {
          const el = document.getElementById(`router-group-${id}`)
          if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'center' })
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
    emitGroups(nextGroups) {
      const normalized = nextGroups.map((g, idx) => ({ ...g, sort_order: idx }))
      this.$emit('change', normalized)
    },
    addGroup() {
      const id = uniqueId(
        'group',
        this.draft.groups.map((g) => g.id)
      )
      const next = deepClone(this.draft.groups)
      next.push({
        id,
        name: `代理组 ${next.length + 1}`,
        strategy: 'url_test',
        matcher_type: 'regex',
        members: '.*',
        test_url: 'https://www.gstatic.com/generate_204',
        interval_sec: 300,
        sort_order: next.length
      })
      this.emitGroups(next)
    },
    removeGroup(index) {
      const next = deepClone(this.draft.groups)
      next.splice(index, 1)
      this.emitGroups(next)
    },
    reorder(index, delta) {
      const next = moveItem(deepClone(this.draft.groups), index, index + delta)
      this.emitGroups(next)
    },
    updateGroupField(index, field, value) {
      const next = deepClone(this.draft.groups)
      next[index][field] = value
      this.emitGroups(next)
    },
    changeMatcherType(index, type) {
      const next = deepClone(this.draft.groups)
      next[index].matcher_type = type
      if (type === 'explicit') {
        next[index].members = Array.isArray(next[index].members) ? next[index].members : []
      } else {
        next[index].members = typeof next[index].members === 'string' && next[index].members ? next[index].members : '.*'
      }
      this.emitGroups(next)
    },
    explicitMembers(group) {
      return Array.isArray(group.members) ? group.members : []
    },
    toggleExplicitMember(index, nodeId, checked) {
      const next = deepClone(this.draft.groups)
      const current = Array.isArray(next[index].members) ? next[index].members : []
      next[index].members = checked
        ? Array.from(new Set([...current, nodeId]))
        : current.filter((id) => id !== nodeId)
      this.emitGroups(next)
    },
    regexError(group) {
      const pattern = typeof group.members === 'string' ? group.members : ''
      if (!pattern) return ''
      try {
        new RegExp(pattern, 'i')
        return ''
      } catch (err) {
        return `正则无效：${err.message}`
      }
    },
    regexMatchedNodes(group) {
      const pattern = typeof group.members === 'string' ? group.members : ''
      if (!pattern) return []
      try {
        const re = new RegExp(pattern, 'i')
        return this.effectiveNodes.filter((n) => re.test(n.name || '') || re.test(n.id || ''))
      } catch (_) {
        return []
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
.router-group-list {
  display: grid;
  gap: 12px;
}
.router-card {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--rim);
  border-radius: var(--r-sm);
  background: var(--glass-soft);
}
.router-card.is-highlighted {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 30%, transparent);
}
.router-group-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.router-group-title,
.router-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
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
  flex: 0 1 150px;
}
.router-members-box {
  display: grid;
  gap: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--hairline);
}
.router-match-preview {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
.router-member-checks {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 14px;
}
.router-check {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  cursor: pointer;
}
.router-mono {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--ink-2);
}
.router-error-text {
  color: var(--bad-fg);
  font-size: 12.5px;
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
