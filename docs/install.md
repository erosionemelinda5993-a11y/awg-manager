# 安装

> 本页译自上游文档站（俄语原文：https://awgm.hoaxisr.ru/install/），安装命令已按中文 fork 调整。

AWG Manager 通过包管理器 `opkg` 安装到 Keenetic 路由器上。顺序为：WireGuard 组件 → Entware（如尚未安装）→ SSH → awg-manager。

## 要求

- 带 USB 接口的 Keenetic 路由器，或所谓的「Keenetic 替代机」（即盗版机型）
- Keenetic OS 固件 4.x 或 5.x
- 支持的架构之一：`mipsel-3.4`、`mips-3.4`、`aarch64-3.10`
- Keenetic OS 中已安装 WireGuard 组件——路由器 Web 界面 → 管理 → 系统设置 → 更改组件集 → 启用 WireGuard VPN

架构可在[路由器厂商网站](https://support.netcraze.ru/?lang=ru)查询。

## 步骤 1 — 安装 Entware

如果 Entware 已安装，可跳过本步。如果没有，先做准备，再选择方便的安装方式。

### 1.1. 准备 U 盘（推荐）

USB 存储设备需格式化为 ext4。Windows 上可用 Paragon Partition Manager；macOS/Linux 用系统自带工具。如果 Keenetic OS 版本为 5.1 或更高，可通过 Web 界面格式化 USB 存储设备。

存储设备准备的详情见 Keenetic 官方帮助。

> **提示：** 自 5.x 及更新的固件起，进入系统设置 → 更改组件集，可安装「ext 文件系统工具」和「ext 文件系统」组件，之后就能用路由器本身格式化 USB 磁盘或内置存储：在 Web 面板的「存储与设备」中选中目标磁盘并将其断开，点击三点菜单选择格式化，之后重新连接磁盘，磁盘即准备好安装 Entware。

### 1.2. 准备路由器

在 Keenetic OS 中启用 OPKG 组件：Web 界面 → 管理 → 系统设置 → 更改组件集 → 启用 OPKG。

### 1.3. 确定处理器架构

- MipsBE — EcoNet 7512/7516 芯片（MIPSBE）
- MipsLE — MT7628 / MT7621 芯片（MIPSLE）
- Aarch64 — MT7622 / MT7981 / MT7988 芯片（ARM）

> **提示：** 查架构最简单的方法是打开 support.netcraze.ru，输入你的型号并选择用户手册，找到 OPKG 章节，里面会写明适合你的安装文件。

### 1.4. 通过 WebCLI 安装

打开路由器的 WebCLI 控制台：`http://192.168.1.1/a`。输入 `opkg disk`，按 `Tab`——从提示中选择存储设备名称。然后按你的架构指定安装器 URL：

```
# MipsBE (EN7512/EN7516)
opkg disk https://bin.entware.net/mipssf-k3.4/installer/mips-installer.tar.gz
```

```
# Mipsel (MT7628 / MT7621)
opkg disk https://bin.entware.net/mipselsf-k3.4/installer/mipsel-installer.tar.gz
```

```
# Aarch64 (MT7622 / MT7981 / MT7988)
opkg disk https://bin.entware.net/aarch64-k3.10/installer/aarch64-installer.tar.gz
```

内置存储的 `<存储设备>` 为 `storage:`；USB U 盘则为磁盘名，例如 `Label:`（用 Tab 补全提示）。

### 1.5. 检查

安装完成后，诊断日志中应出现一行：

```
Opkg::Manager: /opt/etc/init.d/doinstall: [5/5] "Entware" installed!
```

> **注意：** 未完成 1.5 步不能继续安装。

安装需要一到两分钟。

## 步骤 2 — 通过 SSH 连接

默认信息：

- IP：`192.168.1.1`（如果你没有改过）
- 端口：`222`（若已安装 Keenetic SSH 组件）或 `22`（若路由器上没有 SSH 服务器组件）
- 登录名：`root`
- 密码：`keenetic`

> **提示：** 如果无法通过 SSH 连接，检查 IP 和端口是否正确。这些信息可在路由器日志中 Entware 安装成功的那一行找到。

首次登录后立即修改密码：

```
passwd
```

默认密码 `keenetic` 最好改成只有你知道的密码。

SSH 访问 Entware：Windows 可用 PuTTY 或 PowerShell；Linux/macOS 用 `ssh root@192.168.1.1 -p 222`。

## 步骤 3 — 安装 awg-manager（中文 fork）

> **警告：不要使用上游的 `repo.hoaxisr.ru` 软件源**（包括 `wget -qO- http://repo.hoaxisr.ru/install.sh | sh` 和把该源写进 `/opt/etc/opkg/awg_manager.conf`）。那装的是俄语原版，而且之后 `opkg upgrade` 会把中文版覆盖回俄语原版。中文 fork 一律从本 fork 安装，见下。

### 快速安装（推荐）

```
opkg update && opkg install curl
curl -sL https://raw.githubusercontent.com/erosionemelinda5993-a11y/awg-manager/develop/scripts/install.sh | sh
```

安装脚本会确定架构、下载并安装中文 fork 的软件包、启动服务，最后一行输出 Web 界面 URL。
重复运行同一命令即更新到最新版本。

### 手动安装

如果不想运行外部脚本，可从中文 fork 的 Releases 页下载对应架构的 `.ipk` 后用 `opkg install <文件或 URL>` 安装。资产名形如 `awg-manager_<版本>_<架构>-kn.ipk`（架构为 `mipsel-3.4` / `mips-3.4` / `aarch64-3.10`），例如：

```
opkg install https://github.com/erosionemelinda5993-a11y/awg-manager/releases/download/v<版本>/awg-manager_<版本>_<架构>-kn.ipk
```

把 `<版本>` 和 `<架构>` 换成实际值。注意不要添加上游 `repo.hoaxisr.ru` 软件源，原因见上方警告。

## 首次登录

安装后服务自动启动。默认端口 2222——如果被占用，awg-manager 会自行选择空闲端口。
通过 `install.sh` 安装时，最终链接输出在最后一行：

```
[+] ========================================
[+] AWG Manager: http://192.168.1.1:2222
[+] ========================================
```

在浏览器打开该 URL。如果错过了链接——当前端口见 `/opt/etc/awg-manager/settings.json`（`port` 字段）。
默认界面无需授权即可打开。如需保护访问——在「设置」中启用授权：awg-manager 将要求输入 Keenetic 管理员凭据（与登录路由器 Web 界面相同）。

## 更新

重复运行中文 fork 的安装脚本即可更新到最新版本：

```
curl -sL https://raw.githubusercontent.com/erosionemelinda5993-a11y/awg-manager/develop/scripts/install.sh | sh
```

不要用上游软件源做 `opkg upgrade`，否则会覆盖回俄语原版（见步骤 3 的警告）。

## 安装指定版本（降级）

如需较早的稳定版本（例如某次发布出现回归后），从中文 fork 的 Releases 页下载对应版本的 `.ipk` 并强制降级安装：

```
opkg install --force-downgrade https://github.com/erosionemelinda5993-a11y/awg-manager/releases/download/v<版本>/awg-manager_<版本>_<架构>-kn.ipk
```

把 `<版本>`（如 `2.16.4`）和 `<架构>` 换成实际值。不要从上游 `repo.hoaxisr.ru` 下载，原因见步骤 3 的警告。
在版本之间切换时可能需要重新创建隧道（重新导入配置）。旧版本不提供支持。

## 完全卸载

```
opkg remove awg-manager && \
rm -f /opt/etc/opkg/awg_manager.conf && \
rm -rf /opt/etc/awg-manager /opt/etc/awg-manager.pre-restore-* && \
ndmc -c "no ip host awgm-dnscheck.test" && \
ndmc -c "system configuration save"
```

这会删除软件包、软件源文件、全部设置和数据，包括 2.19.10 之前版本中从备份恢复时留下的 `awg-manager.pre-restore-*` 副本。如果想保留设置以便重装——从命令中去掉 `rm -rf …` 那一行。
其余内容（`/opt/etc/ndm/netfilter.d` 中的钩子、`/opt/var` 中的目录、`/opt/tmp` 中的临时文件）由软件包自行清理。2.17.4 及更早版本不会这样做——卸载它们后请补执行：

```
rm -f /opt/etc/ndm/netfilter.d/*-awgm-*.sh /opt/tmp/awg-manager-*.log /opt/tmp/awg-manager_*.ipk && \
rm -rf /opt/var/lock/awg-manager /opt/var/run/awg-manager
```

## 安装问题

- 「无法确定架构」——说明未找到 Entware，回到步骤 1
- Entware 装不上 / 存储设备「被占用」——可能需要格式化存储设备
- 进入界面时「Connection refused」——服务还没启动，等 10–20 秒后刷新页面
- 不记得服务在哪个端口——通过 SSH 执行 `cat /opt/etc/awg-manager/settings.json`，看 `port` 字段

## 接下来？

- [快速上手](quickstart.md) — 5 分钟创建第一条隧道
- [使用指南（俄语）](https://awgm.hoaxisr.ru/guide/) — 每个功能的详细章节
- [问题与解答](faq.md) — 如果出了问题
