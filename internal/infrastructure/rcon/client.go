package rcon

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/gorcon/rcon"
)

// Config はRCON接続設定。
type Config struct {
	Host     string
	Port     string
	Password string
	Timeout  time.Duration
}

// Client はdomain.RconServiceの実装。接続は都度確立し、コマンド実行後に閉じる。
type Client struct {
	cfg Config
}

// NewClient はRCONクライアントを生成する。
func NewClient(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	return &Client{cfg: cfg}
}

// Add は whitelist add [playerName] を実行し、サーバーからの生レスポンスを返す。
// リトライは行わず、接続失敗やコマンド失敗時は即エラーを返す。
func (c *Client) Add(ctx context.Context, playerName string) (string, error) {
	address := net.JoinHostPort(c.cfg.Host, c.cfg.Port)
	conn, err := rcon.Dial(address, c.cfg.Password, rcon.SetDialTimeout(c.cfg.Timeout), rcon.SetDeadline(c.cfg.Timeout))
	if err != nil {
		return "", fmt.Errorf("rcon: connect: %w", err)
	}
	defer conn.Close()

	cmd := "whitelist add " + playerName
	response, err := conn.Execute(cmd)
	if err != nil {
		return "", fmt.Errorf("rcon: execute: %w", err)
	}
	return response, nil
}
