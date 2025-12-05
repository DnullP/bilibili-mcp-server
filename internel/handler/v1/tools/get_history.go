package tools

import (
	"context"
	"encoding/json"

	"github.com/CuteReimu/bilibili/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"github.io/dnullp/bilimcp/internel/bili"
)

// GetHistoryHandler handles getting user's watch history.
func GetHistoryHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	ps := request.GetInt("ps", 20)
	
	param := bilibili.GetHistoryParam{
		Ps: ps,
	}
	
	result, err := bili.Client().GetHistory(param)
	if err != nil {
		return nil, err
	}
	
	type HistoryItem struct {
		Title    string `json:"title"`
		Bvid     string `json:"bvid,omitempty"`
		Aid      int    `json:"aid,omitempty"`
		Author   string `json:"author"`
		ViewAt   int    `json:"view_at"`
		Progress int    `json:"progress"`
		Duration int    `json:"duration"`
		Cover    string `json:"cover"`
	}
	
	items := make([]HistoryItem, 0)
	
	for _, history := range result.List {
		item := HistoryItem{
			Title:    history.Title,
			Author:   history.AuthorName,
			ViewAt:   history.ViewAt,
			Progress: history.Progress,
			Duration: history.Duration,
			Cover:    history.Cover,
		}
		
		// History can be videos, articles, live streams, etc.
		if history.History.Bvid != "" {
			item.Bvid = history.History.Bvid
		}
		if history.History.Oid != 0 {
			item.Aid = history.History.Oid
		}
		
		items = append(items, item)
	}
	
	jsonData, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return nil, err
	}
	
	return mcp.NewToolResultText(string(jsonData)), nil
}
