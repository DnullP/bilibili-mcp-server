package tools

import (
	"context"
	"encoding/json"

	"github.com/CuteReimu/bilibili/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"github.io/dnullp/bilimcp/internel/bili"
)

// GetUserVideosHandler handles getting a user's uploaded videos.
func GetUserVideosHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	mid, err := request.RequireInt("mid")
	if err != nil {
		return nil, err
	}
	
	ps := request.GetInt("ps", 30)
	pn := request.GetInt("pn", 1)
	
	param := bilibili.GetUserVideosParam{
		Mid: mid,
		Ps:  ps,
		Pn:  pn,
	}
	
	result, err := bili.Client().GetUserVideos(param)
	if err != nil {
		return nil, err
	}
	
	type UserVideoItem struct {
		Bvid     string `json:"bvid"`
		Aid      int    `json:"aid"`
		Title    string `json:"title"`
		Pic      string `json:"pic"`
		Duration string `json:"duration"`
		Desc     string `json:"description"`
		Created  int    `json:"created"`
		Play     int    `json:"play"`
		Comment  int    `json:"comment"`
	}
	
	items := make([]UserVideoItem, 0)
	
	for _, video := range result.List.Vlist {
		item := UserVideoItem{
			Bvid:     video.Bvid,
			Aid:      video.Aid,
			Title:    video.Title,
			Pic:      video.Pic,
			Duration: video.Length,
			Desc:     video.Description,
			Created:  video.Created,
			Play:     video.Play,
			Comment:  video.Comment,
		}
		items = append(items, item)
	}
	
	type Response struct {
		Total  int             `json:"total"`
		Count  int             `json:"count"`
		Videos []UserVideoItem `json:"videos"`
	}
	
	response := Response{
		Total:  result.Page.Count,
		Count:  len(items),
		Videos: items,
	}
	
	jsonData, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return nil, err
	}
	
	return mcp.NewToolResultText(string(jsonData)), nil
}
