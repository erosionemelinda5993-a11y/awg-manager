# AWG Manager 中文版

> [Русский](README.ru.md) · [English](README.en.md)

> 在 Keenetic 路由器上通过网页界面管理 AmneziaWG VPN 隧道的工具。
> 测试模式下已支持 Sing-box（vless tcp、hysteria、trojan 等）。

> **声明：** AWG Manager 是独立的开源项目，与 [Amnezia.org](https://amnezia.org) 和 Sing-box 的 [SagerNet](https://github.com/SagerNet/sing-box) 无隶属关系，也不是它们的官方产品。本程序处于长期 BETA 阶段。
>
> 本仓库是上游 [hoaxisr/awg-manager](https://github.com/hoaxisr/awg-manager) 的中文 fork：界面新增简体中文并设为默认语言（俄语/英语仍可在设置中切换），安装与面板内更新改指向本 fork 的 GitHub Release，不再从上游软件源拉取俄语原版。基于上游 develop 分支 `beede13`（VERSION 2.22.0）。

![awgm-showcase](scripts/dev/awgm-showcase.webp)

---

## 功能

- 通过浏览器管理 AmneziaWG / Sing-box 隧道
- 添加、删除和监控对端（peer）
- 实时显示的测速
- 1 小时 / 3 小时 / 24 小时流量图表
- 在路由器上创建 AWG 服务器
- 通过隧道做 DNS 路由，支持 NDMS 系统 WireGuard 接口和 Sing-box 规则系统
- 实时查看连接状态
- 兼容带 Entware（OPKG）的 Keenetic 路由器

---

## 要求

- 支持 Entware 的 Keenetic 路由器，已安装 WireGuard 组件

---

## 安装（中文版）

中文版从本 fork 的 GitHub Release 下载 ipk 安装，需要 curl（GitHub 走 HTTPS，固件自带的 busybox wget 可能不支持）：

```sh
opkg update && opkg install curl
curl -sL https://raw.githubusercontent.com/erosionemelinda5993-a11y/awg-manager/develop/scripts/install.sh | sh
```

脚本会自动检测架构、下载对应 ipk 并安装；重复运行即更新到最新发布版。如果路由器上留有上游软件源配置 `/opt/etc/opkg/awg_manager.conf`（指向 repo.hoaxisr.ru），脚本会将其停用并改名为 `awg_manager.conf.upstream-disabled`——该软件源提供俄语原版，`opkg upgrade` 会覆盖中文版。

> **不要**用上游的一键命令 `wget -qO- http://repo.hoaxisr.ru/install.sh | sh` 安装，那装到的是俄语原版。面板内的「检查更新」同样已改指本 fork 的 Release，不会把中文版更新回俄语版。firc、sing-box、规则集等与语言无关的组件仍由面板从上游仓库下载，属正常现象。

安装后，网页界面在路由器地址的 2222 端口（默认）。

手动安装：到 [Releases](https://github.com/erosionemelinda5993-a11y/awg-manager/releases) 下载对应架构的 `awg-manager_*_<架构>-kn.ipk`，执行 `opkg install <文件>`。

---

## 卸载

```sh
opkg remove --force-removal-of-dependent-packages awg-manager
rm -rf /opt/etc/awg-manager /opt/etc/awg-manager.pre-restore-*
```

`--force-removal-of-dependent-packages` 会连同依赖它的软件包（卫星包 `awgmautolist`）一起删除；不加这个参数时，如果卫星包已安装，opkg 会拒绝卸载。

`awg-manager.pre-restore-*` 是 2.19.10 之前版本从备份恢复时留下的数据目录副本。

---

## MCP 服务器（供 AI 智能体访问）

awg-manager 可以通过 MCP 协议把自己的功能提供给 AI 智能体（Claude Code、Cursor、Claude Desktop）。

1. 设置 →「MCP 服务器」→ 启用。
2. 「创建密钥」——密钥只显示一次；同一处有现成的客户端配置片段。
3. 连接：`claude mcp add --transport http awg-manager http://<路由器>:2222/mcp --header "Authorization: Bearer <密钥>"`。
   经 KeenDNS：`https://<域名>/mcp`。

只能凭密钥访问（即使网页界面未开启授权）。可用功能包括查看状态、日志、隧道和路由，以及安全范围内的修改（启动/停止隧道、DNS/静态/客户端路由、sing-box 等），详细清单见上游俄语 README。发放密钥前请注意：

- **密钥是该端点对外的唯一保护。** 尝试次数限制只对局域网客户端生效：经 KeenDNS 反向代理时，所有远程客户端都来自代理自身地址（127.0.0.1），按 IP 计数在那里起不到保护作用，反而会让任何远程客户端用几个错误密钥锁死其他人。因此 loopback 请求不做次数限制，对外防爆破靠密钥长度（256 位）：请把密钥当密码保管，不再需要时立即吊销。
- **密钥能访问 VPN 私钥。** `export_tunnel_config` 工具会完整导出隧道配置，包括 `PrivateKey`。也就是说，任何拿到 MCP 密钥的人（以及你把密钥交给的智能体）都能导出路由器上所有隧道的私钥。只把密钥发给与路由器本身同等可信的客户端。

---

## 文档

- 本仓库内中文文档：[安装](docs/install.md) · [快速上手](docs/quickstart.md) · [常见问题](docs/faq.md) · [故障排查](docs/troubleshooting.md)
- 上游完整文档站（俄语原文）：https://awgm.hoaxisr.ru/install/

---

## 关于项目

AWG Manager 是在路由器上直接管理 AmneziaWG / Sing-box 隧道的独立工具，无需命令行。

本项目**与 Amnezia.org 无隶属关系**，不由 Amnezia 团队开发或维护，AmneziaWG 仅用作传输协议。
本项目**与 SagerNet 无隶属关系**，不由 SagerNet 团队开发或维护，Sing-box 仅用作传输协议。

中文版基于上游 develop 分支汉化，界面语言包为 `frontend/messages/zh-CN.json` 与 `frontend/src/lib/firc-ui/locales/zh.json`。后端日志、MCP 工具说明和代码注释仍为俄语，CHANGELOG 历史条目保留俄语原文（中文版条目在文件顶部）。

---

## 社区

上游 Telegram：[@awgmanager](https://t.me/awgmanager)（俄语）

---

## 支持上游作者

以下为上游作者的捐赠方式，与中文 fork 无关：

**USDT / ETH：** `0x7eae43b82157f2e4ea233eddf5d9ce19a1064f04`

**USDT / Tron：** `TDisGwxj2AopFzT2VQ9JwY6QDyjChUP5EA`

**Boosty：** https://boosty.to/awgm_hoaxisr/donate

**ЮMoney：** https://yoomoney.ru/fundraise/1GF36UHR07L.260312

**任意金额：** https://yoomoney.ru/to/4100119477098112/0

---

## 相关链接

- 安装和管理 AmneziaWG 服务器：https://github.com/bivlked/amneziawg-installer
- 另一个 AmneziaWG 服务器管理方案：https://github.com/pumbaX/awg-multi-script
- AmneziaWG 服务器 Docker 镜像：https://github.com/AYastrebov/docker-amneziawg
- 上游项目文档（俄语）：https://awgm.hoaxisr.ru/install/
