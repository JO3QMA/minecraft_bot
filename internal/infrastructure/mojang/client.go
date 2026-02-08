package mojang

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/jo3qma/minecraft_bot/internal/domain"
)

const baseURL = "https://api.mojang.com"

// mojangProfile はMojang APIのレスポンス用。
type mojangProfile struct {
	ID   string `json:"id"`   // UUID (ハイフンなし)
	Name string `json:"name"` // 正規化されたユーザー名
}

// Client はMojang APIでプレイヤーを検索するdomain.PlayerRepositoryの実装。
type Client struct {
	client  *http.Client
	baseURL string
}

// NewClient はMojang APIクライアントを生成する。baseURLが空の場合はapi.mojang.comを使用する。
func NewClient(httpClient *http.Client, baseURL string) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	if baseURL == "" {
		baseURL = "https://api.mojang.com"
	}
	return &Client{client: httpClient, baseURL: baseURL}
}

// FindByName は指定されたMinecraft IDでMojang APIを呼び出し、存在する場合はPlayerを返す。
// 204や404の場合はnil, nilを返す。APIエラーや接続不可の場合はエラーを返す。
func (c *Client) FindByName(ctx context.Context, name string) (*domain.Player, error) {
	u := c.baseURL + "/users/profiles/minecraft/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("mojang: create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mojang: request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var p mojangProfile
		if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
			return nil, fmt.Errorf("mojang: decode response: %w", err)
		}
		uuid := formatUUID(p.ID)
		return &domain.Player{Name: p.Name, UUID: uuid}, nil
	case http.StatusNoContent, http.StatusNotFound:
		return nil, nil
	default:
		return nil, fmt.Errorf("mojang: unexpected status %d", resp.StatusCode)
	}
}

// formatUUID はハイフンなしのUUIDを 8-4-4-4-12 形式に変換する。
func formatUUID(s string) string {
	if len(s) != 32 {
		return s
	}
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
}
