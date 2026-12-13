# 快速上手

> 本页译自上游文档站（俄语原文：https://awgm.hoaxisr.ru/quickstart/），内容与上游一致，链接指向俄语原文处已标注。

5 分钟拉起第一条隧道。awg-manager 接受三种方式的配置——任选其一。

## 步骤 1 — 选择 backend 模式

主屏导入区域上方有 NativeWG / Kernel 切换开关。这是两种在路由器上拉起隧道的不同方式。

### NativeWG

隧道创建为 Keenetic 固件的原生接口（内置 WireGuard）。

- 在支持 AmneziaWG 的固件上（AWG 1.5 / 2.0 已内置于 Keenetic OS）——awg-manager 直接使用它们：可改参数、替换配置、做测试
- 在较旧的固件上（无 AWG 1.5 / 2.0）——awg-manager 会「改造」内置 WireGuard，在其上叠加混淆；需注意，由于架构限制，该模式在不支持 AWG 3.x 的固件上不能完全复现 AWG 3.x 的行为，AWG 3.x 更建议用 Kernel 模式。

### Kernel

隧道在 Entware 中通过 Amnezia 内核模块（`amnezia-linux-kernel-module`）创建。

- Keenetic OS 5.x — 使用 opkgtun 中间层，把路由器 Web 界面与 Entware 中的隧道连接起来
- Keenetic OS 4.x — 接口直接在 Entware 中创建，无中间层

### 选哪个

NativeWG 是可用时的首选。隧道与 Keenetic OS 集成：

- 流量图表显示在路由器 Web 界面中
- 可从路由器界面管理隧道（启用、停用）
- Keenetic 内置监控机制可用
- 总体上是与路由器生态的「原生」集成

Kernel 可能提供更高速度，但使用 OpkgTun 中间层与 Entware 衔接（OS 5.x 上）。它用的是 NDMS 与 kernel 接口之间未公开的衔接方式，因此路由器的内置图表和机制看不到它。
如果 Kernel 不可用（模块未安装）——awg-manager 会自动选择 NativeWG。

## 步骤 2 — 导入配置

三种方式任选其一：

### 方式 A — `.conf` 文件

如果服务商给了文件，这是最简单的。

- 拖放——把 `.conf` 文件直接拖到主屏的导入区域
- 或点击「导入文件」，通过对话框选择文件

awg-manager 会解析内容，以文件名创建隧道，并立即显示在仪表盘上。

### 方式 B — `vpn://` 链接（AmneziaVPN）

如果服务商给的是 AmneziaVPN 移动应用的链接。

- 在主屏点击「导入链接」
- 打开创建页面——「链接」标签页已激活
- 把 `vpn://...` 粘贴到文本框，旁边会出现含名称和服务器的预览
- 点击「创建」

### 方式 C — 粘贴 `.conf` 文本

如果剪贴板里有 `.conf` 内容而不是文件。

- 在主屏点击「导入文件」→ 在打开的页面切到「粘贴」标签页
- 粘贴如下形式的文本：

```
[Interface]
PrivateKey = ...
Address = 10.x.x.x/32
Jc = 4
Jmin = 40
Jmax = 70

[Peer]
PublicKey = ...
Endpoint = host:port
AllowedIPs = 0.0.0.0/0
```

- 指定隧道名称，点击「创建」

## 支持的参数

无论哪种导入方式，awg-manager 都能识别：

- 标准 WireGuard 字段（PrivateKey、PublicKey、Endpoint、AllowedIPs、PersistentKeepalive、DNS）
- AmneziaWG 1.0 — `Jc`、`Jmin`、`Jmax`、`S1`–`S4`、`H1`–`H4`
- AmneziaWG 1.5 — `I1`–`I5`（伪装成 QUIC/DTLS/STUN/DNS）
- AmneziaWG 2.0 — 随机化的 `H1`–`H4`（每次握手时生成）
- AmneziaWG 3.0/3.1 — 新参数 `ContentPaddingAddition`、`HeaderProtectionKey`、`DisableCookie`；需注意 S4 必须大于 12，且 MTU 要按所设参数的开销（overhead）相应调整。

## 步骤 3 — 启用隧道

创建的隧道以状态 stopped 的卡片出现在仪表盘上。把开关拨到「开」——awg-manager 会拉起接口。
状态指示灯变绿，状态变为 running。

## 步骤 4 — 检查是否工作

awg-manager 内置「工具」页面（2.15.0 之前叫「诊断」）——打开它并切到「检查」标签页。

系统检查。页面上方是对路由器整体的检查：WAN、NDMS、AmneziaWG 模块。点击「重新检查」可再次运行。

隧道检查。下方是针对所选隧道的三项独立测试：

- 连接检查 — 通过隧道是否有互联网访问
- IP 检查 — 启用隧道时公网 IP 是否变化（默认服务为 2ip，可指定自己的）
- 速度测试 — 用 iperf3 测量通过隧道的速度（默认服务器在莫斯科，可指定任意公网或自建服务器）

如果测试显示流量没有走隧道——查看路由设置：

- DNS 路由 — 只让特定网站走隧道
- 在隧道编辑器中启用「默认路由」（「路由」标签页）——路由器的全部流量都将走它

## 接下来？

- [隧道管理（俄语）](https://awgm.hoaxisr.ru/guide/tunnels/) — 编辑、AWG 高级参数、路由
- DNS 路由（[上游指南，俄语](https://awgm.hoaxisr.ru/guide/)）— 只让特定网站走隧道
- [监控（俄语）](https://awgm.hoaxisr.ru/guide/monitoring/) — 连通性丢失时自动重启
- [问题与解答](faq.md) — 如果隧道连不上或不稳定
