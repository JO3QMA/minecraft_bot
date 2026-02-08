# **Minecraft Whitelist Bot (Discord-to-RCON) 要件定義書**

## **1\. プロジェクト概要**

本プロジェクトは、Dockerイメージ itzg/minecraft-server で運用されているMinecraftサーバーに対し、DiscordからRCON（Remote Console）経由でホワイトリストの管理を行うBotをGolangで開発することを目的とする。

## **2\. 目的**

* 管理者がMinecraftサーバーのコンソールを直接操作することなく、Discordから安全かつ確実にプレイヤーをホワイトリストに追加できるようにする。  
* Mojang APIとの連携により、不正確なMCIDの登録を防止する。

## **3\. 機能要件 (Functional Requirements)**

* **F1: Mojang APIによるユーザー検証**  
  * Discordで入力されたMCIDが実在するかMojang API (api.mojang.com) を叩いて確認する。  
* **F2: ホワイトリスト追加コマンド**  
  * 検証済みのMCIDをRCON経由でサーバーに whitelist add \[MCID\] として送信する。  
* **F3: 権限管理**  
  * Discord上で「**Minecraft-Admin**」という名称のロールを保持しているユーザーのみがコマンドを実行可能とする。  
* **F4: 実行結果のフィードバック**  
  * 成功時は対象のMCIDとUUIDを表示する。  
  * RCONからのレスポンスメッセージ（例: "Player is already whitelisted"）は、加工せず**生テキストのまま**Discordに表示する。  
  * APIエラーや接続不可などのシステムエラーは別途通知する。

## **4\. 非機能要件 (Non-Functional Requirements)**

* **N1: セキュリティ**  
  * RCONパスワード、Discord Token等の機密情報は環境変数で管理する。  
* **N2: 可用性**  
  * Minecraftサーバー（RCON）が一時的にダウンしている場合、リトライはせず即座にエラーを通知する。  
* **N3: 運用環境**  
  * Minecraftサーバーと同じ docker-compose.yml 内でコンテナとして動作させる。

## **5\. 技術スタック**

* **Language:** Go 1.21+  
* **Discord API:** [discordgo](https://github.com/bwmarrin/discordgo)  
* **RCON Client:** [go-rcon](https://github.com/gorcon/rcon)  
* **Validation:** Mojang API (REST)

## **6\. コマンド定義**

| **Command** | **Parameter** | **Description** | **Permission** |

| /mc-whitelist add | username (string) | Mojang検証後、ホワイトリストに追加 | Minecraft-Admin ロール保持者 |

## **7\. スコープ外 (Out of Scope)**

* ホワイトリストの削除 (remove)  
* ホワイトリストの一覧表示 (list)  
* サーバーの起動・停止操作

# **Minecraft Whitelist Bot 技術設計書 (DDD)**

## **1\. ドメインモデルの定義**

本システムにおける核心的なドメイン概念を定義します。

### **1.1. エンティティ / 値オブジェクト**

* **Player (Entity):**  
  * Name: Minecraft ID (Mojangによって正規化されたもの)  
  * UUID: プレイヤー固有の識別子  
* **Whitelist (Domain Service):**  
  * プレイヤーをホワイトリストに追加する際のドメイン規則（例：既に存在するか、名前が有効か等）を司る。

## **2\. レイヤードアーキテクチャ構成**

Goのパッケージ構成を以下の4層に分割します。

### **2.1. Domain Layer (/internal/domain)**

外部に依存しない純粋なロジック。

* Player 構造体  
* PlayerRepository インターフェース（Mojang APIの抽象化）  
* RconService インターフェース（RCON操作の抽象化）

### **2.2. Application Layer (/internal/usecase)**

ドメインオブジェクトを組み合わせて、ユーザーの目的（ホワイトリスト追加）を達成する。

* AddWhitelistUsecase:  
  1. リポジトリを介してプレイヤーの存在を確認。  
  2. RCONサービスを介してホワイトリストコマンドを実行。

### **2.3. Infrastructure Layer (/internal/infrastructure)**

外部サービスとの具体的な通信。

* mojang/: Mojang API クライアントの実装。  
* rcon/: go-rcon を使用した通信の実装。  
* discord/: Discord Botのセットアップとコマンド登録。

### **2.4. Interfaces / Presentation (/internal/interfaces)**

外部からの入力を受け取る。

* slash\_commands.go: Discordのスラッシュコマンドハンドラ。ユースケースを呼び出す。

## **3\. 処理シーケンス**

1. **Presentation:** Discordから /mc-whitelist add コマンドを受信。  
2. **Application:** AddWhitelistUsecase.Execute(name) を呼び出し。  
3. **Domain/Infra:** PlayerRepository.FindByName(name) でMojang APIを確認。  
4. **Domain/Infra:** RconService.Add(player.Name) でサーバーに反映。  
5. **Presentation:** 実行結果（生テキスト）をDiscordへ返却。

## **4\. ディレクトリ構造案**

.  
├── cmd/  
│   └── bot/main.go           \# エントリポイント  
├── internal/  
│   ├── domain/               \# ドメイン層 (Entity, Interface)  
│   │   ├── player.go  
│   │   └── repository.go  
│   ├── usecase/              \# アプリケーション層 (Usecase)  
│   │   └── add\_whitelist.go  
│   └── infrastructure/       \# インフラ層 (Implementation)  
│       ├── mojang/  
│       ├── rcon/  
│       └── discord/  
├── Dockerfile  
└── docker-compose.yml  
