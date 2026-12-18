package line

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const botAPI = "https://api.line.me/v2/bot"
const menuDataAPI = "https://api-data.line.me/v2/bot/richmenu/"

func (c *Client) menuRequest(ctx context.Context, method, endpoint, mime string, data []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	if mime != "" {
		req.Header.Set("Content-Type", mime)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("LINE rich menu request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return errMenuNotFound
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("LINE %s %s returned HTTP %d", method, req.URL.Path, resp.StatusCode)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

var errMenuNotFound = errors.New("LINE menu or image not found")

type publishedMenu struct {
	ID   string `json:"richMenuId"`
	Name string `json:"name"`
}

// PublishMenu stages a content-named menu. A retry can resume after creation
// without replacing a live menu or deleting a previous version.
func (c *Client) PublishMenu(ctx context.Context, oa string, spec []byte, mime string, data []byte) (string, error) {
	var wanted publishedMenu
	if c.accessToken == "" || oa == "" || json.Unmarshal(spec, &wanted) != nil || wanted.Name == "" {
		return "", errors.New("missing token, OA or menu definition")
	}
	var bot struct {
		BasicID string `json:"basicId"`
	}
	if err := c.menuRequest(ctx, "GET", botAPI+"/info", "", nil, &bot); err != nil {
		return "", err
	}
	if bot.BasicID != oa {
		return "", errors.New("unexpected LINE OA")
	}
	const base = botAPI + "/richmenu"
	if err := c.menuRequest(ctx, "POST", base+"/validate", "application/json", spec, nil); err != nil {
		return "", err
	}
	var list struct {
		Menus []publishedMenu `json:"richmenus"`
	}
	if err := c.menuRequest(ctx, "GET", base+"/list", "", nil, &list); err != nil {
		return "", err
	}
	for _, m := range list.Menus {
		if m.Name != wanted.Name {
			continue
		}
		if !menuID.MatchString(m.ID) {
			return "", errors.New("invalid existing menu ID")
		}
		err := c.menuRequest(ctx, "GET", menuDataAPI+m.ID+"/content", "", nil, nil)
		if err == nil {
			return m.ID, nil
		}
		if !errors.Is(err, errMenuNotFound) {
			return "", err
		}
		wanted.ID = m.ID
		break
	}
	if wanted.ID == "" {
		if err := c.menuRequest(ctx, "POST", base, "application/json", spec, &wanted); err != nil {
			return "", err
		}
	}
	if !menuID.MatchString(wanted.ID) {
		return "", errors.New("invalid created menu ID")
	}
	if err := c.menuRequest(ctx, "POST", menuDataAPI+wanted.ID+"/content", mime, data, nil); err != nil {
		return "", err
	}
	return wanted.ID, nil
}
