package line

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func (c *Client) Status(ctx context.Context) (any, error) {
	if c.accessToken == "" {
		return map[string]any{"connected": false}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var info struct {
		DisplayName string `json:"displayName"`
		BasicID     string `json:"basicId"`
	}
	var quota struct {
		Type  string
		Value *int
	}
	var usage struct{ TotalUsage *int }
	for _, endpoint := range []struct {
		path   string
		result any
	}{{"info", &info}, {"message/quota", &quota}, {"message/quota/consumption", &usage}} {
		req, err := http.NewRequestWithContext(ctx, "GET", "https://api.line.me/v2/bot/"+endpoint.path, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
		res, err := c.httpClient.Do(req)
		if err != nil {
			return map[string]any{"connected": false}, nil
		}
		err = json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(endpoint.result)
		res.Body.Close()
		if err != nil || res.StatusCode != 200 {
			return map[string]any{"connected": false}, nil
		}
	}
	return map[string]any{"connected": info.BasicID != "" && usage.TotalUsage != nil && (quota.Type == "none" || quota.Value != nil), "basicId": info.BasicID, "displayName": info.DisplayName, "type": quota.Type, "value": quota.Value, "totalUsage": usage.TotalUsage, "checkedAt": time.Now().UTC()}, nil
}
