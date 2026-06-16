# WoLTools / wol-relay

Tailscale越しに自宅LANのWindows機を起動(WoL)/安全シャットダウンする、Proxmox常駐の踏み台アプライアンス。

- 設計: `docs/superpowers/specs/2026-06-16-wol-relay-design.md`
- 実装計画: `docs/superpowers/plans/2026-06-16-wol-relay.md`
- デプロイ: `deploy/README.md`

## 仕組み

WoLのマジックパケットはL2ブロードキャストで、Tailscale(L3)では転送できず、対象PCは電源OFF中はTailscaleも止まる。
そのため対象PCと同一LAN上の常時起動機(Proxmox)に踏み台サービスを置き、Tailscale経由でそこへ到達して操作する。

- 起動: 踏み台がLAN内へUDPマジックパケットをブロードキャスト。
- 停止: 踏み台が対象PCのOpenSSHへSSHして `shutdown /s` を実行。

## ビルド (Linux成果物)
```bash
GOOS=linux GOARCH=amd64 go build -o wol-relay ./cmd/wol-relay
```

## テスト (Linux)
```bash
go test ./...
```

> 注: `internal/wol/send.go` は `//go:build linux`(SO_BROADCAST使用)。ビルド/テストはLinux(LXC or WSL)で行う。
