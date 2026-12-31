import { activeBackend } from '@/store/setup'

export interface AdminRuleIssue {
  Line: number
  Level: string
  Message: string
  Text: string
}

export interface AdminCustomRule {
  type: string
  payload: string
  policy: string
  noResolve?: boolean
  line?: number
}

export interface AdminConfigField {
  path: string
  group: string
  kind: 'bool' | 'int' | 'string' | 'select' | 'list' | 'map' | 'kv'
  label: string
  options?: string[]
  value: string
}

export interface AdminProviderField {
  path: string
  kind: 'bool' | 'int' | 'string' | 'raw'
  value: string
}

export interface AdminProxyProvider {
  name: string
  line?: number
  fields: AdminProviderField[]
}

export interface AdminProviderChanges {
  Updates: { Name: string; Fields: Record<string, string> }[]
  Add: { Name: string; Fields: Record<string, string> }[]
  Delete: string[]
}

export interface AdminRuleSet {
  name: string
  behavior: string
  format: string
  type: string
  url: string
  path: string
  interval: string
  policy: string
  order?: number
  index?: number
}

export interface AdminPolicyGroup {
  name: string
  type: string
  hidden: boolean
}

export interface AdminBackup {
  name: string
  path?: string
  kind: string
  size: number
  modTime: string
  restorable?: boolean
}

export interface AdminState {
  version: string
  mihomoVersion: string
  api: string
  config: { path: string; exists: boolean; size?: number; modTime?: string }
  groups: AdminPolicyGroup[]
  backups: AdminBackup[]
}

export interface AdminConfigPayload {
  content: string
  path: string
  bytes: number
  modTime?: string
}

export interface AdminRuleTestResult {
  domain: string
  matched: boolean
  total: number
  index?: number
  type?: string
  payload?: string
  proxy?: string
  provider?: string
  rule?: string
  ruleLine?: number
}

export interface AdminReloadResult {
  mode: string
  ok?: boolean
  status?: number
  output?: string
}

export interface AdminWriteResult {
  ok: boolean
  name?: string
  policy?: string
  changed?: boolean
  from?: string
  backup?: string
  validate?: string
  path?: string
  rules?: number
  refresh?: string
  reload?: AdminReloadResult
}

export interface AdminCustomRulesResponse {
  rules: AdminCustomRule[]
  groups: AdminPolicyGroup[]
}

const ADMIN_PORT = '7789'

export const adminOrigin = () => {
  const scheme = window.location.protocol === 'https:' ? 'https:' : 'http:'
  return scheme + '//' + window.location.hostname + ':' + ADMIN_PORT
}

const authHeaders = (json: boolean) => {
  const headers: Record<string, string> = {}
  const password = activeBackend.value ? activeBackend.value.password : ''
  if (password) headers.Authorization = 'Bearer ' + password
  if (json) headers['Content-Type'] = 'application/json'
  return headers
}

const readBody = async (res: Response) => {
  const text = await res.text()
  if (!text) return null
  try {
    return JSON.parse(text)
  } catch {
    return { error: text }
  }
}

const errorOf = (res: Response, data: any) => {
  const raw = data ? data.error || data.output || data.message : ''
  const message = raw ? String(raw) : 'HTTP ' + res.status
  return new Error(message.slice(0, 1200))
}

export const adminGet = async <T>(path: string): Promise<T> => {
  const res = await fetch(adminOrigin() + path, { headers: authHeaders(false) })
  const data = await readBody(res)
  if (!res.ok) throw errorOf(res, data)
  return data as T
}

export const adminSend = async <T>(path: string, method: string, body?: unknown): Promise<T> => {
  const res = await fetch(adminOrigin() + path, {
    method,
    headers: authHeaders(body !== undefined),
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const data = await readBody(res)
  if (!res.ok) throw errorOf(res, data)
  return data as T
}

export const getAdminState = () => adminGet<AdminState>('/api/state')

export const getAdminConfig = () => adminGet<AdminConfigPayload>('/api/config')

export const validateAdminConfig = (content: string) =>
  adminSend<{ ok: boolean; output: string }>('/api/config/validate', 'POST', { Content: content })

export const saveAdminConfig = (content: string, reload: boolean, full: boolean) =>
  adminSend<AdminWriteResult>('/api/config', 'PUT', { Content: content, Reload: reload, Full: full })

export const reloadAdmin = (full: boolean) => adminSend<AdminReloadResult>('/api/reload', 'POST', { Full: full })

export const getAdminConfigFields = () =>
  adminGet<{ fields: AdminConfigField[]; providers?: AdminProxyProvider[]; mixin?: boolean }>(
    '/api/configfields',
  )

export const saveAdminConfigFields = (
  values: Record<string, string>,
  reload: boolean,
  providers?: AdminProviderChanges,
) =>
  adminSend<{
    ok: boolean
    changed: boolean
    backup?: string
    validate?: string
    fields: AdminConfigField[]
    providers?: AdminProxyProvider[]
    mixin?: boolean
    reload?: AdminReloadResult
  }>('/api/configfields', 'PUT', { Values: values, Reload: reload, Providers: providers })

export const getAdminRuleSets = () =>
  adminGet<{ items: AdminRuleSet[]; groups: AdminPolicyGroup[] }>('/api/rulesets')

export const saveAdminRuleSet = (item: AdminRuleSet, reload: boolean) =>
  adminSend<{
    ok: boolean
    changed: boolean
    backup?: string
    validate?: string
    items: AdminRuleSet[]
    reload?: AdminReloadResult
  }>('/api/rulesets', 'PUT', { ...item, Action: 'save', Reload: reload })

export const saveAdminRuleSets = (items: AdminRuleSet[], order: string[], reload: boolean) =>
  adminSend<{
    ok: boolean
    changed: boolean
    backup?: string
    validate?: string
    items: AdminRuleSet[]
    reload?: AdminReloadResult
  }>('/api/rulesets', 'PUT', { Items: items, Order: order, Action: 'save', Reload: reload })

export const deleteAdminRuleSet = (name: string) =>
  adminSend<{ ok: boolean; changed: boolean; items: AdminRuleSet[] }>('/api/rulesets', 'PUT', {
    Name: name,
    Action: 'delete',
    Reload: true,
  })

export const getAdminCustomRules = () => adminGet<AdminCustomRulesResponse>('/api/customrules')

export const getAdminBackups = () => adminGet<{ backups: AdminBackup[]; keep: number }>('/api/backups')

export const restoreAdminBackup = (name: string) =>
  adminSend<AdminWriteResult>('/api/backups/restore', 'POST', { Name: name })

export const deleteAdminBackups = (paths: string[]) =>
  adminSend<{
    ok: boolean
    deleted: string[]
    failed: { path: string; error: string }[]
    backups: AdminBackup[]
  }>('/api/backups/delete', 'POST', { Paths: paths })

export const testAdminRule = (domain: string) =>
  adminGet<AdminRuleTestResult>('/api/rule-test?domain=' + encodeURIComponent(domain))

export const fetchAdminProfile = (url: string) =>
  adminSend<{ ok: boolean; output: string; content: string; bytes: number; note: string }>(
    '/api/profile/fetch',
    'POST',
    { URL: url },
  )

export const saveAdminCustomRules = async (
  rules: { text: string; policy: string; noResolve?: boolean }[],
) => {
  const res = await fetch(adminOrigin() + '/api/customrules', {
    method: 'PUT',
    headers: authHeaders(true),
    body: JSON.stringify({ Rules: rules }),
  })
  const data: any = await readBody(res)
  if (res.status === 422) {
    return {
      ok: false,
      issues: (data && data.issues ? data.issues : []) as AdminRuleIssue[],
      rules: Number((data && data.rules) || 0),
      changed: false,
      reload: undefined as AdminReloadResult | undefined,
    }
  }
  if (!res.ok) throw errorOf(res, data)
  return {
    ok: true,
    issues: (data && data.issues ? data.issues : []) as AdminRuleIssue[],
    rules: Number((data && data.rules) || 0),
    changed: Boolean(data && data.changed),
    reload: (data && data.reload) as AdminReloadResult | undefined,
  }
}
