#!/usr/bin/env bash
# Proxmoxホストで実行: wol-relay用の軽量LXCを作成する。
# 前提: Debian 12 テンプレートをダウンロード済み
#   pveam update && pveam download local debian-12-standard_*_amd64.tar.zst
set -euo pipefail

CTID="${CTID:-150}"
HOSTNAME="${HOSTNAME:-wol-relay}"
BRIDGE="${BRIDGE:-vmbr0}"          # 対象PCと同一L2セグメントのブリッジ(必須)
STORAGE="${STORAGE:-local-lvm}"
TEMPLATE="${TEMPLATE:-local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst}"
BRIDGE_IP="${BRIDGE_IP:-dhcp}"     # 例: 192.168.1.150/24,gw=192.168.1.1

pct create "$CTID" "$TEMPLATE" \
  --hostname "$HOSTNAME" \
  --cores 1 --memory 256 --swap 256 \
  --net0 "name=eth0,bridge=${BRIDGE},ip=${BRIDGE_IP}" \
  --features nesting=1 \
  --unprivileged 1 \
  --storage "$STORAGE" \
  --onboot 1

# Tailscaleの tun デバイスをコンテナへ通す
cat >> "/etc/pve/lxc/${CTID}.conf" <<'EOF'
lxc.cgroup2.devices.allow: c 10:200 rwm
lxc.mount.entry: /dev/net/tun dev/net/tun none bind,create=file
EOF

pct start "$CTID"
echo "LXC ${CTID} (${HOSTNAME}) を作成・起動しました。次はコンテナ内で deploy/README.md の手順を実施。"
