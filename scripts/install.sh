#!/bin/sh
# AWG Manager 中文版 — Keenetic 路由器安装脚本
#
# 安装 / 更新（需要 curl，因为从 GitHub 下载走 HTTPS，固件自带的
# busybox wget 可能不支持 HTTPS）：
#   opkg update && opkg install curl
#   curl -sL https://raw.githubusercontent.com/erosionemelinda5993-a11y/awg-manager/develop/scripts/install.sh | sh
#
# 本脚本从中文 fork 的 GitHub Release 下载对应架构的 .ipk 并用 opkg
# 安装。注意不要用上游的 repo.hoaxisr.ru 软件源安装 awg-manager：
# 那里是俄语原版，会覆盖中文版。重复运行本脚本即更新到 fork 的
# 最新发布版。

set -e

FORK_REPO="erosionemelinda5993-a11y/awg-manager"
API_URL="https://api.github.com/repos/${FORK_REPO}/releases/latest"
OPKG_CONF="/opt/etc/opkg/awg_manager.conf"

info()  { printf "\033[1;32m[+]\033[0m %s\n" "$1"; }
warn()  { printf "\033[1;33m[!]\033[0m %s\n" "$1"; }
error() { printf "\033[1;31m[-]\033[0m %s\n" "$1"; exit 1; }

# --- 检测架构 ---
detect_arch() {
    info "正在检测架构..."
    ARCH=$(opkg print-architecture 2>/dev/null | grep '_kn' | awk '{print $2}' | sed 's/_kn.*//')
    [ -z "$ARCH" ] && error "无法检测架构。这是装了 Entware 的 Keenetic 路由器吗？"

    case "$ARCH" in
        mipsel-3.4|mips-3.4|aarch64-3.10) ;;
        *) error "不支持的架构：$ARCH" ;;
    esac
    info "架构：$ARCH"
}

# --- 确保 curl 可用（GitHub 下载需要 HTTPS）---
ensure_curl() {
    if command -v curl >/dev/null 2>&1; then
        return
    fi
    info "未找到 curl，正在安装（opkg install curl）..."
    opkg update >/dev/null 2>&1 || warn "opkg update 返回错误，继续尝试安装 curl"
    opkg install curl || error "curl 安装失败，请手动执行：opkg update && opkg install curl"
}

# --- 停用上游软件源配置，防止 opkg upgrade 把中文版换回俄语原版 ---
disable_upstream_repo() {
    if [ -f "$OPKG_CONF" ] && grep -q 'repo\.hoaxisr\.ru' "$OPKG_CONF" 2>/dev/null; then
        mv "$OPKG_CONF" "${OPKG_CONF}.upstream-disabled"
        warn "已停用上游软件源配置（${OPKG_CONF} → ${OPKG_CONF}.upstream-disabled）"
        warn "原因：该软件源提供俄语原版，opkg upgrade 会覆盖中文版。firc 等组件由面板直接下载，不受影响。"
    fi
}

# --- 从 fork 的最新 Release 下载并安装 ipk ---
install_awg_manager() {
    BEFORE=$(opkg list-installed 2>/dev/null | awk '/^awg-manager /{print $3}')

    info "正在查询中文 fork 的最新发布版..."
    RELEASE_JSON=$(curl -fsSL -H 'Accept: application/vnd.github+json' "$API_URL") \
        || error "无法访问 GitHub API（${API_URL}）。请检查网络，或到 https://github.com/${FORK_REPO}/releases 手动下载 ipk 安装。"

    TAG=$(printf '%s' "$RELEASE_JSON" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)
    [ -z "$TAG" ] && error "GitHub API 返回中没有 tag_name，fork 可能还没有发布版。"

    IPK_URL=$(printf '%s' "$RELEASE_JSON" \
        | grep -o '"browser_download_url"[[:space:]]*:[[:space:]]*"[^"]*"' \
        | sed 's/.*"\(https:[^"]*\)"/\1/' \
        | grep "/awg-manager_[^/]*_${ARCH}-kn\.ipk$" | head -n 1)
    [ -z "$IPK_URL" ] && error "发布版 ${TAG} 中没有 ${ARCH} 架构的 awg-manager ipk。"

    IPK_FILE="/opt/tmp/$(basename "$IPK_URL")"
    mkdir -p /opt/tmp
    info "正在下载 ${TAG}：$(basename "$IPK_URL")"
    curl -fL --progress-bar -o "$IPK_FILE" "$IPK_URL" \
        || error "下载失败：${IPK_URL}"

    info "正在更新软件包索引（opkg update，安装依赖需要）..."
    if ! opkg update >/dev/null 2>&1; then
        warn "opkg update 返回错误 — 继续安装，可能是其他软件源不可用"
    fi

    info "opkg install ${IPK_FILE}"
    opkg install "$IPK_FILE" || error "安装失败，请看上方 opkg 输出。ipk 已保留在 ${IPK_FILE}，可手动重试。"
    rm -f "$IPK_FILE"

    AFTER=$(opkg list-installed 2>/dev/null | awk '/^awg-manager /{print $3}')
    [ -z "$AFTER" ] && error "opkg install 后 awg-manager 仍未安装"

    if [ -z "$BEFORE" ]; then
        info "已安装：$AFTER"
    elif [ "$BEFORE" = "$AFTER" ]; then
        info "版本未变化：$AFTER（已是最新，或 opkg 拒绝降级）"
    else
        info "已更新：$BEFORE → $AFTER"
    fi
}

# --- 启动服务（postinst 通常已经启动，这里兜底）---
start_service() {
    info "正在检查服务是否已启动..."
    /opt/etc/init.d/S99awg-manager restart 2>/dev/null \
        || /opt/bin/awg-manager --service start 2>/dev/null \
        || warn "无法自动启动，请手动执行：/opt/etc/init.d/S99awg-manager start"
}

# --- 健康检查（只用 busybox wget 访问本机 HTTP）---
probe_health() {
    wget -q -O /dev/null "$1" 2>/dev/null
}

health_check() {
    PORT=$(sed -n 's/.*"port"[[:space:]]*:[[:space:]]*\([0-9][0-9]*\).*/\1/p' \
        /opt/etc/awg-manager/settings.json 2>/dev/null | head -n 1)
    [ -z "$PORT" ] && PORT=2222

    info "正在检查服务可用性（端口 $PORT）..."

    attempts=0
    max_attempts=3
    while [ "$attempts" -lt "$max_attempts" ]; do
        attempts=$((attempts + 1))
        if probe_health "http://127.0.0.1:${PORT}/api/health"; then
            info "服务运行正常！"
            return 0
        fi
        [ "$attempts" -lt "$max_attempts" ] && sleep 2
    done

    warn "服务在端口 $PORT 上无响应（可能需要更长时间启动）"
}

# --- 显示访问地址 ---
show_access_url() {
    PORT=$(sed -n 's/.*"port"[[:space:]]*:[[:space:]]*\([0-9][0-9]*\).*/\1/p' \
        /opt/etc/awg-manager/settings.json 2>/dev/null)
    [ -z "$PORT" ] && PORT=2222

    IP=$(ip -4 addr show br0 2>/dev/null | awk '/inet /{sub(/\/.*/, "", $2); print $2; exit}')
    [ -z "$IP" ] && IP="192.168.1.1"

    echo ""
    info "========================================"
    info "  AWG Manager 中文版：http://${IP}:${PORT}"
    info "========================================"
    echo ""
}

# --- 主流程 ---
detect_arch
ensure_curl
disable_upstream_repo
install_awg_manager
start_service
health_check
show_access_url
