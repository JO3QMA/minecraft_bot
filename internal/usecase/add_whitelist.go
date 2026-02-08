package usecase

import (
	"context"
	"fmt"

	"github.com/jo3qma/minecraft_bot/internal/domain"
)

// AddWhitelistResult はホワイトリスト追加の実行結果。
type AddWhitelistResult struct {
	Player       *domain.Player
	RconResponse string
}

// AddWhitelistUsecase は検証済みMCIDをホワイトリストに追加するユースケース。
type AddWhitelistUsecase struct {
	playerRepo domain.PlayerRepository
	rcon       domain.RconService
}

// NewAddWhitelistUsecase はAddWhitelistUsecaseを生成する。
func NewAddWhitelistUsecase(playerRepo domain.PlayerRepository, rcon domain.RconService) *AddWhitelistUsecase {
	return &AddWhitelistUsecase{playerRepo: playerRepo, rcon: rcon}
}

// Execute は指定されたユーザー名でMojang検証を行い、成功時はRCONでホワイトリストに追加する。
// プレイヤーが存在しない場合やRCON失敗時はエラーを返す。リトライは行わない。
func (u *AddWhitelistUsecase) Execute(ctx context.Context, username string) (*AddWhitelistResult, error) {
	if username == "" {
		return nil, fmt.Errorf("username is required")
	}

	player, err := u.playerRepo.FindByName(ctx, username)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, fmt.Errorf("player not found: %s", username)
	}

	response, err := u.rcon.Add(ctx, player.Name)
	if err != nil {
		return nil, err
	}

	return &AddWhitelistResult{Player: player, RconResponse: response}, nil
}
