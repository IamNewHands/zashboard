<template>
  <div class="size-full overflow-y-auto p-3">
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-3 pb-10">
      <div class="base-container flex flex-col gap-3 p-3">
        <div class="flex flex-wrap items-center gap-3">
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" class="h-5 w-5">
              <path d="M4 7h9M18 7h2M4 17h2M11 17h9" />
              <circle cx="15.5" cy="7" r="2.2" />
              <circle cx="8.5" cy="17" r="2.2" />
            </svg>
          </div>
          <div class="min-w-0">
            <div class="text-base leading-tight font-semibold tracking-tight">{{ t('cfgPageTitle') }}</div>
            <div class="max-w-[60vw] truncate text-xs text-base-content/50">{{ statusText || configPath }}</div>
          </div>
          <div class="ml-auto flex items-center gap-2">
            <span v-if="busy" class="loading loading-spinner loading-xs text-base-content/40"></span>
            <button
              type="button"
              class="btn btn-circle btn-ghost btn-sm"
              :disabled="busy"
              :title="t('cfgRefresh')"
              :aria-label="t('cfgRefresh')"
              @click="refreshAll"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-4 w-4">
                <path d="M20 11a8 8 0 0 0-14.9-3M4 4v4h4M4 13a8 8 0 0 0 14.9 3M20 20v-4h-4" />
              </svg>
            </button>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <div class="flex flex-wrap items-center gap-1 rounded-xl bg-base-200/60 p-1">
            <button
              v-for="tab in tabs"
              :key="tab.key"
              type="button"
              class="btn btn-sm gap-1.5 border-0 shadow-none"
              :class="active === tab.key ? 'btn-primary' : 'btn-ghost'"
              @click="active = tab.key"
            >
              {{ tab.label }}
              <span
                v-if="tabBadge(tab.key)"
                class="badge badge-xs border-0 tabular-nums"
                :class="tabBadgeAlert(tab.key) ? 'badge-warning' : active === tab.key ? 'bg-base-100/20 text-primary-content' : 'badge-ghost'"
              >
                {{ tabBadge(tab.key) }}
              </span>
            </button>
          </div>
          <span
            v-if="dirtyTotal"
            class="ml-auto flex items-center gap-1.5 rounded-full bg-warning/15 px-2.5 py-1 text-xs text-warning"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-warning"></span>
            {{ t('cfgUnsavedCount', { count: dirtyTotal }) }}
          </span>
        </div>
      </div>

      <div
        v-if="error"
        class="base-container flex items-start gap-2 border border-error/30 bg-error/5 p-3 text-sm text-error"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="mt-0.5 h-4 w-4 shrink-0">
          <circle cx="12" cy="12" r="9" />
          <path d="M12 8v5M12 16.5v.1" />
        </svg>
        <span class="min-w-0 flex-1 break-all whitespace-pre-wrap">{{ error }}</span>
        <button type="button" class="btn btn-circle btn-ghost btn-xs" aria-label="close" @click="error = ''">×</button>
      </div>

      <template v-if="active === 'rules'">
        <div class="base-container flex flex-col gap-3 p-3">
          <div class="flex items-center gap-2">
            <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-base-200/70 text-base-content/60">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="h-4 w-4">
                <circle cx="11" cy="11" r="6.5" />
                <path d="m16 16 4.5 4.5" />
              </svg>
            </span>
            <div class="text-sm font-semibold">{{ t('cfgRuleTestTitle') }}</div>
          </div>
          <div class="flex flex-wrap gap-2">
            <input
              v-model="testDomain"
              class="input input-sm min-w-0 flex-1 font-mono"
              :placeholder="t('cfgRuleTestPlaceholder')"
              @keyup.enter="runRuleTest"
            />
            <button
              class="btn btn-sm btn-primary gap-1.5"
              :disabled="testing || !testDomain"
              @click="runRuleTest"
            >
              <span v-if="testing" class="loading loading-spinner loading-xs"></span>
              {{ t('cfgTest') }}
            </button>
          </div>
          <div
            v-if="testText"
            class="rounded-lg border border-base-300/50 bg-base-200/40 p-2 font-mono text-xs leading-relaxed whitespace-pre-wrap"
          >
            {{ testText }}
          </div>
        </div>

        <div class="base-container flex flex-col gap-3 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold">{{ t('cfgRuleSets') }}</span>
              <span class="badge badge-ghost badge-sm tabular-nums">{{ ruleSets.length }}</span>
            </div>
            <span class="text-xs text-base-content/50">{{ t('cfgRuleSetTip') }}</span>
            <button
              class="btn btn-sm btn-primary ml-auto gap-1.5"
              :disabled="!!savingRuleSet || busy || !dirtyCount"
              @click="saveAllRuleSets"
            >
              <span v-if="savingRuleSet" class="loading loading-spinner loading-xs"></span>
              {{ t('cfgSave') }}<template v-if="dirtyCount"> ({{ dirtyCount }})</template>
            </button>
          </div>
          <div class="flex items-start gap-1.5 rounded-lg bg-base-200/40 px-2.5 py-1.5 text-xs text-base-content/60">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="mt-0.5 h-3.5 w-3.5 shrink-0">
              <circle cx="12" cy="12" r="9" />
              <path d="M12 11v5M12 7.5v.1" />
            </svg>
            <span>{{ t('cfgRuleSetOrderTip') }}</span>
          </div>
          <div class="flex flex-col gap-1.5">
            <div
              v-for="(rs, i) in ruleSets"
              :key="rs.name"
              class="flex flex-wrap items-center gap-1.5 rounded-xl border p-1.5 transition-colors"
              :class="ruleSetDirty(rs) ? 'border-warning/40 bg-warning/5' : 'border-base-300/50 bg-base-200/20'"
            >
              <span class="w-6 text-center text-xs tabular-nums text-base-content/40">{{ rs.order ? i + 1 : '–' }}</span>
              <div class="flex items-center gap-0.5">
                <button
                  type="button"
                  class="btn btn-circle btn-ghost btn-xs"
                  :disabled="!!savingRuleSet || busy || !canMoveRuleSet(i, -1)"
                  title="↑"
                  aria-label="↑"
                  @click="moveRuleSet(i, -1)"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="m6 15 6-6 6 6" /></svg>
                </button>
                <button
                  type="button"
                  class="btn btn-circle btn-ghost btn-xs"
                  :disabled="!!savingRuleSet || busy || !canMoveRuleSet(i, 1)"
                  title="↓"
                  aria-label="↓"
                  @click="moveRuleSet(i, 1)"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="m6 9 6 6 6-6" /></svg>
                </button>
              </div>
              <span
                v-if="ruleSetDirty(rs)"
                class="h-1.5 w-1.5 shrink-0 rounded-full bg-warning"
                :title="t('cfgFieldModified')"
              ></span>
              <span class="badge badge-outline badge-sm max-w-32 truncate font-mono" :title="rs.name">{{ rs.name }}</span>
              <span class="w-24 shrink-0 truncate text-[11px] text-base-content/45" :title="rs.behavior + '/' + rs.format">{{ rs.behavior }}/{{ rs.format }}</span>
              <input
                v-model="rs.url"
                class="input input-sm min-w-40 flex-1 font-mono text-xs"
                placeholder="https://... .mrs / .yaml"
                spellcheck="false"
              />
              <label class="flex items-center gap-1" :title="t('cfgRuleSetInterval')">
                <input
                  v-model="rs.interval"
                  class="input input-sm w-20 text-right font-mono text-xs"
                  :aria-label="t('cfgRuleSetInterval')"
                  placeholder="86400"
                />
                <span class="text-[10px] text-base-content/40">{{ t('cfgRuleSetIntervalShort') }}</span>
              </label>
              <select v-model="rs.policy" class="select select-sm w-36">
                <option v-if="!rs.policy" value="">{{ t('cfgRuleSetNoPolicy') }}</option>
                <option v-if="rs.policy && !policyNames.includes(rs.policy)" :value="rs.policy">
                  {{ rs.policy }}
                </option>
                <option v-for="g in policyOptions" :key="g.name" :value="g.name">
                  {{ g.name }}{{ g.hidden ? ' · ' + t('cfgHidden') : '' }}
                </option>
              </select>
              <button
                type="button"
                class="btn btn-circle btn-ghost btn-sm text-error/70 hover:bg-error/10 hover:text-error"
                :disabled="!!savingRuleSet || busy"
                :title="t('cfgDelete')"
                :aria-label="t('cfgDelete')"
                @click="deleteRuleSetRow(rs)"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-4 w-4">
                  <path d="M4 7h16M10 11v6M14 11v6M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12M9 7V4h6v3" />
                </svg>
              </button>
            </div>
          </div>
          <div class="rounded-xl border border-dashed border-base-300 p-2.5">
            <div class="mb-2 text-xs font-medium text-base-content/60">{{ t('cfgRuleSetNewTitle') }}</div>
            <div class="flex flex-wrap items-center gap-2">
              <input
                v-model="newRuleSet.name"
                class="input input-sm w-32"
                :placeholder="t('cfgRuleSetName')"
              />
              <select v-model="newRuleSet.behavior" class="select select-sm w-28">
                <option value="domain">domain</option>
                <option value="ipcidr">ipcidr</option>
                <option value="classical">classical</option>
              </select>
              <select v-model="newRuleSet.format" class="select select-sm w-24">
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
                class="input input-sm w-20 text-right font-mono text-xs"
                :title="t('cfgRuleSetInterval')"
                :placeholder="t('cfgRuleSetIntervalShort')"
              />
              <select v-model="newRuleSet.policy" class="select select-sm w-40">
                <option value="">{{ t('cfgChoosePolicy') }}</option>
                <option v-for="g in policyOptions" :key="g.name" :value="g.name">
                  {{ g.name }}{{ g.hidden ? ' · ' + t('cfgHidden') : '' }}
                </option>
              </select>
              <button
                class="btn btn-sm btn-primary gap-1.5"
                :disabled="!!savingRuleSet || !newRuleSet.name || !newRuleSet.url || !newRuleSet.policy"
                @click="addRuleSet"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" class="h-3.5 w-3.5"><path d="M12 5v14M5 12h14" /></svg>
                {{ t('cfgRuleSetAdd') }}
              </button>
            </div>
          </div>
        </div>

        <div class="base-container flex flex-col gap-3 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-sm font-semibold">{{ t('cfgCustomRules') }}</span>
            <span class="badge badge-ghost badge-sm tabular-nums">{{ customRows.length }} {{ t('cfgRulesUnit') }}</span>
            <span class="text-xs text-base-content/50">{{ t('cfgPolicyTip') }}</span>
            <button
              class="btn btn-sm btn-ghost ml-auto gap-1.5"
              :disabled="configBusy || savingCustom || busy"
              @click="reloadConfigFromRules"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="M20 11a8 8 0 0 0-14.9-3M4 4v4h4M4 13a8 8 0 0 0 14.9 3M20 20v-4h-4" /></svg>
              {{ t('cfgReloadNow') }}
            </button>
            <button
              class="btn btn-sm btn-primary gap-1.5"
              :disabled="savingCustom || busy || !customDirty"
              @click="saveCustomRules"
            >
              <span v-if="savingCustom" class="loading loading-spinner loading-xs"></span>
              {{ t('cfgSave') }}
            </button>
          </div>
          <div
            v-if="customNotice"
            class="flex items-start gap-2 rounded-lg border p-2 text-xs"
            :class="customNoticeClass"
            role="status"
          >
            <span class="min-w-0 flex-1">{{ customNotice.text }}</span>
            <button type="button" class="btn btn-circle btn-ghost btn-xs" aria-label="close" @click="customNotice = null">×</button>
          </div>
          <div
            v-if="customIssues.length"
            class="flex flex-col gap-1 rounded-xl border border-error/20 bg-error/5 p-2 text-xs"
          >
            <div
              v-for="(issue, i) in customIssues"
              :key="i"
              class="flex items-start gap-1.5"
              :class="issue.Level === 'error' ? 'text-error' : 'text-warning'"
            >
              <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-current"></span>
              <span class="min-w-0 break-all">{{ t('cfgLine', { line: issue.Line }) }} · {{ issue.Message }} · {{ issue.Text }}</span>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-sm btn-outline gap-1.5"
              :disabled="savingCustom"
              @click="addCustomRow"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" class="h-3.5 w-3.5"><path d="M12 5v14M5 12h14" /></svg>
              {{ t('cfgAddRule') }}
            </button>
            <span v-if="customDirty" class="badge badge-warning badge-sm">{{ t('cfgUnsavedBadge') }}</span>
          </div>
          <div class="flex flex-col gap-1.5">
            <div
              v-for="(row, i) in customRows"
              :key="i"
              class="flex flex-wrap items-center gap-2 rounded-xl border border-base-300/50 bg-base-200/20 p-1.5"
            >
              <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-base-200/70 text-xs tabular-nums text-base-content/50">{{ i + 1 }}</span>
              <select v-model="row.type" class="select select-sm w-48 font-mono text-xs" @change="onRuleTypeChange(row)">
                <option v-if="row.type && !ruleTypeNames.includes(row.type)" :value="row.type">
                  {{ row.type }}
                </option>
                <option v-for="rt in ruleTypes" :key="rt.type" :value="rt.type">
                  {{ rt.type }} · {{ t(rt.labelKey) }}
                </option>
              </select>
              <input
                v-model="row.payload"
                class="input input-sm min-w-40 flex-1 font-mono text-xs"
                :placeholder="payloadPlaceholder(row.type)"
                spellcheck="false"
              />
              <select
                v-if="isIpRule(row.type)"
                v-model="row.noResolve"
                class="select select-sm w-44"
                :title="t('cfgNoResolveTip')"
              >
                <option :value="false">{{ t('cfgNoResolveOff') }}</option>
                <option :value="true">{{ t('cfgNoResolveOn') }}</option>
              </select>
              <select v-model="row.policy" class="select select-sm w-40">
                <option v-if="row.policy && !policyNames.includes(row.policy)" :value="row.policy">
                  {{ row.policy }}
                </option>
                <option v-for="g in policyOptions" :key="g.name" :value="g.name">
                  {{ g.name }}{{ g.hidden ? ' · ' + t('cfgHidden') : '' }}
                </option>
              </select>
              <button
                type="button"
                class="btn btn-sm btn-ghost px-2 text-error/70 hover:bg-error/10 hover:text-error"
                :disabled="savingCustom"
                @click="removeCustomRow(i)"
              >
                {{ t('cfgDelete') }}
              </button>
            </div>
          </div>
        </div>

        <div class="base-container p-3 text-xs leading-relaxed text-base-content/55">
          {{ t('cfgRuleFormatTip') }}
        </div>
      </template>

      <template v-else-if="active === 'config'">
        <div class="base-container flex flex-col gap-3 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <span class="text-sm font-semibold">{{ t('cfgConfigFile') }}</span>
              <span class="max-w-[40vw] truncate font-mono text-[11px] text-base-content/45" :title="configPath">{{ configPath }}</span>
            </div>
            <div class="ml-auto flex flex-wrap items-center gap-2">
              <div class="join">
                <button
                  type="button"
                  class="btn btn-sm join-item gap-1.5"
                  :class="configMode === 'form' ? 'btn-primary' : 'btn-ghost'"
                  @click="configMode = 'form'"
                >
                  {{ t('cfgModeForm') }}
                </button>
                <button
                  type="button"
                  class="btn btn-sm join-item gap-1.5"
                  :class="configMode === 'yaml' ? 'btn-primary' : 'btn-ghost'"
                  @click="configMode = 'yaml'"
                >
                  {{ t('cfgModeYaml') }}
                </button>
              </div>
              <button
                type="button"
                class="btn btn-sm btn-ghost gap-1.5"
                :disabled="configBusy"
                @click="reloadConfigFile"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="M20 11a8 8 0 0 0-14.9-3M4 4v4h4M4 13a8 8 0 0 0 14.9 3M20 20v-4h-4" /></svg>
                {{ t('cfgReloadFile') }}
              </button>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-sm gap-1.5"
              :class="showProfileImport ? 'btn-warning btn-outline' : 'btn-ghost'"
              :disabled="configBusy"
              @click="showProfileImport = !showProfileImport"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="M10 13a5 5 0 0 0 7.1.1l2-2a5 5 0 0 0-7.1-7.1l-1.1 1.1M14 11a5 5 0 0 0-7.1-.1l-2 2A5 5 0 0 0 12 20l1.1-1.1" /></svg>
              {{ t('cfgProfileImport') }}
            </button>
            <template v-if="configMode === 'yaml'">
              <button
                type="button"
                class="btn btn-sm btn-ghost gap-1.5"
                :disabled="configBusy"
                @click="doValidate"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="m5 12 5 5L20 7" /></svg>
                {{ t('cfgValidate') }}
              </button>
              <button
                type="button"
                class="btn btn-sm btn-ghost gap-1.5"
                :disabled="configBusy"
                @click="doHotReload"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="M20 11a8 8 0 0 0-14.9-3M4 4v4h4M4 13a8 8 0 0 0 14.9 3M20 20v-4h-4" /></svg>
                {{ t('cfgHotReload') }}
              </button>
            </template>
            <div class="ml-auto flex flex-wrap items-center gap-2">
              <button
                v-if="dirtyTotal"
                type="button"
                class="btn btn-sm btn-ghost gap-1.5"
                :disabled="configBusy"
                @click="discardConfigChanges"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5"><path d="M9 14 4 9l5-5M4 9h10a6 6 0 0 1 6 6v1" /></svg>
                {{ t('cfgDiscard') }}
              </button>
              <button
                type="button"
                class="btn btn-sm btn-primary gap-1.5"
                :disabled="configBusy || !configDirty"
                :title="t('cfgShortcutSave')"
                @click="configMode === 'form' ? saveConfigFields(false) : doSaveConfig(false)"
              >
                <span v-if="configBusy" class="loading loading-spinner loading-xs"></span>
                {{ t('cfgSaveReload') }}
              </button>
              <button
                type="button"
                class="btn btn-sm btn-warning btn-outline gap-1.5"
                :disabled="configBusy || !configDirty"
                :title="t('cfgConfirmRestart')"
                @click="configMode === 'form' ? saveConfigFields(true) : doSaveConfig(true)"
              >
                {{ t('cfgSaveRestart') }}
              </button>
            </div>
          </div>

          <div
            v-if="configDirty"
            class="flex flex-wrap items-center gap-2 text-[11px] text-base-content/45"
          >
            <span class="badge badge-warning badge-sm">{{ t('cfgUnsavedBadge') }}</span>
            <span>{{ t('cfgUnsavedCount', { count: dirtyTotal }) }}</span>
            <span class="ml-auto hidden sm:inline">{{ t('cfgShortcutSave') }}</span>
          </div>

          <div
            v-if="showProfileImport"
            class="flex flex-col gap-2 rounded-xl border border-warning/40 bg-warning/5 p-3"
          >
            <div class="flex items-start gap-1.5">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="mt-0.5 h-4 w-4 shrink-0 text-warning">
                <path d="M12 9v4M12 17v.1M10.3 3.9 2.6 17.5A1.5 1.5 0 0 0 3.9 20h16.2a1.5 1.5 0 0 0 1.3-2.5L13.7 3.9a2 2 0 0 0-3.4 0Z" />
              </svg>
              <div class="min-w-0 flex-1">
                <div class="text-xs font-semibold">{{ t('cfgProfileTitle') }}</div>
                <div class="mt-0.5 text-[11px] text-base-content/55">{{ t('cfgProfileImportHint') }}</div>
              </div>
            </div>
            <div class="flex flex-wrap gap-2">
              <input
                v-model="profileUrl"
                class="input input-sm min-w-0 flex-1 font-mono text-xs"
                :placeholder="t('cfgProfilePlaceholder')"
                spellcheck="false"
              />
              <button
                class="btn btn-sm btn-primary gap-1.5"
                :disabled="configBusy || !profileUrl"
                @click="doFetchProfile"
              >
                <span v-if="configBusy" class="loading loading-spinner loading-xs"></span>
                {{ t('cfgFetchValidate') }}
              </button>
            </div>
            <div v-if="profileNote" class="text-xs whitespace-pre-wrap">{{ profileNote }}</div>
            <div v-if="profileOutput" class="text-xs whitespace-pre-wrap text-error">{{ profileOutput }}</div>
            <textarea
              v-if="profileContent"
              v-model="profileContent"
              class="textarea textarea-sm w-full font-mono text-xs leading-relaxed"
              rows="12"
              spellcheck="false"
            ></textarea>
            <button
              v-if="profileContent"
              class="btn btn-sm btn-warning self-start gap-1.5"
              :disabled="configBusy"
              @click="applyProfile"
            >
              {{ t('cfgOverwrite') }}
            </button>
          </div>

          <div
            v-if="configOutput"
            class="flex flex-col gap-1 rounded-xl border p-3"
            :class="configOutputError ? 'border-error/30 bg-error/5 text-error' : 'border-base-300/50 bg-base-200/30'"
          >
            <div class="flex items-center gap-1.5 text-xs font-semibold">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5">
                <path d="M4 6h16M4 12h16M4 18h10" />
              </svg>
              {{ t('cfgResult') }}
            </div>
            <pre class="max-h-72 overflow-auto font-mono text-xs leading-relaxed whitespace-pre-wrap">{{ configOutput }}</pre>
          </div>

          <template v-if="configMode === 'form'">
            <div class="flex items-start gap-1.5 rounded-lg bg-base-200/40 px-2.5 py-1.5 text-xs text-base-content/60">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="mt-0.5 h-3.5 w-3.5 shrink-0">
                <circle cx="12" cy="12" r="9" />
                <path d="M12 11v5M12 7.5v.1" />
              </svg>
              <span>{{ t('cfgFormHint') }}</span>
            </div>
            <div
              v-if="configMixin"
              class="flex items-start gap-1.5 rounded-lg border border-warning/30 bg-warning/10 px-2.5 py-1.5 text-xs text-warning"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="mt-0.5 h-3.5 w-3.5 shrink-0">
                <path d="M12 9v4M12 17v.1M10.3 3.9 2.6 17.5A1.5 1.5 0 0 0 3.9 20h16.2a1.5 1.5 0 0 0 1.3-2.5L13.7 3.9a2 2 0 0 0-3.4 0Z" />
              </svg>
              <span>{{ t('cfgNikkiMixinHint') }}</span>
            </div>

            <div class="relative">
              <span class="pointer-events-none absolute inset-y-0 left-2.5 flex items-center text-base-content/35">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" class="h-3.5 w-3.5">
                  <circle cx="11" cy="11" r="6.5" />
                  <path d="m16 16 4.5 4.5" />
                </svg>
              </span>
              <input
                v-model="fieldFilter"
                class="input input-sm w-full pr-8 pl-8"
                :placeholder="t('cfgFormSearchPlaceholder')"
                spellcheck="false"
              />
              <button
                v-if="fieldFilter"
                type="button"
                class="btn btn-circle btn-ghost btn-xs absolute top-1/2 right-1.5 -translate-y-1/2"
                aria-label="clear"
                @click="fieldFilter = ''"
              >
                ×
              </button>
            </div>

            <div
              v-if="normalizedQuery && !filteredFieldGroups.length && !filteredProviders.length"
              class="rounded-xl border border-dashed border-base-300 p-6 text-center text-xs text-base-content/50"
            >
              {{ t('cfgFormSearchEmpty') }}
            </div>

            <div
              v-for="g in filteredFieldGroups"
              :key="g.name"
              class="overflow-hidden rounded-xl border border-base-300/60 bg-base-100"
            >
              <button
                type="button"
                class="flex w-full flex-wrap items-center gap-2 bg-base-200/40 px-3 py-2 text-left transition-colors hover:bg-base-200/70"
                :aria-expanded="!isGroupCollapsed(g.name)"
                @click="toggleGroup(g.name)"
              >
                <svg
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  class="h-3.5 w-3.5 shrink-0 text-base-content/45 transition-transform"
                  :class="isGroupCollapsed(g.name) ? '' : 'rotate-90'"
                >
                  <path d="m9 6 6 6-6 6" />
                </svg>
                <span class="text-xs font-semibold tracking-wide">{{ g.name }}</span>
                <span class="badge badge-ghost badge-xs tabular-nums">{{ g.fields.length }}</span>
                <span
                  v-if="groupDirtyCount(g.fields)"
                  class="badge badge-warning badge-xs tabular-nums"
                >
                  {{ groupDirtyCount(g.fields) }} {{ t('cfgFieldModified') }}
                </span>
              </button>
              <div v-show="!isGroupCollapsed(g.name)" class="flex flex-col gap-2.5 p-3">
                <div
                  v-for="f in g.fields"
                  :key="f.path"
                  class="flex flex-col gap-1"
                  :class="fieldDirty(f.path) ? 'rounded-lg bg-warning/5 p-1.5 -m-1.5' : ''"
                >
                  <div class="flex flex-wrap items-center gap-2 text-xs">
                    <span class="flex w-44 shrink-0 items-center gap-1.5 truncate text-base-content/80" :title="f.path">
                      <span v-if="fieldDirty(f.path)" class="h-1.5 w-1.5 shrink-0 rounded-full bg-warning"></span>
                      <span class="truncate" :title="f.label">{{ f.label }}</span>
                    </span>
                    <input
                      v-if="f.kind === 'bool'"
                      type="checkbox"
                      class="checkbox checkbox-sm"
                      :checked="fieldDrafts[f.path] === 'true'"
                      @change="setFieldBool(f.path, $event)"
                    />
                    <select
                      v-else-if="f.kind === 'select'"
                      v-model="fieldDrafts[f.path]"
                      class="select select-sm w-44 font-mono text-xs"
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
                      class="input input-sm w-28 text-right font-mono text-xs"
                    />
                    <input
                      v-else-if="f.kind === 'string'"
                      v-model="fieldDrafts[f.path]"
                      class="input input-sm min-w-0 flex-1 font-mono text-xs"
                      spellcheck="false"
                    />
                    <span class="ml-auto shrink-0 font-mono text-[10px] text-base-content/35">{{ f.path }}</span>
                  </div>
                  <textarea
                    v-if="f.kind === 'list' || f.kind === 'map' || f.kind === 'kv'"
                    v-model="fieldDrafts[f.path]"
                    class="textarea textarea-sm w-full font-mono text-xs leading-relaxed"
                    :rows="f.kind === 'list' ? 2 : 3"
                    spellcheck="false"
                    :placeholder="f.kind === 'kv' ? t('cfgFormKvPlaceholder') : f.kind === 'map' ? t('cfgFormMapPlaceholder') : t('cfgFormListPlaceholder')"
                  ></textarea>
                </div>
              </div>
            </div>

            <div class="mt-1 flex flex-wrap items-center gap-2 border-t border-base-200 pt-3">
              <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5">
                  <path d="M10 13a5 5 0 0 0 7.1.1l2-2a5 5 0 0 0-7.1-7.1l-1.1 1.1M14 11a5 5 0 0 0-7.1-.1l-2 2A5 5 0 0 0 12 20l1.1-1.1" />
                </svg>
              </span>
              <span class="text-xs font-semibold tracking-wide">{{ t('cfgProvidersTitle') }}</span>
              <span class="badge badge-ghost badge-xs tabular-nums">{{ providerRows.length }} {{ t('cfgRulesUnit') }}</span>
              <span class="text-[11px] text-base-content/45">{{ t('cfgProvidersHint') }}</span>
              <button
                type="button"
                class="btn btn-sm btn-outline ml-auto gap-1.5"
                :disabled="configBusy"
                @click="addProviderRow"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" class="h-3.5 w-3.5"><path d="M12 5v14M5 12h14" /></svg>
                {{ t('cfgProviderAdd') }}
              </button>
            </div>
            <div
              v-if="!filteredProviders.length"
              class="rounded-xl border border-dashed border-base-300 p-4 text-center text-xs text-base-content/50"
            >
              {{ providerRows.length ? t('cfgFormSearchEmpty') : t('cfgProvidersEmpty') }}
            </div>
            <div
              v-for="p in filteredProviders"
              :key="p.key"
              class="flex flex-col gap-3 rounded-xl border p-3 transition-colors"
              :class="p.isNew ? 'border-success/40 bg-success/5' : providerDirty(p) ? 'border-warning/40 bg-warning/5' : 'border-base-300/60'"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg"
                  :class="p.isNew ? 'bg-success/15 text-success' : 'bg-base-200/70 text-base-content/55'"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5">
                    <path d="M10 13a5 5 0 0 0 7.1.1l2-2a5 5 0 0 0-7.1-7.1l-1.1 1.1M14 11a5 5 0 0 0-7.1-.1l-2 2A5 5 0 0 0 12 20l1.1-1.1" />
                  </svg>
                </span>
                <template v-if="p.isNew">
                  <input
                    v-model="p.name"
                    class="input input-sm w-52 font-mono text-xs"
                    :placeholder="t('cfgProviderName')"
                    spellcheck="false"
                  />
                  <span class="badge badge-success badge-sm">{{ t('cfgProviderNew') }}</span>
                </template>
                <template v-else>
                  <span class="font-mono text-sm font-semibold">{{ p.name }}</span>
                  <span class="badge badge-ghost badge-sm">{{ t('cfgProviderBadge') }}</span>
                  <span v-if="providerDirty(p)" class="badge badge-warning badge-sm">{{ t('cfgFieldModified') }}</span>
                </template>
                <button
                  type="button"
                  class="btn btn-sm btn-ghost ml-auto gap-1 text-error/70 hover:bg-error/10 hover:text-error"
                  :disabled="configBusy"
                  @click="removeProviderRow(p.key)"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5">
                    <path d="M4 7h16M10 11v6M14 11v6M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12M9 7V4h6v3" />
                  </svg>
                  {{ t('cfgDelete') }}
                </button>
              </div>
              <div class="grid gap-2 md:grid-cols-2">
                <div
                  v-for="f in p.fields"
                  :key="f.path"
                  class="flex flex-col gap-1"
                  :class="[providerFieldWide(f.path) ? 'md:col-span-2' : '', providerFieldDirty(p, f) ? 'rounded-lg bg-warning/10 p-1.5 -m-1.5' : '']"
                >
                  <div class="flex flex-wrap items-center gap-2 text-xs">
                    <span class="flex w-40 shrink-0 items-center gap-1.5 truncate text-base-content/75" :title="f.path">
                      <span v-if="providerFieldDirty(p, f)" class="h-1.5 w-1.5 shrink-0 rounded-full bg-warning"></span>
                      <span class="truncate">{{ providerFieldLabel(f.path) }}</span>
                    </span>
                    <select v-if="f.path === 'type'" v-model="f.value" class="select select-sm w-36 font-mono text-xs">
                      <option value="http">http</option>
                      <option value="file">file</option>
                    </select>
                    <input
                      v-else-if="f.kind === 'bool'"
                      type="checkbox"
                      class="checkbox checkbox-sm"
                      :checked="f.value === 'true'"
                      @change="setProviderBool(f, $event)"
                    />
                    <input
                      v-else-if="f.kind === 'int'"
                      v-model="f.value"
                      type="number"
                      min="0"
                      class="input input-sm w-28 text-right font-mono text-xs"
                    />
                    <input
                      v-else
                      v-model="f.value"
                      class="input input-sm min-w-0 flex-1 font-mono text-xs"
                      spellcheck="false"
                    />
                    <span class="ml-auto shrink-0 font-mono text-[10px] text-base-content/35">{{ f.path }}</span>
                  </div>
                </div>
              </div>
              <div v-if="p.isNew" class="text-[11px] text-base-content/50">{{ t('cfgProviderNewHint') }}</div>
              <div v-else-if="!p.fields.length" class="text-[11px] text-base-content/50">
                {{ t('cfgProviderInlineHint') }}
              </div>
            </div>
          </template>
          <template v-else>
            <textarea
              v-model="configDraft"
              class="textarea textarea-sm w-full font-mono text-xs leading-relaxed"
              rows="24"
              spellcheck="false"
              wrap="off"
            ></textarea>
          </template>
        </div>
      </template>

      <template v-else-if="active === 'backups'">
        <div class="base-container flex flex-col gap-3 p-3">
          <div class="flex flex-wrap items-center gap-2">
            <label class="flex cursor-pointer items-center gap-2 text-sm font-semibold">
              <input
                type="checkbox"
                class="checkbox checkbox-sm"
                :checked="allSelected"
                :disabled="busy || !backups.length"
                @change="toggleAllBackups"
              />
              {{ t('cfgBackupsTitle', { keep }) }}
            </label>
            <span class="badge badge-ghost badge-sm tabular-nums">{{ backups.length }}</span>
            <span class="text-xs text-base-content/50">{{ t('cfgSelectedCount', { count: selectedBackups.length }) }}</span>
            <button
              class="btn btn-sm btn-error btn-outline ml-auto gap-1.5"
              :disabled="busy || !selectedBackups.length"
              @click="doDeleteSelected"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5">
                <path d="M4 7h16M10 11v6M14 11v6M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12M9 7V4h6v3" />
              </svg>
              {{ t('cfgDeleteSelected') }}
            </button>
          </div>
          <div
            v-if="backupsMessage"
            class="flex items-start gap-2 rounded-lg border p-2 text-xs"
            :class="backupsMessageClass"
            role="status"
          >
            <span class="min-w-0 flex-1 break-all whitespace-pre-wrap">{{ backupsMessage.text }}</span>
            <button type="button" class="btn btn-circle btn-ghost btn-xs" aria-label="close" @click="backupsMessage = null">×</button>
          </div>
          <div
            v-if="!backups.length"
            class="rounded-xl border border-dashed border-base-300 p-6 text-center text-xs text-base-content/50"
          >
            {{ t('cfgNoBackups') }}
          </div>
          <div v-else class="flex flex-col gap-1.5">
            <div
              v-for="b in backups"
              :key="b.name"
              class="flex flex-wrap items-center gap-2 rounded-xl border border-base-300/50 bg-base-200/20 px-2.5 py-2 transition-colors hover:bg-base-200/40"
            >
              <input
                type="checkbox"
                class="checkbox checkbox-sm"
                :checked="selectedBackups.includes(b.path || b.name)"
                :disabled="busy"
                @change="toggleBackup(b)"
              />
              <span class="badge badge-outline badge-sm">{{ kindLabel(b.kind) }}</span>
              <span class="max-w-[45%] truncate font-mono text-xs" :title="b.name">{{ b.name }}</span>
              <span class="text-[11px] tabular-nums text-base-content/45">{{ prettySize(b.size) }} · {{ b.modTime }}</span>
              <div class="ml-auto flex items-center gap-1.5">
                <button
                  v-if="b.restorable !== false"
                  class="btn btn-sm btn-outline gap-1"
                  :disabled="busy"
                  @click="doRestore(b)"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-3.5 w-3.5">
                    <path d="M9 14 4 9l5-5M4 9h10a6 6 0 0 1 6 6v1" />
                  </svg>
                  {{ t('cfgRestore') }}
                </button>
                <button
                  type="button"
                  class="btn btn-circle btn-ghost btn-sm text-error/70 hover:bg-error/10 hover:text-error"
                  :disabled="busy"
                  :title="t('cfgDelete')"
                  :aria-label="t('cfgDelete')"
                  @click="doDeleteBackup(b)"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="h-4 w-4">
                    <path d="M4 7h16M10 11v6M14 11v6M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12M9 7V4h6v3" />
                  </svg>
                </button>
              </div>
            </div>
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
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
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
const customBase = ref('[]')
const markCustomBase = () => {
  customBase.value = JSON.stringify(customRows.value)
}
const customDirty = computed(() => JSON.stringify(customRows.value) !== customBase.value)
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
const configBase = ref('')
const fieldBase = reactive<Record<string, string>>({})
const fieldFilter = ref('')
const collapsedGroups = reactive<Record<string, boolean>>({})
const configOutputError = ref(false)
const backupsMessage = ref<RulesNotice | null>(null)
const backupsMessageClass = computed(() => {
  if (!backupsMessage.value) return ''
  if (backupsMessage.value.kind === 'ok') return 'border-success/30 bg-success/10 text-success'
  if (backupsMessage.value.kind === 'warn') return 'border-warning/30 bg-warning/10 text-warning'
  return 'border-error/30 bg-error/10 text-error'
})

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
const providerSnapshot = ref<ProviderDraft[]>([])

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
  const drafts = arr.map(toProviderDraft)
  const clone = (d: ProviderDraft): ProviderDraft => ({ ...d, fields: d.fields.map((f) => ({ ...f })) })
  providerSnapshot.value = drafts.map(clone)
  providerRows.value = drafts.map(clone)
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
const removeProviderRow = (key: string) => {
  const i = providerRows.value.findIndex((x) => x.key === key)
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

const fieldDirty = (path: string) => (fieldDrafts[path] ?? '') !== (fieldBase[path] ?? '')
const dirtyFieldCount = computed(() => configFields.value.filter((f) => fieldDirty(f.path)).length)
const providerFieldDirty = (p: ProviderDraft, f: AdminProviderField) =>
  !p.isNew && (providerBase.value[p.originalName]?.[f.path] ?? '') !== f.value
const providerDirty = (p: ProviderDraft) => {
  if (p.isNew) return true
  return p.fields.some((f) => providerFieldDirty(p, f))
}
const dirtyProviderCount = computed(() => {
  let n = 0
  const present = new Set<string>()
  for (const p of providerRows.value) {
    if (p.isNew) {
      n++
      continue
    }
    present.add(p.originalName)
    if (p.fields.some((f) => (providerBase.value[p.originalName]?.[f.path] ?? '') !== f.value)) n++
  }
  for (const name of Object.keys(providerBase.value)) {
    if (!present.has(name)) n++
  }
  return n
})
const formDirty = computed(() => dirtyFieldCount.value + dirtyProviderCount.value)
const yamlDirty = computed(() => configDraft.value !== configBase.value)
const configDirty = computed(() => (configMode.value === 'form' ? formDirty.value : yamlDirty.value ? 1 : 0))
const dirtyTotal = computed(() => configDirty.value)
const groupDirtyCount = (fields: AdminConfigField[]) => fields.filter((f) => fieldDirty(f.path)).length
const normalizedQuery = computed(() => fieldFilter.value.trim().toLowerCase())
const fieldMatchesQuery = (f: AdminConfigField) => {
  const q = normalizedQuery.value
  if (!q) return true
  return [f.label, f.path, fieldDrafts[f.path] ?? ''].some((s) => String(s).toLowerCase().includes(q))
}
const filteredFieldGroups = computed(() => {
  const q = normalizedQuery.value
  if (!q) return fieldGroups.value
  const out: { name: string; fields: AdminConfigField[] }[] = []
  for (const g of fieldGroups.value) {
    const groupHit = g.name.toLowerCase().includes(q)
    const fields = g.fields.filter((f) => fieldMatchesQuery(f))
    if (groupHit || fields.length) out.push({ name: g.name, fields: groupHit ? g.fields : fields })
  }
  return out
})
const providerMatchesQuery = (p: ProviderDraft) => {
  const q = normalizedQuery.value
  if (!q) return true
  const hay = [p.name, ...p.fields.flatMap((f) => [f.path, providerFieldLabel(f.path), f.value])].join(' ')
  return hay.toLowerCase().includes(q)
}
const filteredProviders = computed(() => providerRows.value.filter(providerMatchesQuery))
const isGroupCollapsed = (name: string) => !normalizedQuery.value && Boolean(collapsedGroups[name])
const toggleGroup = (name: string) => {
  collapsedGroups[name] = !collapsedGroups[name]
}
const providerFieldWide = (path: string) =>
  ['url', 'path', 'filter', 'exclude-filter', 'exclude-type', 'override.additional-prefix', 'health-check.url'].includes(path)
const ruleSetDirty = (rs: AdminRuleSet) => JSON.stringify(rs) !== ruleSetBase.value[rs.name]
const tabBadge = (key: string) => {
  if (key === 'rules') return customRows.value.length ? String(customRows.value.length) : ''
  if (key === 'config') return configDirty.value ? t('cfgUnsavedBadge') : ''
  if (key === 'backups') return backups.value.length ? String(backups.value.length) : ''
  return ''
}
const tabBadgeAlert = (key: string) => key === 'config' && configDirty.value
const discardConfigChanges = () => {
  for (const f of configFields.value) fieldDrafts[f.path] = fieldBase[f.path] ?? f.value
  providerRows.value = providerSnapshot.value.map((d) => ({ ...d, fields: d.fields.map((f) => ({ ...f })) }))
  configDraft.value = configBase.value
}

const loadConfig = async () => {
  try {
    const payload = await getAdminConfig()
    configDraft.value = payload.content
    configBase.value = payload.content
    configPath.value = payload.path
  } catch (e) {
    error.value = (e as Error).message
  }
}

const loadFields = async () => {
  const res = await getAdminConfigFields()
  configFields.value = res.fields
  configMixin.value = Boolean(res.mixin)
  for (const f of res.fields) {
    fieldDrafts[f.path] = f.value
    fieldBase[f.path] = f.value
  }
  applyProvidersPayload(res.providers)
}

const reloadConfigFile = async () => {
  if (dirtyTotal.value && !window.confirm(t('cfgConfirmDiscard'))) return
  configBusy.value = true
  configOutputError.value = false
  try {
    await loadConfig()
    await loadFields()
    configOutput.value = ''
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
  configOutputError.value = false
  try {
    const values: Record<string, string> = {}
    for (const f of configFields.value) values[f.path] = fieldDrafts[f.path] ?? f.value
    const providerChanges = buildProviderChanges()
    const res = await saveAdminConfigFields(values, !full, providerChanges)
    configFields.value = res.fields
    configMixin.value = Boolean(res.mixin)
    for (const f of res.fields) {
      fieldDrafts[f.path] = f.value
      fieldBase[f.path] = f.value
    }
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
      const status = res.reload ? res.reload.status || 0 : 0
      lines.push(t('cfgHotReloadStatus', { status }))
      configOutputError.value = status < 200 || status >= 300
    }
    configOutput.value = lines.join(NL)
    statusText.value = t('cfgFormSaved')
  } catch (e) {
    configOutput.value = (e as Error).message
    configOutputError.value = true
  } finally {
    configBusy.value = false
  }
}

const refreshAll = async () => {
  busy.value = true
  error.value = ''
  backupsMessage.value = null
  try {
    const [state, custom, rs, cfg, fieldsRes, bk] = await Promise.all([
      getAdminState(),
      getAdminCustomRules(),
      getAdminRuleSets(),
      getAdminConfig(),
      getAdminConfigFields(),
      getAdminBackups(),
    ])
    statusText.value = state.mihomoVersion || 'mihomo'
    backups.value = bk.backups
    keep.value = bk.keep
    groups.value = state.groups || []
    if (custom.groups && custom.groups.length) groups.value = custom.groups
    customRows.value = custom.rules.map((r) => ({ type: r.type, payload: r.payload, policy: r.policy, noResolve: Boolean(r.noResolve) }))
    markCustomBase()
    customIssues.value = []
    customNotice.value = null
    ruleSets.value = rs.items
    markRuleSetBase()
    if (rs.groups && rs.groups.length) groups.value = rs.groups
    configDraft.value = cfg.content
    configBase.value = cfg.content
    configPath.value = cfg.path || state.config.path
    configFields.value = fieldsRes.fields
    configMixin.value = Boolean(fieldsRes.mixin)
    for (const f of fieldsRes.fields) {
      fieldDrafts[f.path] = f.value
      fieldBase[f.path] = f.value
    }
    applyProvidersPayload(fieldsRes.providers)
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
    markCustomBase()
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
  configOutputError.value = false
  try {
    const res = await validateAdminConfig(configDraft.value)
    const head = res.ok ? t('cfgValidPassed') : t('cfgValidFailed')
    configOutput.value = head + NL + (res.output || '')
    configOutputError.value = !res.ok
  } catch (e) {
    configOutput.value = (e as Error).message
    configOutputError.value = true
  } finally {
    configBusy.value = false
  }
}

const doHotReload = async () => {
  configBusy.value = true
  configOutput.value = ''
  configOutputError.value = false
  try {
    const res = await reloadAdmin(false)
    const status = res.status || 0
    configOutput.value =
      t('cfgHotReloadStatus', { status }) + NL + (res.output || '') + NL + t('cfgUsesFileOnDisk')
    configOutputError.value = status < 200 || status >= 300
  } catch (e) {
    configOutput.value = (e as Error).message
    configOutputError.value = true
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
  configOutputError.value = false
  try {
    const res = await saveAdminConfig(configDraft.value, true, full)
    const reload = res.reload || { mode: 'hot' }
    const tail =
      reload.mode === 'restart'
        ? t('cfgRestartStatus', { state: reload.ok ? t('cfgRestartOk') : t('cfgRestartFailed') })
        : t('cfgHotReloadStatus', { status: reload.status || 0 })
    configOutput.value =
      t('cfgValidateWritten', { backup: res.backup || '' }) + NL + tail + NL + (reload.output || '')
    configOutputError.value = reload.mode === 'restart' ? !reload.ok : !(reload.status && reload.status >= 200 && reload.status < 300)
    configBase.value = configDraft.value
    await loadFields()
  } catch (e) {
    configOutput.value = (e as Error).message
    configOutputError.value = true
  } finally {
    configBusy.value = false
  }
}

const doRestore = async (b: AdminBackup) => {
  if (!window.confirm(t('cfgConfirmRestore', { name: b.name }))) return
  busy.value = true
  backupsMessage.value = null
  try {
    const res = await restoreAdminBackup(b.name)
    const status = res.reload ? res.reload.status || 0 : 0
    const text = t('cfgRestored', {
      from: res.from || b.name,
      backup: res.backup || '',
      status,
    })
    backupsMessage.value = { kind: status >= 200 && status < 300 ? 'ok' : 'warn', text }
    statusText.value = text
    selectedBackups.value = []
    const [bk] = await Promise.all([getAdminBackups(), loadConfig(), loadFields()])
    backups.value = bk.backups
    keep.value = bk.keep
  } catch (e) {
    const text = (e as Error).message
    backupsMessage.value = { kind: 'error', text }
    statusText.value = text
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
  backupsMessage.value = null
  try {
    const res = await deleteAdminBackups(paths)
    backups.value = res.backups
    selectedBackups.value = selectedBackups.value.filter((p) => !paths.includes(p))
    const text = t('cfgDeletedCount', { count: res.deleted.length })
    statusText.value = text
    if (res.failed && res.failed.length) {
      const failed = res.failed.map((f) => f.path + ': ' + f.error).join(NL)
      error.value = failed
      backupsMessage.value = { kind: 'error', text: failed }
    } else {
      backupsMessage.value = { kind: 'ok', text }
    }
  } catch (e) {
    error.value = (e as Error).message
    backupsMessage.value = { kind: 'error', text: (e as Error).message }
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
  configOutputError.value = false
  try {
    const res = await saveAdminConfig(profileContent.value, true, false)
    const status = res.reload ? res.reload.status || 0 : 0
    configOutput.value = t('cfgWritten', { backup: res.backup || '', status })
    configOutputError.value = status < 200 || status >= 300
    await loadConfig()
    await loadFields()
  } catch (e) {
    configOutput.value = (e as Error).message
    configOutputError.value = true
  } finally {
    configBusy.value = false
  }
}

const onGlobalKeydown = (e: KeyboardEvent) => {
  if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== 's') return
  if (active.value !== 'config') return
  e.preventDefault()
  if (configBusy.value || !configDirty.value) return
  if (configMode.value === 'form') saveConfigFields(false)
  else doSaveConfig(false)
}
const onBeforeUnload = (e: BeforeUnloadEvent) => {
  if (!configDirty.value && !customDirty.value && !dirtyCount.value) return
  e.preventDefault()
  e.returnValue = ''
}
onMounted(() => {
  refreshAll()
  window.addEventListener('keydown', onGlobalKeydown)
  window.addEventListener('beforeunload', onBeforeUnload)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onGlobalKeydown)
  window.removeEventListener('beforeunload', onBeforeUnload)
})
</script>
