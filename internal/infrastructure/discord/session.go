package discord

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

// AdminRoleName はコマンド実行を許可するDiscordロール名（既定値）。
const AdminRoleName = "Minecraft-Admin"

// Session はDiscordセッションのラッパー。スラッシュコマンド登録とハンドラ設定を行う。
type Session struct {
	session       *discordgo.Session
	guildID       string
	adminRole     string
	commands      []*discordgo.ApplicationCommand
	onInteraction func(*discordgo.Session, *discordgo.InteractionCreate)
}

// Config はDiscord Botの設定。
type Config struct {
	Token     string
	GuildID   string // 空の場合はグローバルコマンド
	AdminRole string // 空の場合は AdminRoleName
}

// NewSession はBotトークンでセッションを生成する。
func NewSession(cfg Config) (*Session, error) {
	if cfg.Token == "" {
		return nil, fmt.Errorf("discord: token is required")
	}
	if cfg.AdminRole == "" {
		cfg.AdminRole = AdminRoleName
	}
	s, err := discordgo.New("Bot " + cfg.Token)
	if err != nil {
		return nil, fmt.Errorf("discord: new session: %w", err)
	}
	s.Identify.Intents = discordgo.IntentsGuilds
	return &Session{session: s, guildID: cfg.GuildID, adminRole: cfg.AdminRole}, nil
}

// RegisterCommands はReady発火後に登録するコマンドを設定する。Run内でReady後に登録される。
func (s *Session) RegisterCommands(commands []*discordgo.ApplicationCommand) {
	s.commands = commands
}

// SetInteractionHandler はインタラクション（スラッシュコマンド）ハンドラを設定する。
func (s *Session) SetInteractionHandler(fn func(*discordgo.Session, *discordgo.InteractionCreate)) {
	s.onInteraction = fn
}

// Open はWebSocket接続を開始する。
func (s *Session) Open() error {
	s.session.AddHandler(s.handleReady)
	if s.onInteraction != nil {
		s.session.AddHandler(s.onInteraction)
	}
	return s.session.Open()
}

// Close はセッションを閉じる。
func (s *Session) Close() error {
	return s.session.Close()
}

// Session は内部のdiscordgo.Sessionを返す（ハンドラから使用）。
func (s *Session) Session() *discordgo.Session {
	return s.session
}

// GuildID は登録先ギルドIDを返す。
func (s *Session) GuildID() string {
	return s.guildID
}

// AdminRole は管理者ロール名を返す。
func (s *Session) AdminRole() string {
	return s.adminRole
}

func (s *Session) handleReady(dg *discordgo.Session, r *discordgo.Ready) {
	log.Printf("Discord bot ready: %s", r.User.Username)
	for _, cmd := range s.commands {
		_, err := dg.ApplicationCommandCreate(dg.State.User.ID, s.guildID, cmd)
		if err != nil {
			log.Printf("discord: create command %s: %v", cmd.Name, err)
		}
	}
}

// Run はOpenし、シグナル待ちでブロックする。
func (s *Session) Run() error {
	if err := s.Open(); err != nil {
		return err
	}
	defer s.Close()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("Shutting down Discord bot")
	return nil
}
