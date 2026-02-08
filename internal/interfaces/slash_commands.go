package interfaces

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/bwmarrin/discordgo"
	"github.com/jo3qma/minecraft_bot/internal/usecase"
)

// SlashCommandHandler は /mc-whitelist add を受け取り、権限チェックの上でユースケースを実行する。
type SlashCommandHandler struct {
	usecase   *usecase.AddWhitelistUsecase
	adminRole string
}

// NewSlashCommandHandler はハンドラを生成する。adminRoleが空の場合は "Minecraft-Admin" を使用。
func NewSlashCommandHandler(u *usecase.AddWhitelistUsecase, adminRole string) *SlashCommandHandler {
	if adminRole == "" {
		adminRole = "Minecraft-Admin"
	}
	return &SlashCommandHandler{usecase: u, adminRole: adminRole}
}

// Commands はDiscordに登録するスラッシュコマンド定義を返す。
func Commands() []*discordgo.ApplicationCommand {
	return []*discordgo.ApplicationCommand{
		{
			Name:        "mc-whitelist",
			Description: "Minecraft whitelist management",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "add",
					Description: "Add a player to the whitelist (Mojang-verified)",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "username",
							Description: "Minecraft username (MCID)",
							Required:    true,
						},
					},
				},
			},
		},
	}
}

// Handle はInteractionCreateを受け取り、mc-whitelist add の場合に権限チェックとユースケース実行を行う。
func (h *SlashCommandHandler) Handle(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	data := i.ApplicationCommandData()
	if data.Name != "mc-whitelist" {
		return
	}
	if len(data.Options) == 0 {
		respondContent(s, i, "Subcommand required (e.g. add).")
		return
	}
	sub := data.Options[0]
	if sub.Name != "add" {
		respondContent(s, i, "Unknown subcommand.")
		return
	}

	if !hasAdminRole(s, i, h.adminRole) {
		displayName := adminRoleDisplayName(s, i.GuildID, h.adminRole)
		respondContent(s, i, "You need the **"+displayName+"** role to use this command.")
		return
	}

	username := getOptionString(sub.Options, "username")
	if username == "" {
		respondContent(s, i, "Username is required.")
		return
	}

	result, err := h.usecase.Execute(context.Background(), username)
	if err != nil {
		respondContent(s, i, "Error: "+err.Error())
		return
	}

	// 成功時: MCIDとUUIDを表示し、RCONの生テキストをそのまま表示（要件F4）
	msg := fmt.Sprintf("**%s** (UUID: %s)\n%s",
		result.Player.Name,
		result.Player.UUID,
		result.RconResponse,
	)
	respondContent(s, i, msg)
}

func getOptionString(opts []*discordgo.ApplicationCommandInteractionDataOption, name string) string {
	for _, o := range opts {
		if o.Name == name {
			return o.StringValue()
		}
	}
	return ""
}

// isSnowflakeID は文字列がDiscordのスノーフレークID（数字のみ・17〜20桁）かどうかを返す。
func isSnowflakeID(s string) bool {
	if len(s) < 17 || len(s) > 20 {
		return false
	}
	for _, c := range s {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return true
}

func hasAdminRole(s *discordgo.Session, i *discordgo.InteractionCreate, adminRole string) bool {
	if i.Member == nil || i.GuildID == "" {
		return false
	}
	g, err := s.State.Guild(i.GuildID)
	if err != nil {
		return false
	}
	var roleID string
	if isSnowflakeID(adminRole) {
		// ロールID指定: ギルドにそのロールが存在するか確認してからメンバーの所持を判定
		for _, r := range g.Roles {
			if r.ID == adminRole {
				roleID = r.ID
				break
			}
		}
	} else {
		// ロール名指定: 名前で検索してIDに変換
		for _, r := range g.Roles {
			if strings.EqualFold(r.Name, adminRole) {
				roleID = r.ID
				break
			}
		}
	}
	if roleID == "" {
		return false
	}
	for _, id := range i.Member.Roles {
		if id == roleID {
			return true
		}
	}
	return false
}

// adminRoleDisplayName は権限エラー用に、ロールの表示名を返す。IDの場合はギルドから名前を解決する。
func adminRoleDisplayName(s *discordgo.Session, guildID, adminRole string) string {
	if adminRole == "" {
		return "Minecraft-Admin"
	}
	if !isSnowflakeID(adminRole) {
		return adminRole
	}
	g, err := s.State.Guild(guildID)
	if err != nil {
		return adminRole
	}
	for _, r := range g.Roles {
		if r.ID == adminRole {
			return r.Name
		}
	}
	return adminRole
}

func respondContent(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: content},
	})
}
