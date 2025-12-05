package tools

import (
	"context"
	"encoding/json"

	"github.com/CuteReimu/bilibili/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"github.io/dnullp/bilimcp/internel/bili"
)

// GetVideoInfoHandler handles the get video info request.
func GetVideoInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	bvid := request.GetString("bvid", "")
	aid := request.GetInt("aid", 0)
	
	if bvid == "" && aid == 0 {
		return mcp.NewToolResultError("必须提供 bvid 或 aid 参数"), nil
	}
	
	param := bilibili.VideoParam{}
	if bvid != "" {
		param.Bvid = bvid
	} else {
		param.Aid = aid
	}
	
	videoInfo, err := bili.Client().GetVideoInfo(param)
	if err != nil {
		return nil, err
	}
	
	// Get video detail info for more comprehensive data
	detailInfo, err := bili.Client().GetVideoDetailInfo(param)
	if err != nil {
		return nil, err
	}
	
	type VideoInfoResponse struct {
		Bvid        string `json:"bvid"`
		Aid         int    `json:"aid"`
		Title       string `json:"title"`
		Desc        string `json:"desc"`
		Author      string `json:"author"`
		AuthorMid   int    `json:"author_mid"`
		Duration    int    `json:"duration"`
		Pubdate     int    `json:"pubdate"`
		View        int    `json:"view"`
		Danmaku     int    `json:"danmaku"`
		Reply       int    `json:"reply"`
		Favorite    int    `json:"favorite"`
		Coin        int    `json:"coin"`
		Share       int    `json:"share"`
		Like        int    `json:"like"`
		DisLike     int    `json:"dislike"`
		Pic         string `json:"pic"`
		TName       string `json:"tname"`
	}
	
	response := VideoInfoResponse{
		Bvid:      videoInfo.Bvid,
		Aid:       videoInfo.Aid,
		Title:     videoInfo.Title,
		Desc:      videoInfo.Desc,
		Author:    videoInfo.Owner.Name,
		AuthorMid: videoInfo.Owner.Mid,
		Duration:  videoInfo.Duration,
		Pubdate:   videoInfo.Pubdate,
		View:      detailInfo.View.Stat.View,
		Danmaku:   detailInfo.View.Stat.Danmaku,
		Reply:     detailInfo.View.Stat.Reply,
		Favorite:  detailInfo.View.Stat.Favorite,
		Coin:      detailInfo.View.Stat.Coin,
		Share:     detailInfo.View.Stat.Share,
		Like:      detailInfo.View.Stat.Like,
		DisLike:   detailInfo.View.Stat.Dislike,
		Pic:       videoInfo.Pic,
		TName:     videoInfo.Tname,
	}
	
	jsonData, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return nil, err
	}
	
	return mcp.NewToolResultText(string(jsonData)), nil
}
