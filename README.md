# Zashboard

<p align="center">
  <a href="https://github.com/Starfie1d1272/zashboard/releases"><img src="https://img.shields.io/github/package-json/v/Starfie1d1272/zashboard?style=flat-square&label=version&color=007ec6" alt="版本"></a>
  <a href="https://github.com/Starfie1d1272/zashboard/actions/workflows/deploy.yml"><img src="https://img.shields.io/github/actions/workflow/status/Starfie1d1272/zashboard/deploy.yml?style=flat-square&label=build" alt="构建状态"></a>
  <img src="https://img.shields.io/badge/Mihomo-Stable%20%7C%20Smart-7c3aed?style=flat-square" alt="支持 Mihomo Stable 与 Smart">
  <img src="https://img.shields.io/badge/%E9%83%A8%E7%BD%B2-%E7%BA%AF%E9%9D%99%E6%80%81-0d9488?style=flat-square" alt="纯静态部署">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-1a7f37?style=flat-square" alt="MIT 许可证"></a>
  <a href="https://github.com/Starfie1d1272/mihomo-native"><img src="https://img.shields.io/badge/%E6%90%AD%E9%85%8D-Mihomo%20Native-ea580c?style=flat-square" alt="搭配 Mihomo Native 使用"></a>
</p>

[English](README.en.md) · [部署与更新](docs/deployment.md) · [连接参数](docs/configuration.md) · [开发指南](docs/development.md)

Zashboard 是一个适用于 [Mihomo](https://github.com/MetaCubeX/mihomo) 和 [Mihomo Smart](https://github.com/vernesong/mihomo) 的轻量控制面板。由内核直接托管静态文件，在电脑或手机浏览器中就能切换节点、查看连接、排查分流问题。

日常用于 [Mihomo Native](https://github.com/Starfie1d1272/mihomo-native)（桌面/网关）与 [Cexing](https://github.com/Starfie1d1272/Cexing)（HarmonyOS）。

<p align="center">
  <img src="readme/overview-zh.webp" width="100%" alt="独立概览页中的实时流量与 3D 地球">
</p>
<p align="center">
  <img src="readme/proxies-zh.webp" width="77%" alt="桌面端代理组与节点选择">
  <img src="readme/mobile-zh.webp" width="21.3%" alt="移动端深色模式">
</p>

<sub>截图使用演示数据。</sub>

## 快速开始

从 [Releases](https://github.com/Starfie1d1272/zashboard/releases) 下载 `dist.zip`（内置字体）或 `dist-no-fonts.zip`（使用本机字体），或按[开发指南](docs/development.md)从源码构建。开发版可从 [Actions](https://github.com/Starfie1d1272/zashboard/actions/workflows/deploy.yml) 最近一次成功构建中下载 `dashboard` 产物。

将 `dist/` 中的文件放入 Mihomo 配置目录下的 `ui/`，确认路径为 `ui/index.html`。在已有配置中设置以下两项，保留原有的控制器地址和密钥。

```yaml
external-controller: 127.0.0.1:9090
external-ui: ui
```

重载配置后打开 [本地面板](http://127.0.0.1:9090/ui/)。首次访问会尝试连接同源内核，启用认证时按提示输入密钥。

默认启用独立概览页和面板自动升级。内核只检查更新，保留手动升级。迁移前请核对 [面板下载地址](docs/deployment.md#配置面板下载地址)。

## 使用技巧

- **代理**　右键点击节点或代理组测速。代理组按 `GLOBAL` 中的顺序排列，Smart 组支持按权重排序。
- **连接**　拖动表格查看各列，右键复制单元格内容。可按来源、目标或规则筛选连接。
- **概览**　查看实时流量、连接拓扑与 3D 地球，按需调整卡片顺序和可见性。
- **外观**　切换主题、字体和布局。支持 PWA，可在支持的浏览器中添加到主屏幕。

## 本 Fork 的改动（相对 Starfie1d1272/zashboard）

本仓库在 [Starfie1d1272/zashboard](https://github.com/Starfie1d1272/zashboard) 基础上，增加了自用的「配置」页与配套 Go 后端，方便在路由器上直接改规则、改配置、管理备份。原有页面（代理、连接、规则、日志、设置等）未改动。

### 新增前端页面 `#/config`

- `src/views/ConfigPage.vue`：四个标签页
  - **规则**：规则命中测试（经 mixed-port 实测，读回内核真正命中的规则与策略链，规则集/.mrs 也生效）；规则集（rule-providers）列表，按实际匹配顺序排列，可 ↑↓ 调整顺序（写回 rules 里 RULE-SET 行顺序）、改 URL/间隔/策略组、新增、删除（自动维护对应的 RULE-SET 规则行）；自定义规则列表（支持 AND/OR/NOT 组合规则）（每行 = 类型下拉 + 域名/网址输入 + 策略组下拉 + 删除）。类型含 DOMAIN-SUFFIX、DOMAIN、DOMAIN-KEYWORD、DOMAIN-REGEX、IP-CIDR、IP-CIDR6、GEOIP、GEOSITE；粘贴完整 URL 会自动去掉协议、端口和路径。保存时校验 → 备份 → 原子写 → 热加载。
  - **配置文件**：默认「表单」模式，把 config.yaml 常用段（基础、TUN、DNS（含 nameserver-policy 分流、proxy-server-nameserver）、NTP、Profile、Sniffer、Experimental）做成可视化控件，固定选项为下拉框、布尔为开关、列表每行一项；只写改动的键，保留其余内容与注释；也可切到「原始 YAML」直接编辑。两种模式都支持校验、热加载、保存并热加载、保存并重启。
  - **备份**：列出配置备份、旧版程序、旧版界面、原版界面、规则文件备份；支持回滚（仅配置备份）、单条删除、勾选批量删除；时间按上海时区显示。
  - **订阅**：拉取订阅 URL，校验并预览后再覆盖写入。
- `src/api/admin.ts`：调用同机 7789 端口的 admin API 客户端。
- `src/router/index.ts`、`src/constant/index.ts`：新增 `config` 路由与侧栏图标。
- `src/i18n/{zh,zh-tw,en,ru}.ts`：新增 `cfg*` 文案（四种语言）。

### 新增 Go 后端 `server/`

- 仅用标准库，默认监听 7789 端口，详见 [server/README.md](server/README.md)。
- 自定义规则保存在 config.yaml 的 `rules:` 顶部，由 `# zadmin:custom-start` / `# zadmin:custom-end` 包住，每行 `- TYPE,PAYLOAD,POLICY`。
- 接口：`GET /api/ping`、`GET /api/state`、`GET/PUT /api/config`、`POST /api/config/validate`、`POST /api/reload`、`GET/PUT /api/configfields`、`GET/PUT /api/customrules`、`GET /api/backups`、`POST /api/backups/restore`、`POST /api/backups/delete`（支持 `Paths` 批量）、`GET /api/rule-test?domain=`、`POST /api/profile/fetch`。
- 写配置前统一做 `mihomo -t` 校验、备份、原子替换；`-secret` 必填，不内置任何密码或内网地址。
- 备份/热加载/重启行为见 [server/README.md](server/README.md)。

### 与原项目的差异清单

| 文件 | 改动 |
| --- | --- |
| `src/views/ConfigPage.vue` | 新增（配置页） |
| `src/api/admin.ts` | 新增（admin API 客户端） |
| `src/router/index.ts` | 新增 `config` 路由 |
| `src/constant/index.ts` | 新增 `config` 路由名与图标 |
| `src/i18n/zh.ts`、`zh-tw.ts`、`en.ts`、`ru.ts` | 各新增 70+ 条 `cfg*` 文案 |
| `server/` | 新增 Go 后端（main.go、go.mod、README.md） |
| `.gitignore` | 忽略 `server/bin/` |

### 部署在 Nikki 上（可选）

路由器换用 [Nikki](https://github.com/nikkinikki-org/OpenWrt-nikki) 接管内核时，把 `/etc/nikki/profiles/config.yaml` 当作 profile，admin 服务加 `-config /etc/nikki/profiles/config.yaml -mihomo /usr/bin/mihomo -reload-cmd '/etc/init.d/nikki reload' -restart-cmd '/etc/init.d/nikki restart'`；Nikki 的 UCI mixin 会覆盖 `tun.*`、`dns.*`、端口、`log-level`、`mode`、`external-*`，配置页表单会显示黄色提示，其余键仍由本仓库后端写入 profile。

## 项目来源与维护范围

本仓库基于已归档的 [Zephyruso/zashboard](https://github.com/Zephyruso/zashboard)（2026 年 11 月归档），现独立维护并发布，沿用原项目名称与设计。感谢 Zephyruso 和所有贡献者。

- 仅支持 [Mihomo](https://github.com/MetaCubeX/mihomo) 与 [Mihomo Smart](https://github.com/vernesong/mihomo)，不再包含 sing-box、dae 等后端。
- 从原版或其他面板迁移前，请按[部署与更新](docs/deployment.md#配置面板下载地址)切换面板下载地址。
- 同时发布与原版同构的 `dist-cdn-fonts.zip` 和 `gh-pages-cdn-fonts` 分支，供已接入原版的插件和面板聚合项目迁移使用。
- 反馈与建议请提交到[本仓库 Issues](https://github.com/Starfie1d1272/zashboard/issues)，归档的原仓库不再接受问题。

[MIT 许可证](LICENSE) · [更新记录](CHANGELOG.md)
