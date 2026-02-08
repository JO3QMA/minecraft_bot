# Minecraft Whitelist Bot

Discord から RCON 経由で Minecraft サーバーのホワイトリストにプレイヤーを追加する Bot（Go 実装）。

## 必要な環境変数

| 変数 | 必須 | 説明 |
|------|------|------|
| `DISCORD_TOKEN` | ✓ | Discord Bot トークン |
| `RCON_PASSWORD` | ✓ | Minecraft サーバー RCON パスワード |
| `RCON_HOST` | - | RCON ホスト（既定: `localhost`） |
| `RCON_PORT` | - | RCON ポート（既定: `25575`） |
| `GUILD_ID` | - | スラッシュコマンドを登録するギルド ID（空でグローバル） |
| `ADMIN_ROLE` | - | コマンド実行可能ロール（ロール名またはロールID。既定: `Minecraft-Admin`） |

## ビルド・実行

```bash
go build -o bot ./cmd/bot
./bot
```

## Docker

```bash
docker compose build
docker compose up -d
```

Minecraft サーバー側で RCON を有効にし（例: `ENABLE_RCON=true`、`RCON_PORT=25575`）、`.env` に `DISCORD_TOKEN` と `RCON_PASSWORD` を設定してください。

## コマンド

- `/mc-whitelist add username:<MCID>` — Mojang 検証後、ホワイトリストに追加（`Minecraft-Admin` ロールが必要）
