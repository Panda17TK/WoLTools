# wol-relay デプロイ手順

## 1. LXC作成 (Proxmoxホスト)
`BRIDGE` は必ず対象PCと同一L2セグメントのブリッジ(通常 vmbr0)を指定。
```bash
CTID=150 BRIDGE=vmbr0 BRIDGE_IP="192.168.1.150/24,gw=192.168.1.1" bash deploy/setup-lxc.sh
```

## 2. コンテナ内セットアップ
```bash
pct enter 150
apt update && apt install -y curl
# Tailscale
curl -fsSL https://tailscale.com/install.sh | sh
tailscale up            # 表示URLで認証
tailscale ip -4         # 表示されたIPを LISTEN_ADDR に使う

# 専用ユーザ + 配置先
useradd -r -s /usr/sbin/nologin wolrelay || true
install -d -o wolrelay -g wolrelay /etc/wol-relay
```

## 3. バイナリ配置
開発機(Linux/WSL)でビルドしscp、または直接ビルド:
```bash
GOOS=linux GOARCH=amd64 go build -o wol-relay ./cmd/wol-relay
scp wol-relay root@<LXC>:/usr/local/bin/wol-relay
```

## 4. シャットダウン用SSH鍵
LXC内で鍵生成し、公開鍵をWindowsの authorized_keys に登録(forced commandで制限推奨)。
```bash
ssh-keygen -t ed25519 -f /etc/wol-relay/id_ed25519 -N ""
chown wolrelay:wolrelay /etc/wol-relay/id_ed25519
cat /etc/wol-relay/id_ed25519.pub
```
Windows側 `C:\Users\<user>\.ssh\authorized_keys`
(管理者なら `C:\ProgramData\ssh\administrators_authorized_keys`)に、forced commandで限定して登録:
```
command="powershell -c \"shutdown /s /t 30 /c 'remote'\"",no-port-forwarding,no-pty ssh-ed25519 AAAA... wol-relay
```
> 注: forced commandを使うと /abort は別鍵が必要。abortも使うなら制限を緩めるか鍵を分ける。
> known_hosts厳格化: `ssh-keyscan -H <SSH_HOST> >> /etc/wol-relay/known_hosts` し、
> コードの HostKeyCallback を `ssh.FixedHostKey` 等へ差し替える(将来対応)。

## 5. 環境設定 + サービス起動
`/etc/wol-relay/wol-relay.env`:
```
LISTEN_ADDR=<TailscaleIP>:8080
WOL_TARGET_MAC=4C:C5:D9:52:10:5E
WOL_BROADCAST_ADDR=192.168.1.255
WOL_PORT=9
SSH_HOST=<WindowsのTailscale名 or LAN IP>
SSH_USER=<Windowsユーザ>
SSH_KEY_PATH=/etc/wol-relay/id_ed25519
SHUTDOWN_DELAY=30
```
```bash
cp deploy/wol-relay.service /etc/systemd/system/
systemctl daemon-reload && systemctl enable --now wol-relay
systemctl status wol-relay
```

## 6. 結合テスト(実機)
- スマホ/PCのブラウザで `http://<TailscaleIP>:8080/` を開く。
- 対象PCをシャットダウン → `Wake` ボタン → 数秒で起動すれば成功。
- 対象PC起動中 → `Shutdown` ボタン → 安全に停止すれば成功。
