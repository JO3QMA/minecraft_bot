package main

import (
	"log"
	"os"
	"time"

	"github.com/jo3qma/minecraft_bot/internal/infrastructure/discord"
	"github.com/jo3qma/minecraft_bot/internal/infrastructure/mojang"
	"github.com/jo3qma/minecraft_bot/internal/infrastructure/rcon"
	"github.com/jo3qma/minecraft_bot/internal/interfaces"
	"github.com/jo3qma/minecraft_bot/internal/usecase"
)

func main() {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN is required")
	}
	rconHost := os.Getenv("RCON_HOST")
	if rconHost == "" {
		rconHost = "localhost"
	}
	rconPort := os.Getenv("RCON_PORT")
	if rconPort == "" {
		rconPort = "25575"
	}
	rconPassword := os.Getenv("RCON_PASSWORD")
	if rconPassword == "" {
		log.Fatal("RCON_PASSWORD is required")
	}
	guildID := os.Getenv("GUILD_ID")
	adminRole := os.Getenv("ADMIN_ROLE")
	if adminRole == "" {
		adminRole = discord.AdminRoleName
	}

	playerRepo := mojang.NewClient(nil, "")
	rconSvc := rcon.NewClient(rcon.Config{
		Host:     rconHost,
		Port:     rconPort,
		Password: rconPassword,
		Timeout:  5 * time.Second,
	})
	addWhitelist := usecase.NewAddWhitelistUsecase(playerRepo, rconSvc)
	handler := interfaces.NewSlashCommandHandler(addWhitelist, adminRole)

	sess, err := discord.NewSession(discord.Config{
		Token:     token,
		GuildID:   guildID,
		AdminRole: adminRole,
	})
	if err != nil {
		log.Fatalf("discord session: %v", err)
	}

	sess.RegisterCommands(interfaces.Commands())
	sess.SetInteractionHandler(handler.Handle)

	if err := sess.Run(); err != nil {
		log.Fatalf("run: %v", err)
	}
}
