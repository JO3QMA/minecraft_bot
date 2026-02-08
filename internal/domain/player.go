package domain

// Player はMinecraftプレイヤーを表すエンティティ。
// Name はMojangによって正規化されたMinecraft ID、UUID はプレイヤー固有の識別子。
type Player struct {
	Name string // Minecraft ID (Mojang正規化済み)
	UUID string // プレイヤー固有識別子
}
