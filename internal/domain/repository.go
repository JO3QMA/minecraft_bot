package domain

import "context"

// PlayerRepository はMojang APIによるプレイヤー検索の抽象化。
// 実在するプレイヤーの場合、正規化されたNameとUUIDを持つPlayerを返す。
type PlayerRepository interface {
	FindByName(ctx context.Context, name string) (*Player, error)
}

// RconService はRCON経由のホワイトリスト操作の抽象化。
// Add は whitelist add [name] を実行し、サーバーからの生レスポンス文字列を返す。
type RconService interface {
	Add(ctx context.Context, playerName string) (response string, err error)
}
