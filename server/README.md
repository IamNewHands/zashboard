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
  -allow-host <router-lan-ip> \
  -keep 5
```

- `-secret` 必填，同时用作浏览器的 `Authorization: Bearer <密码>` 和 mihomo API 的 secret。
- `-allow-host` 是允许跨域访问该 API 的 host（zashboard 跑在 mihomo 的 7788 UI 上）。留空则只允许 localhost。
- `-keep` 是保留的 config 备份份数。

## 接口

- `GET /api/ping`、`GET /api/state`
- `GET/PUT /api/config`、`POST /api/config/validate`、`POST /api/reload`
- `GET/PUT /api/configfields`（表单字段：按行读写 config.yaml 的常用键，只写改动项，保留其余内容与注释）
- `GET/PUT /api/customrules`
- `GET /api/backups`、`POST /api/backups/restore`、`POST /api/backups/delete`（支持 `Paths` 批量）
- `GET /api/rule-test?domain=`、`POST /api/profile/fetch`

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
