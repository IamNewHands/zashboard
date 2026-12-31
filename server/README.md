# zashboard-admin server

给 zashboard 的「配置」页（`#/config`）提供本地文件 / 规则编辑 API 的轻量 Go 后端（仅标准库），
和 mihomo 跑在同一台机器上，默认只监听 7789 端口。

## 构建

```sh
cd server
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o bin/server-linux-arm64 .
```

## 运行参数

```sh
./zadmin-server \
  -listen <router-lan-ip>:7789 \
  -clash-dir /opt/clash \
  -mihomo /opt/clash/mihomo \
  -secret <your-admin-password> \
  -api http://127.0.0.1:7788 \
  -allow-host <router-lan-ip>,<tailscale-ip>,<magicdns-name> \
  -keep 5
```

- `-secret` 必填，同时用作浏览器的 `Authorization: Bearer <密码>` 和 mihomo API 的 secret。
- `-allow-host` 是允许跨域访问该 API 的 host（zashboard 跑在 mihomo 的 7788 UI 上），逗号分隔可填多个，按浏览器地址栏实际访问的 host 逐个列出（LAN IP、Tailscale IP、MagicDNS 名各算一个）。留空则只允许 localhost。
- `-keep` 是保留的 config 备份份数。
- `-config` 指定要编辑的配置文件，默认是 `<clash-dir>/config.yaml`。跑在 Nikki 上时指向 `/etc/nikki/profiles/config.yaml`。
- `-reload-cmd` / `-restart-cmd` 用外部命令代替内置的 mihomo API 热加载 / 重启。跑在 Nikki 上时用 `/etc/init.d/nikki reload` 与 `/etc/init.d/nikki restart`，这样每次写入都会重新套用 Nikki 的 mixin 再起内核。

### 跑在 Nikki 上（OpenWrt）

```sh
# Nikki 的 profile 就是我们的 config.yaml
/opt/clash/zadmin-server \
  -listen <router-lan-ip>:7789 \
  -clash-dir /opt/clash \
  -config /etc/nikki/profiles/config.yaml \
  -mihomo /usr/bin/mihomo \
  -secret <your-admin-password> \
  -api http://127.0.0.1:7788 \
  -allow-host <router-lan-ip> \
  -keep 5 \
  -reload-cmd '/etc/init.d/nikki reload' \
  -restart-cmd '/etc/init.d/nikki restart'
```

Nikki 会用 UCI 的 mixin 覆盖 `tun.*`、`dns.*`、端口、`log-level`、`mode`、`external-*` 等键，这些请在 LuCI 的 Nikki 页面改；配置页表单里会有黄色提示。

## 接口

- `GET /api/ping`、`GET /api/state`
- `GET/PUT /api/config`、`POST /api/config/validate`、`POST /api/reload`
- `GET/PUT /api/configfields`（表单字段：按行读写 config.yaml 的常用键，只写改动项，保留其余内容与注释）。字段类型有 bool / int / string / select / list / map，其中 map（如 `dns.nameserver-policy`）用每行一条 `匹配 = 服务器1, 服务器2` 的文本表示，kv（如 `hosts`）用每行一条 `域名 = IP 或域名` 表示。字段覆盖基础/TUN（含 `tun.route-exclude-address`）/DNS（含 `respect-rules`、`use-hosts`、`direct-nameserver`、`fallback`、`fake-ip-ttl`、`cache-algorithm`）/NTP/Profile/Sniffer（含 `force-dns-mapping`、`parse-pure-ip`、`override-destination`）/Experimental 与 `proxy-providers`；`proxy-groups`、`proxies`、`rules` 及 `sniffer.sniff` 这类嵌套协议映射保留在 YAML 或对应页签维护
  - GET 还会返回 `providers`：`config.yaml` 中 `proxy-providers` 的每个订阅及其全部标量字段（`name`、`fields: [{path, kind, value}]`，嵌套键用点路径如 `health-check.interval`、`override.additional-prefix`），按当前文件实际结构动态解析，不依赖固定模板或缩进。
  - PUT 额外支持 `Providers: {Updates: [{Name, Fields}], Add: [{Name, Fields}], Delete: [Name...]}`：与 `Values` 一起在同一次校验、备份、写入、热加载中提交；已有订阅只改写变动的字段（保留行内注释与其余内容），新增订阅以标准块追加到 `proxy-providers:` 末尾，删除仍被 `proxy-groups` 的 `use` 引用的订阅会被拒绝（400）。`kind` 为 `bool/int/string/raw`，非法 URL、间隔、类型或名称会返回 400 且不写配置。
- `GET/PUT /api/rulesets`：列出 / 新增 / 修改 / 删除 `rule-providers` 规则集（name、behavior、format、url、interval、path）以及它在 `rules:` 里的 `RULE-SET` 行（策略组）；新增的规则行插在自定义规则块之后。`Items` 数组可一次保存多条（只写一次配置）；`Order`（规则集名数组）重排 `rules:` 里各 `RULE-SET` 行的顺序（匹配优先级）；GET 返回的每项带 `order`（规则集序号，0 表示没有 RULE-SET 行）与 `index`（在 rules 里的行号）；`policy` 留空表示该规则集没有 RULE-SET 行（如被 `dns.fake-ip-filter` 引用的 fakeip-filter），此时不会新建规则行
- `GET/PUT /api/customrules`
- `GET /api/backups`、`POST /api/backups/restore`、`POST /api/backups/delete`（支持 `Paths` 批量）
- `GET /api/rule-test?domain=`：向 mixed-port 发一个 CONNECT 探测，再从 mihomo `/connections` 读回内核实际命中的规则（含 rule-set/.mrs、GEOIP、IP 规则）与策略链；探测不到时退回本地域名规则静态匹配并标记 `probe:false`
- `POST /api/profile/fetch`

## OpenWrt 启动脚本（/etc/init.d/clash-admin）

```sh
#!/bin/sh /etc/rc.common
START=96
STOP=11
USE_PROCD=1
start_service() {
    procd_open_instance
    procd_set_param command /opt/clash/zadmin-server -listen <router-lan-ip>:7789 -clash-dir /opt/clash -mihomo /opt/clash/mihomo -secret <your-admin-password> -api http://127.0.0.1:7788 -allow-host <router-lan-ip> -keep 5
    procd_set_param respawn 3600 5 0
    procd_set_param stdout 1
    procd_set_param stderr 1
    procd_close_instance
}
```

## 自定义规则存储

`config.yaml` 的 `rules:` 顶部由 `# zadmin:custom-start` / `# zadmin:custom-end` 包住，
每行一条 `- TYPE,PAYLOAD,POLICY`（如 `- DOMAIN-SUFFIX,example.com,国外流量`）。

## 前端

仓库根目录 `pnpm build`，把 `dist/` 部署到 mihomo 的 WebUI 目录（`<clash-dir>/WebUI/zashboard`），入口 `#/config`。
