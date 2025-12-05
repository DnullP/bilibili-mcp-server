package tools

import (
	"context"
	"encoding/json"

	"github.com/CuteReimu/bilibili/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"github.io/dnullp/bilimcp/internel/bili"
)

// GetTopRecommendVideoHandler handles getting top recommended videos.
func GetTopRecommendVideoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	freshType := request.GetInt("fresh_type", 3)
	ps := request.GetInt("ps", 10)
	
	param := bilibili.GetTopRecommendVideoParam{
		FreshType: freshType,
		Ps:        ps,
	}
	
	result, err := bili.Client().GetTopRecommendVideo(param)
	if err != nil {
		return nil, err
	}
	
	type RecommendVideoItem struct {
		Bvid     string `json:"bvid"`
		Aid      int    `json:"aid"`
		Title    string `json:"title"`
		Pic      string `json:"pic"`
		Author   string `json:"author"`
		Duration int    `json:"duration"`
	}
	
	items := make([]RecommendVideoItem, 0)
	
	for _, video := range result.Item {
		item := RecommendVideoItem{
			Bvid:     video.Bvid,
			Aid:      video.Id,
			Title:    video.Title,
			Pic:      video.Pic,
			Author:   video.Owner.Name,
			Duration: video.Duration,
		}
		items = append(items, item)
	}
	
	jsonData, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return nil, err
	}
	
	return mcp.NewToolResultText(string(jsonData)), nil
}
