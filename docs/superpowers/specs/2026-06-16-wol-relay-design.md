# wol-relay 設計ドキュメント

- **日付**: 2026-06-16
- **目的**: Tailscale 越しに、自宅LAN上のWindows機を「起動(WoL)」および「安全にシャットダウン」できる、Proxmox上の常駐踏み台アプライアンスを作る。

## 背景と制約

WoL のマジックパケットは L2 のLAN内ブロードキャストであり、Tailscale (L3 オーバーレイ) は
ブロードキャストを転送しない。さらに対象PCは電源OFF中は Tailscale も停止している。
したがって「Tailscale 越しに直接スリープ中のPCを起こす」ことは不可能で、
**対象PCと同じ物理LAN上で常時起動している踏み台が必須**となる。

本構成では Proxmox VE (常時起動) を踏み台ホストとし、その上に専用 LXC を立てる。

### 起動とシャットダウンの非対称性

- **起動**: 対象がOFF → Tailscale も停止 → 踏み台がLAN内へマジックパケットをブロードキャスト（踏み台必須）。
- **シャットダウン**: 対象がON → Tailscale 稼働中 → 直接到達可能。既存の Windows OpenSSH (ed25519) を
  再利用し、踏み台サービスから SSH で `shutdown` を実行する。UI を一本化するため同じ踏み台サービスに集約する。

## 対象環境（既知の事実）

| 項目 | 値 |
|---|---|
| 対象PC | Windows 11 Pro, Killer E3100G 2.5GbE |
| 対象MACアドレス | `4C:C5:D9:52:10:5E` |
| 踏み台ホスト | Proxmox VE 入りNAS（常時起動） |
| Windows側SSH | OpenSSH Server 構築済み（ed25519鍵運用） |
| オーバーレイ | Tailscale (tailnet 参加済み) |

## アーキテクチャ

```
[外出先のスマホ/PC ブラウザ]
   │ Tailscale (WireGuard, L3)
   ▼
[Proxmox上の専用LXC "wol-relay"]   ← tailscale0 のIPのみで待受
   │  wol-relay サービス (Go 単一バイナリ)
   │   GET  /          → Wake / Shutdown 2ボタンのHTMLページ
   │   POST /wake      → マジックパケット生成→LAN内ブロードキャスト
   │   POST /shutdown  → SSHでWindowsへ接続し shutdown /s /t 30
   │   POST /abort     → SSHで shutdown /a（猶予中の取消, 任意）
   │
   ├─ (起動) UDP broadcast → vmbr0 → 192.168.x.255:9
   │                                   ▼
   │                          [Windows機 Killer NIC] 起動
   └─ (停止) SSH (golang.org/x/crypto/ssh) → Windows Tailscale名/LAN IP
                                              ▼
                                     shutdown /s /t 30
```

## コンポーネント

### 1. LXC コンテナ `wol-relay`
- Debian 12 minimal。
- **`vmbr0` にブリッジ接続**（対象PCと同一L2セグメント）。これによりサブネット宛
  ブロードキャストがNICに直接届く。NAT配下の隔離ネットに置くと不発になるため必須要件。
- Tailscale が `/dev/net/tun` を使うため、tun デバイスの passthrough を設定。
- systemd で Tailscale と wol-relay サービスを常駐。

### 2. Tailscale（コンテナ内）
- `tailscale up` で tailnet 参加。MagicDNS 名 or 100.x.x.x で到達。
- 任意: Tailscale ACL でアクセス元を限定。

### 3. wol-relay サービス（Go 単一バイナリ）
標準ライブラリ + `golang.org/x/crypto/ssh` のみ。外部CLIに依存しない。

ルート:
- `GET /` … Wake / Shutdown ボタンのHTMLページ。Shutdown は確認ダイアログを挟む。
- `POST /wake` … マジックパケット (102バイト) を構築しブロードキャスト送信。
- `POST /shutdown` … Windows へ SSH し `shutdown /s /t 30 /c "remote shutdown via wol-relay"`。
- `POST /abort` … `shutdown /a`（任意機能）。

設定（環境変数 or 小さなYAML）:
- `WOL_TARGET_MAC`（既定 `4C:C5:D9:52:10:5E`）
- `WOL_BROADCAST_ADDR`（例 `192.168.x.255`）
- `WOL_PORT`（既定 `9`）
- `SSH_HOST` / `SSH_USER` / `SSH_KEY_PATH`（シャットダウン用）
- `LISTEN_ADDR`（tailscale0 のIPにバインド）

## セキュリティ

- サービスは **`tailscale0` インターフェースのIPにのみバインド**し、`0.0.0.0` で全公開しない。
  LAN / インターネットからは見えず tailnet 内からのみ到達。
- WoL は電源ONのみで攻撃面が小さいが、シャットダウンは状態変更のため tailnet 限定を徹底。
- **SSH鍵ハードニング（推奨）**: Windows側 `authorized_keys` で該当鍵を forced command
  (`command="..."`) に固定し、その鍵では shutdown 系のみ実行可能にする。鍵漏洩時の被害を限定。
- シャットダウン操作はUI上で確認ダイアログを必須化。

## エラーハンドリング

- MACアドレス形式の検証（不正なら 400）。
- ブロードキャスト送信失敗は 500 で理由を返す。
- WoL は「パケット送信成功」までしか保証できない（起動成否は別途 ping 等で確認する旨を UI に明示）。
- シャットダウンの SSH 失敗（到達不可・認証失敗）は 502/500 で明確なメッセージを返す。

## テスト

- **単体**: `buildMagicPacket(mac)` … 出力が 102 バイト（0xFF×6 + MAC×16）で、
  バイト列が期待どおりかを検証。MAC パーサの異常系も。
- **結合**: 別端末から `POST /wake` → 対象PCが起動するか実機確認。
  `POST /shutdown` → 対象PCが安全に停止するか実機確認。

## 学習モードでの分担

コア関数 `buildMagicPacket()`（マジックパケットを組み立てる5〜10行）はユーザーが実装する。
本質的かつ面白い箇所のため。周辺（HTTPサーバ、SSH、設定、デプロイ）は用意する。

## スコープ外（YAGNI）

- 複数ターゲット管理UI / 認証付きマルチユーザー（当面は単一PC・tailnet限定で十分）。
- スリープ(S3)復帰の細分対応（S5からのWoLが成立すれば包含される）。
- スマホネイティブアプリ（Webボタンで足りる）。
