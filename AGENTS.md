# AGENTS.md — AI エージェント向けプロジェクトガイド

このドキュメントは、本リポジトリで作業する AI エージェントがコンテキストを把握し、一貫した変更を行えるようにするためのガイドです。

---

## 1. プロジェクト概要

- **名前**: Minecraft Whitelist Bot
- **目的**: Discord から RCON 経由で Minecraft サーバーのホワイトリストにプレイヤーを追加する Bot
- **言語**: Go 1.21+
- **詳細仕様**: [docs/spec.md](docs/spec.md) に要件定義・技術設計を記載。変更前に必ず参照すること。

---

## 2. アーキテクチャ（DDD / レイヤー構成）

次の 4 層を守ること。依存は **内側に向かう**（domain は他に依存しない）。

| 層 | パス | 役割 |
|----|------|------|
| **Domain** | `internal/domain/` | エンティティ・値オブジェクト・リポジトリ/サービスの**インターフェース**のみ。外部依存なし。 |
| **Application (Usecase)** | `internal/usecase/` | ドメインを組み合わせて「ホワイトリスト追加」などのユースケースを実現。 |
| **Infrastructure** | `internal/infrastructure/` | Mojang API・RCON・Discord など外部サービスとの**具体実装**。 |
| **Interfaces (Presentation)** | `internal/interfaces/` | 外部入力（Discord スラッシュコマンド）の受付とユースケースの呼び出し。 |

- ドメインの「プレイヤー検索」「RCON 操作」は `internal/domain/repository.go` のインターフェースで抽象化し、実装は infrastructure に置く。
- 新機能を追加するときは、**どの層に属するか**を明確にしてから実装する。

---

## 3. ディレクトリ・ファイル配置

```
.
├── cmd/bot/main.go          # エントリポイント（環境変数読み込み・DI・起動）
├── internal/
│   ├── domain/              # player.go, repository.go
│   ├── usecase/             # add_whitelist.go など
│   ├── infrastructure/      # mojang/, rcon/, discord/
│   └── interfaces/         # slash_commands.go（Discord ハンドラ）
├── docs/spec.md             # 要件・設計の正
├── Dockerfile
└── docker-compose.yml
```

- ビジネスロジックを `cmd/bot/main.go` に書かない。main は組み立てと起動のみ。
- 仕様の解釈で迷ったら `docs/spec.md` を優先する。

---

## 4. 技術スタック・ライブラリ

- **Discord**: [discordgo](https://github.com/bwmarrin/discordgo)
- **RCON**: [go-rcon](https://github.com/gorcon/rcon)
- **プレイヤー検証**: Mojang API（REST, api.mojang.com）

Go ライブラリの仕様を調べるときは、**godoc-mcp の `get_doc` を優先**して使用すること。

---

## 5. 重要な仕様・制約（spec 要約）

- **権限**: Discord の「Minecraft-Admin」ロール（または `ADMIN_ROLE`）保持者のみコマンド実行可。
- **コマンド**: `/mc-whitelist add username:<MCID>`。Mojang で MCID を検証してから RCON で `whitelist add` を実行。
- **レスポンス**: RCON からのメッセージは**加工せず生テキストのまま** Discord に返す。システムエラーは別途通知。
- **機密情報**: RCON パスワード・Discord Token は**環境変数のみ**で扱い、コードに直書きしない。
- **RCON 障害時**: リトライは**行わず**、即座にエラーを通知する（N2）。

---

## 6. 環境変数（README と一致させること）

| 変数 | 必須 | 説明 |
|------|------|------|
| `DISCORD_TOKEN` | ✓ | Discord Bot トークン |
| `RCON_PASSWORD` | ✓ | RCON パスワード |
| `RCON_HOST` | - | 既定: `localhost` |
| `RCON_PORT` | - | 既定: `25575` |
| `GUILD_ID` | - | スラッシュコマンド登録先ギルド（空でグローバル） |
| `ADMIN_ROLE` | - | 既定: `Minecraft-Admin`（ロール名またはロールID指定可） |

---

## 7. スコープ外（実装しない）

- ホワイトリストの **remove** / **list**
- サーバーの起動・停止操作

これらを依頼された場合は、スコープ外であることを説明し、必要なら `docs/spec.md` の「スコープ外」を参照させる。

---

## 8. コード品質・方針

- **DRY / SOLID**: 重複は避け、単一責任・インターフェースによる抽象化を意識する。
- **命名**: 役割が分かる名前（例: `PlayerRepository`, `RconService`, `AddWhitelistUsecase`）を使う。
- **エラーハンドリング**: エラーは握りつぶさず、呼び出し元またはユーザーに分かる形で返す・表示する。
- **Go の慣習**: `go.mod` の Go バージョン（1.21）に合わせ、標準的なイディオムに従う。

---

## 9. 作業時のチェックリスト

- [ ] 変更内容が `docs/spec.md` の要件・設計と矛盾していないか
- [ ] レイヤーを守っているか（domain に外部依存がないか、interfaces が usecase のみ呼ぶか等）
- [ ] 機密情報がコードに含まれていないか
- [ ] 新規依存を追加した場合、`go.mod` / `go.sum` を更新し、README や Docker 周りが必要なら更新したか

---

このガイドは `docs/spec.md` を補足するものです。仕様の詳細は必ず `docs/spec.md` を参照してください。
