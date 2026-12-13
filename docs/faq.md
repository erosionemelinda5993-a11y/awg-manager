# 问题与解答

> 本页译自上游文档站（俄语原文：https://awgm.hoaxisr.ru/faq/），内容与上游一致，链接指向俄语原文处已标注。

常见问题和典型故障，按主题分组。功能说明见[使用指南（俄语）](https://awgm.hoaxisr.ru/guide/)。如果这里没找到你的问题——运行「检查」并查看「日志」。

## 安装与界面访问

### 进入界面时 Connection refused

- 服务还没拉起——等 10–20 秒
- 检查服务是否在运行：`/opt/etc/init.d/S99awg-manager status`
- 查看服务监听的端口和接口：`cat /opt/etc/awg-manager/settings.json`，看 `port` 和 `interface` 字段

### 不记得 awg-manager 在哪个端口

通过 SSH 登录路由器：

```
cat /opt/etc/awg-manager/settings.json
```

看 JSON 中的 `port` 字段，默认 `2222`。

### 授权错误

默认界面无需授权即可打开。如果你在「设置」中启用了授权：

- 使用 Keenetic 管理员凭据——与登录路由器 Web 界面相同；
- 如果登不上——先确认能直接登录路由器 Web 界面；
- 同一 IP 失败 5 次后，登录锁定 30 秒。

### 忘了 Keenetic 管理员密码

它同时用于登录 awg-manager。如果还有 SSH 访问：

```
ndmc -c user admin password plain НОВЫЙ_ПАРОЛЬ
ndmc -c system configuration save
```

太简单的密码 Keenetic 会拒绝。

### 内置终端打不开

awg-manager 的终端通过 ttyd 工作，而不是 SSH：

- 如果 ttyd 未安装，页面会提示安装——需要能访问 Entware 软件源；
- 同时只能开一个会话：关闭其他标签页或浏览器中的终端后重试。

### 如何删除在「其他连接」中看不到的 OpkgTun 接口

打开路由器 Web 配置器，点击「齿轮」图标（命令行）。输入 `no interface OpkgTun`，按 `TAB`，选择目标接口并按 `Enter`。
要弄清 `OpkgTun` 对应哪个连接，在同一处执行 `show interface OpkgTun`，按 `TAB` 选择接口——回复中会有该连接的信息和描述。

## 隧道

### AWG 1.0 / 1.5 / 2.0 / 3.0 / 3.1 的区别

- AWG 1.0 — 基础混淆：junk 包 + padding + 头部（`Jc`、`Jmin`、`Jmax`、`S1`–`S4`、`H1`–`H4`）
- AWG 1.5 — 通过 signature 包增加对 QUIC/DTLS/STUN/DNS 的伪装（`I1`–`I5`）
- AWG 2.0 — 随机化头部（`H1`–`H4` 以范围形式给出，每次握手时生成）
- AWG 3.0 — 整体加密 WireGuard 头部（`HeaderProtectionKey`），增加载荷 padding，并把协议基础时序改为范围形式，使连接不因节奏暴露自己。可在 awg-manager 中设置——见上游指南 AmneziaWG 3.0（俄语）
- AWG 3.1 — 两个附加参数（`disable_cokkie`、`randomtrailers`）：前者让服务器对它工作端口上的请求完全不回应，后者给每个包添加随机字节，使其更难按模式识别。见上游指南 Amnezia 3.1（俄语）

协议版本之间没有向后兼容：AWG 1.0 客户端连不上 AWG 2.0 服务器，AWG 1.0/2.0 客户端连不上 AWG 3.0 服务器。

### 状态 `broken`（「已损坏」）

隧道已拉起，但 awg-manager 发现问题（进程崩溃、连接未建立等）。指示灯为橙色，卡片标注为 `已损坏`。

- 日志 — 工具 → 日志，按隧道名搜索
- 检查 — 工具 → 检查，该隧道的检查组：尤其是「握手新鲜」和「经隧道的连通性」
- 配置 — 卡片上的「编辑」：密钥、endpoint、混淆参数

### 隧道已启动，但流量不走

- 卡片上的「测试」按钮 → 附加检查 → IP 检查。如果 IP 没变——流量没有走隧道
- 混淆参数（编辑器的「混淆」标签页）：`S1–S4` 和 `H1–H4` 必须与服务器一致，否则包发得出去但被服务器丢弃
- AllowedIPs — 如果不是 `0.0.0.0/0`，确认所需子网都已列出
- 设备使用自己的 DNS — 浏览器开启 DoH/DoT 时 DNS 规则不会生效（见上游指南 DNS 路由条件，俄语）

### 连接几分钟后断开

NAT 服务商的典型现象。解决办法是周期性 keepalive：

- 在 Keepalive 字段（编辑器 → 「基本」标签页 → 「服务器」部分）设为 `25` 秒；
- 如果没用，启用「监控」——连通性下降时隧道会自动重启。

### 「kernel 模式下无法修改已启动隧道的地址」

编辑器中的提示。先停止隧道（卡片上的开关），做修改，再重新启动。

### 隧道卡片上「ping」值很高

多半那不是 ping。默认卡片上显示的是通过隧道的 HTTP 请求时间（HTTP 204 方法）——它更接近上网时的真实延迟，明显大于 ICMP。方法可在数值旁的齿轮处更改——例如改为 Ping IP（见上游指南连通性检查，俄语）。

## 服务器

### 客户端连不上路由器上的服务器

- 外部地址。路由器必须有公网 IP 或指向它的域名（例如直连的 KeenDNS）。在服务商 NAT 后面无法从外部连入。
- 配置中的 Endpoint — 检查客户端 `.conf` 中地址和端口是否正确（它从哪里来）。如果路由器在另一台路由器后面——转发服务器的 UDP 端口。
- 混淆。如果服务器启用了 ASC 参数，客户端必须使用兼容应用——例如 AmneziaWG、WG Tunnel 或其他支持 AmneziaWG 的应用——而不是普通 WireGuard。
- 配置过期。地址、端口、Endpoint、ASC 参数、AllowedIPs 或 signature 变更后，客户端需要新配置——重新下载。

### 客户端已连接，但没有互联网或访问不了家庭网络

- 互联网 — 检查 NAT 模式：无 NAT 模式下没有互联网出口。如果启用了经 sing-box 的路由，互联网取决于 sing-box 是否在运行。
- 家庭网络 — 受管服务器需要在「LAN 访问」中选择网段。

## 路由

### DNS 规则不生效

按顺序检查：

- 设备在「默认策略」中 — 路由器 Web 界面 → 连接优先级。如果设备在其他策略中，DNS 路由对它不生效（适用于 Keenetic OS 5.1 及更早）
- 设备上指定的 DNS 是路由器——不是 `8.8.8.8`、不是 `1.1.1.1`、不是浏览器 DoH/DoT。可以在「检查」中验证：「经客户端 DNS 解析」
- 隧道已启动 — 如果隧道处于 `stopped` 或 `broken`，NDMS 无法应用路由
- 规则已启用（规则卡片上的开关）
- Keenetic OS 5.x — OS 4.x 没有 NDMS 标签页，请用按 IP 路由

详情见上游指南「DNS 路由 — 必要条件」（俄语）。

### 资源打不开，尽管它的所有域名都已加入路由

不是所有服务只靠域名工作：很多客户端直接访问预先已知的 IP 地址。把服务从现成列表（预设）中添加——里面也有 IP 范围。流量实际去了哪里，「连接」标签页会显示。

### 更新 awg-manager 后 NDMS 路由不工作

awg-manager 本身不路由流量——它配置相应的路由系统。从你所用路由引擎的日志查起。
不要使用路由器厂商提供的路由系统（NDMS 路由）——它不是稳定的方案。替代方案见上游指南「如何选择路由」（俄语）。

### 俄罗斯服务不工作（nalog.ru、智能家居等）

一些面向俄罗斯用户的服务（税务局个人账户等）在路由器使用境外 DNS（Google `8.8.8.8`、Cloudflare `1.1.1.1` 等）时会失效：这些服务按 DNS 解析器所在国家返回 IP。
解决办法是为问题域名使用无地理检查的 DNS（Yandex `77.88.8.8`、NextDNS 等）。
通过 Keenetic Web 界面：互联网过滤器 → 为具体域名指定 `Yandex.DNS`。
或通过路由器 CLI（`http://my.keenetic.net/a`）：

```
ip name-server 77.88.8.8 lkfl2.nalog.ru
system configuration save
```

通过 Entware（SSH）：

```
ndmc -c ip name-server 77.88.8.8 lkfl2.nalog.ru
ndmc -c system configuration save
```

（把域名换成你需要的。）

### 「设备 VPN」不生效

- 静态 IP — 设备必须在路由器的 DHCP 预留中分配静态 IP。规则绑定 IP；地址一变它就失去目标
- 隧道已启动 — 如果隧道挂了且 fallback 选的是「阻止」（Kill Switch），设备流量会被阻止（这是预期行为）

### 如何让路由器自身的全部流量走隧道？

现成脚本和解析见上游指南「路由器自身流量经隧道」（俄语）。

## Sing-box

### Sing-box 不工作

- 检查已安装 Netfilter 组件（见上游指南 Sing-box Router → sing-box 引擎，俄语）
- 检查 Sing-box Router 引擎已启用（sing-box 引擎面板）
- 配置做任何修改后点击「应用」——否则规则不激活
- 自 2.16.0 起，崩溃的 sing-box 进程会自动重启；引擎面板显示「10 分钟内崩溃次数」和上次崩溃原因（例如内存不足）。如果计数在涨——看原因和日志，而不只是点「重启」

### 设置后 Sing-box 无法启动

看启动日志——有两处：

- 引擎磁贴 — 启动失败时显示阻止进程启动的 FATAL 级别错误；
- sing-box 日志 — 「引擎日志」标签页（TProxy）或「日志」（FakeIP）。

最常见的错误在 remote 规则集 `rule_set` 上——访问不到它们。为规则集选择「下载经由」设置——能访问该资源的接口。

### 带目录规则集的规则不生效

2.16.0 之前，目录规则集从 `raw.githubusercontent.com` 下载，而它被部分俄罗斯服务商封锁：sing-box 悄无声息地拿不到 remote 规则集，带它的路由/DNS 规则就不工作。自 2.16.0 起目录规则集通过镜像 `repo.hoaxisr.ru/rulesets` 分发；现有安装在启动时自动迁移到镜像——更新 awg-manager 即可。对于手动按 GitHub URL 添加的规则集，「下载经由」参数（经隧道下载规则集）依然有帮助。

### 无法用 VLESS Reality 连接自己的服务器

自 3X-UI 3.5.0 和 Xray 26.7.11 起，它们强制拒绝使用 sing-box/mihomo 的客户端。解决办法是在入站（inbound）设置中指定客户端最低版本 1.8.1 或 1.0.0：3X-UI 面板对应入站的 Security 标签页中的 `minClientVersion` 参数。
sing-box 1.14.0-awgm.16 及更高版本不再需要 3X-UI 中的这一设置。

### 我用 UPX 压缩过的 sing-box，awg-manager 提议更新它

awg-manager 目前不支持替换 sing-box 二进制文件：UPX 压缩过的二进制无法更新。计划添加支持。

## 监控

### 固件需要 ping-check 组件吗？

只有 NativeWG 隧道需要——它们的监控由 Keenetic 本身做，它需要这个组件。Kernel 隧道使用 awg-manager 自己的机制，无需它也能工作。
如果组件缺失，「工具 → 监控」标签页会出现警告「未安装 pingcheck 组件」。安装：路由器 Web 界面 → 管理 → 常规设置 → 更改组件集 → ping-check。

### NativeWG 隧道在失去连接后没有重启

- 在路由器日志中找对应 WireGuard 连接的「giving up」一行
- 这是路由器固件的标准行为，awg-manager 侧无法修复。特别是当 endpoint 以域名给出时，内置 ping-check 可能悄无声息地「拉不起」隧道
- 替代方案：使用 Kernel 类型隧道

### 隧道不断重启

- 故障阈值太严——调大「最大故障数 / 错误阈值」，让短暂波动不触发重启
- 经被封锁目标检查 — 如果 `ICMP 8.8.8.8` 被 VPN 服务器封锁，换一个目标或方法（例如 `TLS 1.1.1.1:443`）
- 隧道本身不稳定——看日志和检查，修复根本原因

另见上游指南「监控」（俄语）。

## 路由器维护

### 格式化 Entware 存储设备

当 Entware 装不上、存储设备显示「被占用」或需要从零开始时用得上。
存储设备上的所有数据将被清除。如果上面已有可用的 Entware——先做备份。

下面的方法只适用于路由器内置存储（`storage:`）。USB U 盘请在电脑上格式化为 ext4。

- 打开路由器 WebCLI：`http://192.168.1.1/a`
- 断开所有活跃的 Telnet/SSH 会话——否则存储设备仍被占用
- 逐条执行命令：

```
opkg no disk
no system mount storage:
erase storage:
system mount storage:
```

之后重新安装 Entware——见[安装](install.md)。

### Entware 备份

格式化、更换存储设备或做有风险的实验之前很有用：把整个 `/opt` 保存为一个压缩包。
通过 FlashKeen（推荐）：

```
opkg update || true; opkg install curl || true; curl -fsSL https://raw.githubusercontent.com/miha75vu-bit/Flashkeen/main/install.sh | sh
```

通过 tar：

```
opkg install tar
tar --exclude='backup-*.tar.gz' --exclude=var/run -czvf /opt/backup-$(date -I).tar.gz -C /opt .
```

恢复：把压缩包放进存储设备的 `install` 文件夹，在 OPKG 部分选择该介质，等待解包完成。
与 Entware 分开，awg-manager 本身的设置可通过 API 导出——见上游指南「定时备份」（俄语）。带密钥的 WireGuard 服务器也可以从界面保存——「服务器备份」。

### `/opt` 空间用完了

Entware 可执行文件可用 UPX 压缩：

```
opkg install upx
find /opt/bin /opt/sbin /opt/usr/bin /opt/libexec -type f -executable -exec upx --lzma --best {} +
```

压缩过的二进制每次启动时解压到内存——启动稍慢，RAM 占用稍高。软件包更新后文件会被未压缩版本替换，需要重跑。批量压缩前先备份 Entware。压缩过的 sing-box awg-manager 无法更新——见上文。

## 日志、API 与反馈

### 如何查看 awg-manager 日志？

工具 → 日志。「复制」按钮把过滤后的记录复制到剪贴板，「下载」保存为文件。
日志保存在内存中——磁盘上没有单独文件，服务重启后之前的记录丢失。

### 有 API 吗？

有，awg-manager 在与 Web 界面相同的端口提供 HTTP REST API（见上游指南 awg-manager API，俄语）。

### 如何报告问题

- GitHub Issues — 主要跟踪器。新功能建议也发到那里，带 `enhancement` 标签：描述使用场景和期望行为
- 最快的方式：工具 → 检查 → 运行全部检查 → 事件。awg-manager 会下载报告、复制文本模板并打开新建 issue 页面
- 还应附上：
  - awg-manager 版本 — 界面上方；
  - Keenetic 型号和 OS 版本 — 路由器 Web 界面的系统监视器（或工具 → 环境 → 复制数据）；
  - 日志最后 100 行 — 工具 → 日志 → 复制；
  - 复现步骤。

发布前从报告和日志中删除密钥和地址——GitHub issue 是公开的。

## 有用的外部资源

### 现成的域名和 IP 列表

- v2fly/domain-list-community — 面向 V2Ray/Xray 的大型域名库，适合做预设
- RockBlack-VPN/ip-address — 面向 Keenetic 的 CIDR 集合
- 123jjck/cdn-ip-ranges — Cloudflare / AWS / GCP 等 CDN 的 IP 范围

### 替代客户端

- wgtunnel — Android 上的替代 WireGuard + AmneziaWG 客户端

### 生成混淆参数

- AmneziaWG Architect — 混淆构造器
- Special Junk Packet List — 针对不同 DPI 类型的 junk 设置集合
- PayloadGen — payload 生成器
- Mini QUIC Generator — QUIC 伪装
- AmneziaWG Config Analyzer — 在浏览器中解析现成配置（awg-manager 内置了类似分析，见上游指南 AWG 配置，俄语）

### 自建 AmneziaWG 服务器

- AwgToolza — 一条命令在 VPS 上部署 AmneziaWG 2.0：伪装成多种协议、本地生成 `I1`、备份
- docker-amneziawg — 支持 AWG 3.0 的镜像
- Amnezia 面向 KeeneticOS 的官方说明（俄语）

### 诊断与网络工具

- AntiScan for Keenetic — 防扫描/机器人
- Punycode 转换器 — 把西里尔域名（`.рф`、`.дети`）转换为 ASCII 格式
- keenetic-info — 一条命令查看路由器型号、固件版本、处理器和内存
- FlashKeen — Entware 备份与维护（见上文「Entware 备份」）
