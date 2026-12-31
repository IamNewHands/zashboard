<template>
  <div class="size-full overflow-y-auto p-3">
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-3 pb-10">
      <div class="base-container flex flex-wrap items-center gap-2 p-2">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          class="btn btn-sm"
          :class="active === tab.key ? 'btn-primary' : 'btn-ghost'"
          @click="active = tab.key"
        >
          {{ tab.label }}
        </button>
        <span class="ml-auto max-w-[45%] truncate text-xs opacity-60">{{ statusText }}</span>
        <button class="btn btn-sm btn-ghost" :disabled="busy" @click="refreshAll">
          {{ t('cfgRefresh') }}
        </button>
      </div>

      <div
        v-if="error"
        class="base-container border border-error/40 p-3 text-sm break-all whitespace-pre-wrap text-error"
      >
        {{ error }}
      </div>

      <template v-if="active === 'rules'">
        <div class="base-container flex flex-col gap-2 p-3">
          <div class="text-sm font-medium">{{ t('cfgRuleTestTitle') }}</div>
          <div class="flex flex-wrap gap-2">
            <input
              v-model="testDomain"
              class="input input-sm min-w-0 flex-1"
              :placeholder="t('cfgRuleTestPlaceholder')"
              @keyup.enter="runRuleTest"
            />
            <button
              class="btn btn-sm btn-primary"
              :disabled="testing || !testDomain"
              @click="runRuleTest"
            >
              {{ t('cfgTest') }}
            </button>
          </div>
          <div v-if="testText" class="text-xs whitespace-pre-wrap">{{ testText }}</div>
        </div>

        <div class="base-container flex flex-col gap-2 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium">{{ t('cfgRuleSets') }}</span>
            <span class="text-xs opacity-60">{{ ruleSets.length }}</span>
            <span class="text-xs opacity-50">{{ t('cfgRuleSetTip') }}</span>
            <button
              class="btn btn-sm btn-primary ml-auto"
              :disabled="!!savingRuleSet || busy || !dirtyCount"
              @click="saveAllRuleSets"
            >
              {{ t('cfgSave') }}<template v-if="dirtyCount"> ({{ dirtyCount }})</template>
            </button>
          </div>
          <div class="text-xs opacity-60">{{ t('cfgRuleSetOrderTip') }}</div>
          <div v-for="(rs, i) in ruleSets" :key="rs.name" class="flex flex-wrap items-center gap-2">
            <span class="w-6 text-right text-xs opacity-50">{{ rs.order ? i + 1 : '-' }}</span>
            <button
              class="btn btn-xs btn-ghost px-1"
              :disabled="!!savingRuleSet || busy || !canMoveRuleSet(i, -1)"
              title="↑"
              @click="moveRuleSet(i, -1)"
            >
              ↑
            </button>
            <button
              class="btn btn-xs btn-ghost px-1"
              :disabled="!!savingRuleSet || busy || !canMoveRuleSet(i, 1)"
              title="↓"
              @click="moveRuleSet(i, 1)"
            >
              ↓
            </button>
            <span class="badge badge-sm">{{ rs.name }}</span>
            <span class="w-28 truncate text-xs opacity-60" :title="rs.name">
              {{ rs.behavior }}/{{ rs.format }}
            </span>
            <input
              v-model="rs.url"
              class="input input-sm min-w-0 flex-1 font-mono text-xs"
              placeholder="https://... .mrs / .yaml"
              spellcheck="false"
            />
            <input
              v-model="rs.interval"
              class="input input-xs w-20 text-right font-mono"
              :title="t('cfgRuleSetInterval')"
              placeholder="86400"
            />
            <select v-model="rs.policy" class="select select-xs w-44">
              <option v-if="!rs.policy" value="">{{ t('cfgRuleSetNoPolicy') }}</option>
              <option v-if="rs.policy && !policyNames.includes(rs.policy)" :value="rs.policy">
                {{ rs.policy }}
              </option>
              <option v-for="g in policyOptions" :key="g.name" :value="g.name">
                {{ g.name }}{{ g.hidden ? ' · ' + t('cfgHidden') : '' }}
              </option>
            </select>
            <button
              class="btn btn-xs btn-error"
              :disabled="!!savingRuleSet || busy"
              @click="deleteRuleSetRow(rs)"
            >
              {{ t('cfgDelete') }}
            </button>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <input
              v-model="newRuleSet.name"
              class="input input-sm w-32"
              :placeholder="t('cfgRuleSetName')"
            />
            <select v-model="newRuleSet.behavior" class="select select-xs w-28">
              <option value="domain">domain</option>
              <option value="ipcidr">ipcidr</option>
              <option value="classical">classical</option>
            </select>
            <select v-model="newRuleSet.format" class="select select-xs w-24">
              <option value="mrs">mrs</option>
              <option value="yaml">yaml</option>
              <option value="text">text</option>
            </select>
            <input
              v-model="newRuleSet.url"
              class="input input-sm min-w-0 flex-1 font-mono text-xs"
              placeholder="https://..."
              spellcheck="false"
            />
            <input
              v-model="newRuleSet.interval"
              class="input input-xs w-20 text-right font-mono"
              :title="t('cfgRuleSetInterval')"
              :placeholder="t('cfgRuleSetIntervalShort')"
            />
            <select v-model="newRuleSet.policy" class="select select-xs w-40">
              <option value="">{{ t('cfgChoosePolicy') }}</option>
              <option v-for="g in policyOptions" :key="g.name" :value="g.name">
                {{ g.name }}{{ g.hidden ? ' · ' + t('cfgHidden') : '' }}
              </option>
            </select>
            <button
              class="btn btn-sm btn-primary"
              :disabled="!!savingRuleSet || !newRuleSet.name || !newRuleSet.url || !newRuleSet.policy"
              @click="addRuleSet"
            >
              {{ t('cfgRuleSetAdd') }}
            </button>
          </div>
        </div>

        <div class="base-container flex flex-col gap-2 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium">{{ t('cfgCustomRules') }}</span>
            <span class="text-xs opacity-60">{{ customRows.length }} {{ t('cfgRulesUnit') }}</span>
            <span class="text-xs opacity-50">{{ t('cfgPolicyTip') }}</span>
            <button
              class="btn btn-sm ml-auto"
              :disabled="configBusy || savingCustom || busy"
              @click="reloadConfigFromRules"
            >
              {{ t('cfgReloadNow') }}
            </button>
            <button
              class="btn btn-sm btn-primary"
              :disabled="savingCustom || busy"
              @click="saveCustomRules"
            >
              {{ t('cfgSave') }}
            </button>
          </div>
          <div
            v-if="customNotice"
            class="flex items-start gap-2 rounded border p-2 text-xs"
            :class="customNoticeClass"
            role="status"
          >
            <span class="flex-1">{{ customNotice.text }}</span>
            <button class="btn btn-xs btn-ghost" @click="customNotice = null">×</button>
          </div>
          <div v-if="customIssues.length" class="flex flex-col gap-1 text-xs">
            <div
              v-for="(issue, i) in customIssues"
              :key="i"
              :class="issue.Level === 'error' ? 'text-error' : 'text-warning'"
            >
              {{ t('cfgLine', { line: issue.Line }) }} · {{ issue.Message }} · {{ issue.Text }}
            </div>
          </div>
          <button
            class="btn btn-sm btn-ghost self-start"
            :disabled="savingCustom"
            @click="addCustomRow"
          >
            {{ t('cfgAddRule') }}
          </button>
          <div v-for="(row, i) in customRows" :key="i" class="flex flex-wrap items-center gap-2">
            <span class="w-5 text-right text-xs opacity-50">{{ i + 1 }}</span>
            <select v-model="row.type" class="select select-xs w-52" @change="onRuleTypeChange(row)">
              <option v-if="row.type && !ruleTypeNames.includes(row.type)" :value="row.type">
                {{ row.type }}
              </option>
              <option v-for="rt in ruleTypes" :key="rt.type" :value="rt.type">
                {{ rt.type }} · {{ t(rt.labelKey) }}
              </option>
            </select>
            <input
              v-model="row.payload"
              class="input input-sm min-w-0 flex-1 font-mono text-xs"
              :placeholder="payloadPlaceholder(row.type)"
              spellcheck="false"
            />
            <select
              v-if="isIpRule(row.type)"
              v-model="row.noResolve"
              class="select select-xs w-44"
              :title="t('cfgNoResolveTip')"
            >
              <option :value="false">{{ t('cfgNoResolveOff') }}</option>
              <option :value="true">{{ t('cfgNoResolveOn') }}</option>
            </select>
            <select v-model="row.policy" class="select select-xs w-44">
              <option v-if="row.policy && !policyNames.includes(row.policy)" :value="row.policy">
                {{ row.policy }}
              </option>
              <option v-for="g in policyOptions" :key="g.name" :value="g.name">
                {{ g.name }}{{ g.hidden ? ' · ' + t('cfgHidden') : '' }}
              </option>
            </select>
            <button
              class="btn btn-xs btn-ghost"
              :disabled="savingCustom"
              @click="removeCustomRow(i)"
            >
              {{ t('cfgDelete') }}
            </button>
          </div>
        </div>

        <div class="base-container p-3 text-xs leading-relaxed opacity-70">
          {{ t('cfgRuleFormatTip') }}
        </div>
      </template>

      <template v-else-if="active === 'config'">
        <div class="base-container flex flex-col gap-2 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-medium">{{ t('cfgConfigFile') }}</span>
            <span class="max-w-[45%] truncate text-xs opacity-60">{{ configPath }}</span>
            <div class="join ml-auto">
              <button
                class="btn btn-sm join-item"
                :class="configMode === 'form' ? 'btn-primary' : 'btn-ghost'"
                @click="configMode = 'form'"
              >
                {{ t('cfgModeForm') }}
              </button>
              <button
                class="btn btn-sm join-item"
                :class="configMode === 'yaml' ? 'btn-primary' : 'btn-ghost'"
                @click="configMode = 'yaml'"
              >
                {{ t('cfgModeYaml') }}
              </button>
            </div>
            <button class="btn btn-sm" :disabled="configBusy" @click="reloadConfigFile">
              {{ t('cfgReloadFile') }}
            </button>
            <button
              class="btn btn-sm btn-ghost"
              :class="showProfileImport ? 'btn-active' : ''"
              :disabled="configBusy"
              @click="showProfileImport = !showProfileImport"
            >
              {{ t('cfgProfileImport') }}
            </button>
            <template v-if="configMode === 'yaml'">
              <button class="btn btn-sm" :disabled="configBusy" @click="doValidate">
                {{ t('cfgValidate') }}
              </button>
              <button class="btn btn-sm" :disabled="configBusy" @click="doHotReload">
                {{ t('cfgHotReload') }}
              </button>
            </template>
            <button
              class="btn btn-sm btn-primary"
              :disabled="configBusy"
              @click="configMode === 'form' ? saveConfigFields(false) : doSaveConfig(false)"
            >
              {{ t('cfgSaveReload') }}
            </button>
            <button
              class="btn btn-sm btn-warning"
              :disabled="configBusy"
              @click="configMode === 'form' ? saveConfigFields(true) : doSaveConfig(true)"
            >
              {{ t('cfgSaveRestart') }}
            </button>
          </div>

          <div
            v-if="showProfileImport"
            class="flex flex-col gap-2 rounded border border-warning/40 p-2"
          >
            <div class="text-xs font-medium">{{ t('cfgProfileTitle') }}</div>
            <div class="text-xs opacity-60">{{ t('cfgProfileImportHint') }}</div>
            <div class="flex flex-wrap gap-2">
              <input
                v-model="profileUrl"
                class="input input-sm min-w-0 flex-1"
                :placeholder="t('cfgProfilePlaceholder')"
                spellcheck="false"
              />
              <button
                class="btn btn-sm btn-primary"
                :disabled="configBusy || !profileUrl"
                @click="doFetchProfile"
              >
                {{ t('cfgFetchValidate') }}
              </button>
            </div>
            <div v-if="profileNote" class="text-xs whitespace-pre-wrap">{{ profileNote }}</div>
            <div v-if="profileOutput" class="text-xs whitespace-pre-wrap text-error">
              {{ profileOutput }}
            </div>
            <textarea
              v-if="profileContent"
              v-model="profileContent"
              class="textarea w-full font-mono text-xs leading-relaxed"
              rows="12"
              spellcheck="false"
            ></textarea>
            <button
              v-if="profileContent"
              class="btn btn-sm btn-warning self-start"
              :disabled="configBusy"
              @click="applyProfile"
            >
              {{ t('cfgOverwrite') }}
            </button>
          </div>

          <template v-if="configMode === 'form'">
            <div class="text-xs opacity-60">{{ t('cfgFormHint') }}</div>
            <div v-if="configMixin" class="text-xs text-warning">
              {{ t('cfgNikkiMixinHint') }}
            </div>
            <div v-for="g in fieldGroups" :key="g.name" class="flex flex-col gap-2">
              <div class="text-xs font-medium opacity-70">{{ g.name }}</div>
              <div v-for="f in g.fields" :key="f.path" class="flex flex-col gap-1">
                <div class="flex flex-wrap items-center gap-2 text-xs">
                  <span class="w-44 shrink-0 truncate" :title="f.label">{{ f.label }}</span>
                  <input
                    v-if="f.kind === 'bool'"
                    type="checkbox"
                    class="checkbox checkbox-xs"
                    :checked="fieldDrafts[f.path] === 'true'"
                    @change="setFieldBool(f.path, $event)"
                  />
                  <select
                    v-else-if="f.kind === 'select'"
                    v-model="fieldDrafts[f.path]"
                    class="select select-xs w-36"
                  >
                    <option
                      v-if="fieldDrafts[f.path] && !(f.options || []).includes(fieldDrafts[f.path])"
                      :value="fieldDrafts[f.path]"
                    >
                      {{ fieldDrafts[f.path] }}
                    </option>
                    <option v-for="o in f.options || []" :key="o" :value="o">{{ o }}</option>
                  </select>
                  <input
                    v-else-if="f.kind === 'int'"
                    v-model="fieldDrafts[f.path]"
                    type="number"
                    min="0"
                    class="input input-xs w-28 text-right font-mono"
                  />
                  <input
                    v-else-if="f.kind === 'string'"
                    v-model="fieldDrafts[f.path]"
                    class="input input-xs min-w-0 flex-1 font-mono"
                    spellcheck="false"
                  />
                  <span class="ml-auto text-[10px] opacity-40">{{ f.path }}</span>
                </div>
                <textarea
                  v-if="f.kind === 'list' || f.kind === 'map'"
                  v-model="fieldDrafts[f.path]"
                  class="textarea textarea-xs w-full font-mono text-xs leading-relaxed"
                  :rows="f.kind === 'map' ? 3 : 2"
                  spellcheck="false"
                  :placeholder="f.kind === 'map' ? t('cfgFormMapPlaceholder') : t('cfgFormListPlaceholder')"
                ></textarea>
              </div>
            </div>
            <div class="mt-2 flex flex-wrap items-center gap-2 border-t border-base-300/40 pt-2">
              <span class="text-xs font-medium opacity-70">{{ t('cfgProvidersTitle') }}</span>
              <span class="text-[10px] opacity-50">{{ providerRows.length }} {{ t('cfgRulesUnit') }}</span>
              <span class="text-[10px] opacity-50">{{ t('cfgProvidersHint') }}</span>
              <button
                class="btn btn-xs ml-auto"
                :disabled="configBusy"
                @click="addProviderRow"
              >
                {{ t('cfgProviderAdd') }}
              </button>
            </div>
            <div v-if="!providerRows.length" class="text-xs opacity-50">
              {{ t('cfgProvidersEmpty') }}
            </div>
            <div
              v-for="(p, pi) in providerRows"
              :key="p.key"
              class="flex flex-col gap-2 rounded border border-base-300/50 p-2"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span class="badge badge-sm">{{ t('cfgProviderBadge') }}</span>
                <input
                  v-if="p.isNew"
                  v-model="p.name"
                  class="input input-xs w-52 font-mono"
                  :placeholder="t('cfgProviderName')"
                  spellcheck="false"
                />
                <span v-else class="font-mono text-xs font-medium">{{ p.name }}</span>
                <span v-if="p.isNew" class="text-[10px] text-success">{{ t('cfgProviderNew') }}</span>
                <button
                  class="btn btn-xs btn-ghost ml-auto"
                  :disabled="configBusy"
                  @click="removeProviderRow(pi)"
                >
                  {{ t('cfgDelete') }}
                </button>
              </div>
              <div
                v-for="f in p.fields"
                :key="f.path"
                class="flex flex-wrap items-center gap-2 text-xs"
              >
                <span class="w-44 shrink-0 truncate" :title="f.path">{{ providerFieldLabel(f.path) }}</span>
                <select
                  v-if="f.path === 'type'"
                  v-model="f.value"
                  class="select select-xs w-36"
                >
                  <option value="http">http</option>
                  <option value="file">file</option>
                </select>
                <input
                  v-else-if="f.kind === 'bool'"
                  type="checkbox"
                  class="checkbox checkbox-xs"
                  :checked="f.value === 'true'"
                  @change="setProviderBool(f, $event)"
                />
                <input
                  v-else-if="f.kind === 'int'"
                  v-model="f.value"
                  type="number"
                  min="0"
                  class="input input-xs w-28 text-right font-mono"
                />
                <input
                  v-else
                  v-model="f.value"
                  class="input input-xs min-w-0 flex-1 font-mono"
                  spellcheck="false"
                />
                <span class="ml-auto text-[10px] opacity-40">{{ f.path }}</span>
              </div>
              <div v-if="p.isNew" class="text-[10px] opacity-50">{{ t('cfgProviderNewHint') }}</div>
              <div v-else-if="!p.fields.length" class="text-[10px] opacity-50">
                {{ t('cfgProviderInlineHint') }}
              </div>
            </div>
          </template>
          <textarea
            v-else
            v-model="configDraft"
            class="textarea w-full font-mono text-xs leading-relaxed"
            rows="24"
            spellcheck="false"
          ></textarea>
        </div>
        <div v-if="configOutput" class="base-container p-3">
          <div class="mb-1 text-sm font-medium">{{ t('cfgResult') }}</div>
          <pre class="max-h-72 overflow-auto text-xs whitespace-pre-wrap">{{ configOutput }}</pre>
        </div>
      </template>

      <template v-else-if="active === 'backups'">
        <div class="base-container flex flex-col gap-2 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <label class="flex cursor-pointer items-center gap-1 text-sm font-medium">
              <input
                type="checkbox"
                class="checkbox checkbox-xs"
                :checked="allSelected"
                :disabled="busy || !backups.length"
                @change="toggleAllBackups"
              />
              {{ t('cfgBackupsTitle', { keep }) }}
            </label>
            <span class="text-xs opacity-60">{{ t('cfgSelectedCount', { count: selectedBackups.length }) }}</span>
            <button
              class="btn btn-sm btn-error ml-auto"
              :disabled="busy || !selectedBackups.length"
              @click="doDeleteSelected"
            >
              {{ t('cfgDeleteSelected') }}
            </button>
          </div>
          <div v-if="!backups.length" class="text-xs opacity-60">{{ t('cfgNoBackups') }}</div>
          <div
            v-for="b in backups"
            :key="b.name"
            class="border-base-300/40 flex flex-wrap items-center gap-2 border-b py-1 last:border-b-0"
          >
            <input
              type="checkbox"
              class="checkbox checkbox-xs"
              :checked="selectedBackups.includes(b.path || b.name)"
              :disabled="busy"
              @change="toggleBackup(b)"
            />
            <span class="badge badge-sm">{{ kindLabel(b.kind) }}</span>
            <span class="font-mono text-xs">{{ b.name }}</span>
            <span class="text-xs opacity-60">{{ prettySize(b.size) }} · {{ b.modTime }}</span>
            <button
              v-if="b.restorable !== false"
              class="btn btn-xs ml-auto"
              :disabled="busy"
              @click="doRestore(b)"
            >
              {{ t('cfgRestore') }}
            </button>
            <button
              class="btn btn-xs btn-error"
              :class="{ 'ml-auto': b.restorable === false }"
              :disabled="busy"
              @click="doDeleteBackup(b)"
            >
              {{ t('cfgDelete') }}
            </button>
          </div>
        </div>
      </template>


    </div>
  </div>
</template>

<script setup lang="ts">
import type {
  AdminBackup,
  AdminConfigField,
  AdminPolicyGroup,
  AdminProviderChanges,
  AdminProviderField,
  AdminProxyProvider,
  AdminRuleIssue,
  AdminRuleSet,
} from '@/api/admin'
import {
  deleteAdminBackups,
  deleteAdminRuleSet,
  fetchAdminProfile,
  getAdminBackups,
  getAdminConfig,
  getAdminConfigFields,
  getAdminCustomRules,
  getAdminRuleSets,
  getAdminState,
  reloadAdmin,
  restoreAdminBackup,
  saveAdminConfig,
  saveAdminConfigFields,
  saveAdminCustomRules,
  saveAdminRuleSet,
  saveAdminRuleSets,
  testAdminRule,
  validateAdminConfig,
} from '@/api/admin'
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

type TestResult = {
  domain: string
  matched: boolean
  total: number
  index?: number
  type?: string
  payload?: string
  proxy?: string
  probe?: boolean
  chain?: string[]
}

const { t } = useI18n()
const NL = String.fromCharCode(10)

const active = ref('rules')
const busy = ref(false)
const configBusy = ref(false)
const testing = ref(false)
const error = ref('')
const statusText = ref('')
type CustomRuleRow = { type: string; payload: string; policy: string; noResolve: boolean }

const customRows = ref<CustomRuleRow[]>([])
const ruleSets = ref<AdminRuleSet[]>([])
const ruleSetBase = ref<Record<string, string>>({})
const ruleSetOrderBase = ref<string[]>([])
const savingRuleSet = ref('')
const markRuleSetBase = () => {
  const m: Record<string, string> = {}
  for (const rs of ruleSets.value) m[rs.name] = JSON.stringify(rs)
  ruleSetBase.value = m
  ruleSetOrderBase.value = ruleSets.value.filter((rs) => rs.order).map((rs) => rs.name)
}
const dirtyRuleSets = computed(() =>
  ruleSets.value.filter((rs) => JSON.stringify(rs) !== ruleSetBase.value[rs.name]),
)
const ruleSetOrderDirty = computed(() => {
  const cur = ruleSets.value.filter((rs) => rs.order).map((rs) => rs.name)
  return cur.length !== ruleSetOrderBase.value.length || cur.some((n, i) => n !== ruleSetOrderBase.value[i])
})
const dirtyCount = computed(() =>
  Math.max(dirtyRuleSets.value.length, ruleSetOrderDirty.value ? 1 : 0),
)
const canMoveRuleSet = (i: number, delta: number) => {
  const j = i + delta
  if (j < 0 || j >= ruleSets.value.length) return false
  return Boolean(ruleSets.value[i].order && ruleSets.value[j].order)
}
const moveRuleSet = (i: number, delta: number) => {
  if (!canMoveRuleSet(i, delta)) return
  const j = i + delta
  const arr = ruleSets.value.slice()
  const tmp = arr[i]
  arr[i] = arr[j]
  arr[j] = tmp
  ruleSets.value = arr
}
const newRuleSet = ref({
  name: '',
  behavior: 'domain',
  format: 'mrs',
  url: '',
  interval: '86400',
  policy: '',
})
const customIssues = ref<AdminRuleIssue[]>([])
type RulesNotice = { kind: 'ok' | 'warn' | 'error'; text: string }
const customNotice = ref<RulesNotice | null>(null)
const customNoticeClass = computed(() => {
  if (!customNotice.value) return ''
  if (customNotice.value.kind === 'ok') return 'border-success/40 bg-success/10 text-success'
  if (customNotice.value.kind === 'warn') return 'border-warning/40 bg-warning/10 text-warning'
  return 'border-error/40 bg-error/10 text-error'
})
const savingCustom = ref(false)
const groups = ref<AdminPolicyGroup[]>([])
const testDomain = ref('')
const testResult = ref<TestResult | null>(null)
const configPath = ref('')
const configMode = ref<'form' | 'yaml'>('form')
const configFields = ref<AdminConfigField[]>([])
const configMixin = ref(false)
const fieldDrafts = reactive<Record<string, string>>({})
const configDraft = ref('')
const configOutput = ref('')
const backups = ref<AdminBackup[]>([])
const selectedBackups = ref<string[]>([])
const keep = ref(5)
const profileUrl = ref('')
const profileContent = ref('')
const profileNote = ref('')
const profileOutput = ref('')
const showProfileImport = ref(false)

type ProviderDraft = {
  key: string
  name: string
  originalName: string
  isNew: boolean
  fields: AdminProviderField[]
}
const providerRows = ref<ProviderDraft[]>([])
const providerBase = ref<Record<string, Record<string, string>>>({})
const providerSeq = { n: 0 }

const ruleTypes = [
  { type: 'DOMAIN-SUFFIX', labelKey: 'cfgTypeDomainSuffix' },
  { type: 'DOMAIN', labelKey: 'cfgTypeDomain' },
  { type: 'DOMAIN-KEYWORD', labelKey: 'cfgTypeDomainKeyword' },
  { type: 'DOMAIN-REGEX', labelKey: 'cfgTypeDomainRegex' },
  { type: 'IP-CIDR', labelKey: 'cfgTypeIpCidr' },
  { type: 'IP-CIDR6', labelKey: 'cfgTypeIpCidr6' },
  { type: 'GEOIP', labelKey: 'cfgTypeGeoip' },
  { type: 'GEOSITE', labelKey: 'cfgTypeGeosite' },
  { type: 'AND', labelKey: 'cfgTypeAnd' },
  { type: 'OR', labelKey: 'cfgTypeOr' },
  { type: 'NOT', labelKey: 'cfgTypeNot' },
]
const ruleTypeNames = ruleTypes.map((r) => r.type)
const ipRuleTypes = ['IP-CIDR', 'IP-CIDR6']
const isIpRule = (type: string) => ipRuleTypes.includes(type)
const onRuleTypeChange = (row: CustomRuleRow) => {
  row.noResolve = isIpRule(row.type)
}
const payloadPlaceholder = (type: string) =>
  type === 'AND' || type === 'OR' || type === 'NOT'
    ? '((NETWORK,UDP),(DST-PORT,443))'
    : t('cfgPayloadPlaceholder')

const tabs = computed(() => [
  { key: 'rules', label: t('cfgTabRules') },
  { key: 'config', label: t('cfgTabConfig') },
  { key: 'backups', label: t('cfgTabBackups') },
])

const policyOptions = computed(() => {
  const builtin: AdminPolicyGroup[] = [
    { name: 'REJECT', type: 'builtin', hidden: false },
    { name: 'DIRECT', type: 'builtin', hidden: false },
  ]
  const list = groups.value.slice().sort((a, b) => Number(a.hidden) - Number(b.hidden))
  return [...list, ...builtin]
})
const policyNames = computed(() => policyOptions.value.map((g) => g.name))
const fieldGroups = computed(() => {
  const out: { name: string; fields: AdminConfigField[] }[] = []
  for (const f of configFields.value) {
    let g = out.find((x) => x.name === f.group)
    if (!g) {
      g = { name: f.group, fields: [] }
      out.push(g)
    }
    g.fields.push(f)
  }
  return out
})
const allSelected = computed(
  () => backups.value.length > 0 && selectedBackups.value.length === backups.value.length,
)
const prettySize = (n: number) => (n >= 1024 ? (n / 1024).toFixed(1) + ' KB' : n + ' B')
const kindLabel = (kind: string) => {
  if (kind === 'admin') return t('cfgKindAdmin')
  if (kind === 'manual') return t('cfgKindManual')
  if (kind === 'legacy') return t('cfgKindLegacy')
  if (kind === 'server') return t('cfgKindServer')
  if (kind === 'ui') return t('cfgKindUi')
  if (kind === 'stock') return t('cfgKindStock')
  if (kind === 'rulefile') return t('cfgKindRuleFile')
  return t('cfgKindOther')
}

const testText = computed(() => {
  const r = testResult.value
  if (!r) return ''
  if (!r.matched) return t('cfgNoMatch', { total: r.total })
  const rule = r.payload ? (r.type || '') + ',' + r.payload : r.type || ''
  const lines = [
    r.index
      ? t('cfgMatched', { index: r.index, rule, policy: r.proxy || '' })
      : t('cfgMatchedPlain', { rule, policy: r.proxy || '' }),
  ]
  if (r.chain && r.chain.length > 1) {
    lines.push(t('cfgChainLine', { chain: r.chain.slice().reverse().join(' → ') }))
  }
  if (r.probe === false) lines.push(t('cfgProbeFallback'))
  return lines.join(NL)
})

const providerFieldKeys: Record<string, string> = {
  type: 'cfgPfType',
  url: 'cfgPfUrl',
  interval: 'cfgPfInterval',
  proxy: 'cfgPfProxy',
  path: 'cfgPfPath',
  filter: 'cfgPfFilter',
  'exclude-filter': 'cfgPfExcludeFilter',
  'exclude-type': 'cfgPfExcludeType',
  'health-check.enable': 'cfgPfHealthEnable',
  'health-check.url': 'cfgPfHealthUrl',
  'health-check.interval': 'cfgPfHealthInterval',
  'health-check.lazy': 'cfgPfHealthLazy',
  'override.additional-prefix': 'cfgPfOverridePrefix',
}
const providerFieldLabel = (path: string) => {
  const key = providerFieldKeys[path]
  return key ? t(key) : path
}
const toProviderDraft = (p: AdminProxyProvider): ProviderDraft => ({
  key: 'existing:' + p.name,
  name: p.name,
  originalName: p.name,
  isNew: false,
  fields: (p.fields || []).map((f) => ({ path: f.path, kind: f.kind, value: f.value })),
})
const applyProvidersPayload = (list?: AdminProxyProvider[]) => {
  const arr = list || []
  providerRows.value = arr.map(toProviderDraft)
  const base: Record<string, Record<string, string>> = {}
  for (const p of arr) {
    const m: Record<string, string> = {}
    for (const f of p.fields || []) m[f.path] = f.value
    base[p.name] = m
  }
  providerBase.value = base
}
const newProviderFields = (): AdminProviderField[] => [
  { path: 'type', kind: 'string', value: 'http' },
  { path: 'url', kind: 'string', value: '' },
  { path: 'path', kind: 'string', value: '' },
  { path: 'interval', kind: 'int', value: '86400' },
  { path: 'proxy', kind: 'string', value: 'DIRECT' },
  { path: 'filter', kind: 'string', value: '' },
  { path: 'health-check.enable', kind: 'bool', value: 'true' },
  { path: 'health-check.url', kind: 'string', value: 'https://www.gstatic.com/generate_204' },
  { path: 'health-check.interval', kind: 'int', value: '300' },
  { path: 'override.additional-prefix', kind: 'string', value: '' },
]
const addProviderRow = () => {
  providerSeq.n += 1
  providerRows.value.unshift({
    key: 'new:' + providerSeq.n,
    name: '',
    originalName: '',
    isNew: true,
    fields: newProviderFields(),
  })
}
const removeProviderRow = (i: number) => {
  const p = providerRows.value[i]
  if (!p) return
  if (!p.isNew && !window.confirm(t('cfgProviderDeleteConfirm', { name: p.name }))) return
  providerRows.value.splice(i, 1)
}
const setProviderBool = (f: AdminProviderField, e: Event) => {
  f.value = (e.target as HTMLInputElement).checked ? 'true' : 'false'
}
const buildProviderChanges = (): AdminProviderChanges | undefined => {
  const updates: AdminProviderChanges['Updates'] = []
  const adds: AdminProviderChanges['Add'] = []
  const deletes: string[] = []
  const present = new Set<string>()
  for (const p of providerRows.value) {
    if (p.isNew) {
      const name = p.name.trim()
      if (!name) throw new Error(t('cfgProviderNameRequired'))
      if (providerBase.value[name] || adds.some((a) => a.Name === name)) {
        throw new Error(t('cfgProviderNameDuplicate', { name }))
      }
      const fields: Record<string, string> = {}
      for (const f of p.fields) {
        if (f.value === '') continue
        fields[f.path] = f.value
      }
      adds.push({ Name: name, Fields: fields })
      continue
    }
    present.add(p.originalName)
    const base = providerBase.value[p.originalName] || {}
    const fields: Record<string, string> = {}
    for (const f of p.fields) {
      if (base[f.path] !== f.value) fields[f.path] = f.value
    }
    if (Object.keys(fields).length) updates.push({ Name: p.originalName, Fields: fields })
  }
  for (const name of Object.keys(providerBase.value)) {
    if (!present.has(name)) deletes.push(name)
  }
  if (!updates.length && !adds.length && !deletes.length) return undefined
  return { Updates: updates, Add: adds, Delete: deletes }
}

const loadConfig = async () => {
  try {
    const payload = await getAdminConfig()
    configDraft.value = payload.content
    configPath.value = payload.path
  } catch (e) {
    error.value = (e as Error).message
  }
}

const loadFields = async () => {
  const res = await getAdminConfigFields()
  configFields.value = res.fields
  configMixin.value = Boolean(res.mixin)
  for (const f of res.fields) fieldDrafts[f.path] = f.value
  applyProvidersPayload(res.providers)
}

const reloadConfigFile = async () => {
  configBusy.value = true
  try {
    await loadConfig()
    await loadFields()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

const setFieldBool = (path: string, e: Event) => {
  fieldDrafts[path] = (e.target as HTMLInputElement).checked ? 'true' : 'false'
}

const saveConfigFields = async (full: boolean) => {
  if (full && !window.confirm(t('cfgConfirmRestart'))) return
  configBusy.value = true
  configOutput.value = ''
  try {
    const values: Record<string, string> = {}
    for (const f of configFields.value) values[f.path] = fieldDrafts[f.path] ?? f.value
    const providerChanges = buildProviderChanges()
    const res = await saveAdminConfigFields(values, !full, providerChanges)
    configFields.value = res.fields
    configMixin.value = Boolean(res.mixin)
    for (const f of res.fields) fieldDrafts[f.path] = f.value
    applyProvidersPayload(res.providers)
    const lines: string[] = []
    if (res.changed) {
      lines.push(t('cfgValidateWritten', { backup: res.backup || '' }))
      await loadConfig()
    } else {
      lines.push(t('cfgFormNoChange'))
    }
    if (full) {
      const r = await reloadAdmin(true)
      lines.push(t('cfgRestartStatus', { state: r.ok ? t('cfgRestartOk') : t('cfgRestartFailed') }))
      if (r.output) lines.push(r.output)
    } else if (res.changed) {
      lines.push(t('cfgHotReloadStatus', { status: res.reload ? res.reload.status || 0 : 0 }))
    }
    configOutput.value = lines.join(NL)
    statusText.value = t('cfgFormSaved')
  } catch (e) {
    configOutput.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

const refreshAll = async () => {
  busy.value = true
  error.value = ''
  try {
    const state = await getAdminState()
    statusText.value = state.mihomoVersion || 'mihomo'
    configPath.value = state.config.path
    backups.value = state.backups
    groups.value = state.groups || []
    const custom = await getAdminCustomRules()
    if (custom.groups && custom.groups.length) groups.value = custom.groups
    customRows.value = custom.rules.map((r) => ({ type: r.type, payload: r.payload, policy: r.policy, noResolve: Boolean(r.noResolve) }))
    customIssues.value = []
    customNotice.value = null
    const rs = await getAdminRuleSets()
    ruleSets.value = rs.items
    markRuleSetBase()
    if (rs.groups && rs.groups.length) groups.value = rs.groups
    await loadConfig()
    await loadFields()
    const bk = await getAdminBackups()
    backups.value = bk.backups
    keep.value = bk.keep
    selectedBackups.value = selectedBackups.value.filter((p) =>
      bk.backups.some((b) => (b.path || b.name) === p),
    )
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const runRuleTest = async () => {
  testing.value = true
  error.value = ''
  try {
    testResult.value = await testAdminRule(testDomain.value)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    testing.value = false
  }
}

const saveAllRuleSets = async () => {
  const items = dirtyRuleSets.value.slice()
  const order = ruleSets.value.filter((rs) => rs.order).map((rs) => rs.name)
  if (!items.length && !ruleSetOrderDirty.value) return
  savingRuleSet.value = items[0]?.name || 'order'
  error.value = ''
  try {
    const res = await saveAdminRuleSets(items, ruleSetOrderDirty.value ? order : [], true)
    ruleSets.value = res.items
    markRuleSetBase()
    const status = res.reload ? res.reload.status || 0 : 0
    statusText.value = t('cfgRuleSetSavedBulk', { count: items.length }) + ' · HTTP ' + status
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    savingRuleSet.value = ''
  }
}

const deleteRuleSetRow = async (rs: AdminRuleSet) => {
  if (!window.confirm(t('cfgConfirmRuleSetDelete', { name: rs.name }))) return
  savingRuleSet.value = rs.name
  error.value = ''
  try {
    const res = await deleteAdminRuleSet(rs.name)
    ruleSets.value = res.items
    markRuleSetBase()
    statusText.value = t('cfgRuleSetDeleted', { name: rs.name })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    savingRuleSet.value = ''
  }
}

const addRuleSet = async () => {
  const form = newRuleSet.value
  if (!form.name || !form.url || !form.policy) return
  savingRuleSet.value = form.name
  error.value = ''
  try {
    const item: AdminRuleSet = {
      name: form.name.trim(),
      behavior: form.behavior,
      format: form.format,
      type: 'http',
      url: form.url.trim(),
      path: '',
      interval: form.interval,
      policy: form.policy,
    }
    const res = await saveAdminRuleSet(item, true)
    ruleSets.value = res.items
    markRuleSetBase()
    const status = res.reload ? res.reload.status || 0 : 0
    statusText.value = t('cfgRuleSetAdded', { name: item.name }) + ' · HTTP ' + status
    newRuleSet.value = { name: '', behavior: 'domain', format: 'mrs', url: '', interval: '86400', policy: '' }
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    savingRuleSet.value = ''
  }
}

const addCustomRow = () => {
  customRows.value.unshift({ type: 'DOMAIN-SUFFIX', payload: '', policy: '', noResolve: false })
}

const removeCustomRow = (i: number) => {
  customRows.value.splice(i, 1)
}

const saveCustomRules = async () => {
  savingCustom.value = true
  error.value = ''
  customNotice.value = null
  try {
    const res = await saveAdminCustomRules(
      customRows.value.map((r) => ({
        text: r.type + ',' + r.payload.trim(),
        policy: r.policy,
        noResolve: isIpRule(r.type) && r.noResolve,
      })),
    )
    customIssues.value = res.issues
    if (!res.ok) {
      statusText.value = t('cfgRejected', { count: res.issues.length })
      customNotice.value = { kind: 'error', text: t('cfgRulesRejected', { count: res.issues.length }) }
      return
    }
    const status = res.reload ? res.reload.status || 0 : 0
    statusText.value = t('cfgSavedRules', { count: res.rules }) + ' · HTTP ' + status
    const custom = await getAdminCustomRules()
    customRows.value = custom.rules.map((r) => ({ type: r.type, payload: r.payload, policy: r.policy, noResolve: Boolean(r.noResolve) }))
    if (!res.changed) {
      customNotice.value = { kind: 'ok', text: t('cfgRulesSaveNoChange') }
    } else if (status >= 200 && status < 300) {
      customNotice.value = { kind: 'ok', text: t('cfgRulesSaveOk', { count: res.rules, status }) }
    } else {
      customNotice.value = { kind: 'warn', text: t('cfgRulesSaveWarn', { count: res.rules, status }) }
    }
  } catch (e) {
    error.value = (e as Error).message
    customNotice.value = { kind: 'error', text: (e as Error).message }
  } finally {
    savingCustom.value = false
  }
}

const doValidate = async () => {
  configBusy.value = true
  configOutput.value = ''
  try {
    const res = await validateAdminConfig(configDraft.value)
    const head = res.ok ? t('cfgValidPassed') : t('cfgValidFailed')
    configOutput.value = head + NL + (res.output || '')
  } catch (e) {
    configOutput.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

const doHotReload = async () => {
  configBusy.value = true
  configOutput.value = ''
  try {
    const res = await reloadAdmin(false)
    configOutput.value =
      t('cfgHotReloadStatus', { status: res.status || 0 }) + NL + (res.output || '') + NL + t('cfgUsesFileOnDisk')
  } catch (e) {
    configOutput.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

const reloadConfigFromRules = async () => {
  configBusy.value = true
  error.value = ''
  customNotice.value = null
  try {
    const res = await reloadAdmin(false)
    const status = res.status || 0
    statusText.value = t('cfgHotReloadStatus', { status })
    if (status >= 200 && status < 300) {
      customNotice.value = { kind: 'ok', text: t('cfgRulesReloadOk', { status }) }
    } else {
      customNotice.value = { kind: 'warn', text: t('cfgRulesReloadWarn', { status }) }
    }
  } catch (e) {
    error.value = (e as Error).message
    customNotice.value = { kind: 'error', text: (e as Error).message }
  } finally {
    configBusy.value = false
  }
}

const doSaveConfig = async (full: boolean) => {
  if (full && !window.confirm(t('cfgConfirmRestart'))) return
  configBusy.value = true
  configOutput.value = ''
  try {
    const res = await saveAdminConfig(configDraft.value, true, full)
    const reload = res.reload || { mode: 'hot' }
    const tail =
      reload.mode === 'restart'
        ? t('cfgRestartStatus', { state: reload.ok ? t('cfgRestartOk') : t('cfgRestartFailed') })
        : t('cfgHotReloadStatus', { status: reload.status || 0 })
    configOutput.value =
      t('cfgValidateWritten', { backup: res.backup || '' }) + NL + tail + NL + (reload.output || '')
  } catch (e) {
    configOutput.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

const doRestore = async (b: AdminBackup) => {
  if (!window.confirm(t('cfgConfirmRestore', { name: b.name }))) return
  busy.value = true
  configOutput.value = ''
  try {
    const res = await restoreAdminBackup(b.name)
    const status = res.reload ? res.reload.status || 0 : 0
    configOutput.value = t('cfgRestored', {
      from: res.from || b.name,
      backup: res.backup || '',
      status,
    })
  } catch (e) {
    configOutput.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const backupKey = (b: AdminBackup) => b.path || b.name

const toggleBackup = (b: AdminBackup) => {
  const key = backupKey(b)
  if (selectedBackups.value.includes(key)) {
    selectedBackups.value = selectedBackups.value.filter((p) => p !== key)
  } else {
    selectedBackups.value = [...selectedBackups.value, key]
  }
}

const toggleAllBackups = () => {
  selectedBackups.value = allSelected.value ? [] : backups.value.map(backupKey)
}

const deleteBackups = async (paths: string[]) => {
  busy.value = true
  error.value = ''
  try {
    const res = await deleteAdminBackups(paths)
    backups.value = res.backups
    selectedBackups.value = selectedBackups.value.filter((p) => !paths.includes(p))
    statusText.value = t('cfgDeletedCount', { count: res.deleted.length })
    if (res.failed && res.failed.length) {
      error.value = res.failed.map((f) => f.path + ': ' + f.error).join(NL)
    }
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

const doDeleteBackup = async (b: AdminBackup) => {
  const target = backupKey(b)
  if (!window.confirm(t('cfgConfirmDelete', { name: target }))) return
  await deleteBackups([target])
}

const doDeleteSelected = async () => {
  const paths = selectedBackups.value.slice()
  if (!paths.length) return
  if (!window.confirm(t('cfgConfirmDeleteSelected', { count: paths.length }))) return
  await deleteBackups(paths)
}

const doFetchProfile = async () => {
  configBusy.value = true
  profileOutput.value = ''
  profileNote.value = ''
  profileContent.value = ''
  try {
    const res = await fetchAdminProfile(profileUrl.value)
    profileNote.value = t('cfgDownloaded', {
      bytes: res.bytes,
      state: res.ok ? t('cfgValidPassed') : t('cfgValidFailed'),
      note: res.note || '',
    })
    profileOutput.value = res.ok ? '' : res.output || ''
    profileContent.value = res.ok ? res.content : ''
  } catch (e) {
    profileOutput.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

const applyProfile = async () => {
  if (!window.confirm(t('cfgConfirmOverwrite'))) return
  configBusy.value = true
  configOutput.value = ''
  try {
    const res = await saveAdminConfig(profileContent.value, true, false)
    const status = res.reload ? res.reload.status || 0 : 0
    configOutput.value = t('cfgWritten', { backup: res.backup || '', status })
    await loadConfig()
    await loadFields()
  } catch (e) {
    configOutput.value = (e as Error).message
  } finally {
    configBusy.value = false
  }
}

onMounted(refreshAll)
</script>
