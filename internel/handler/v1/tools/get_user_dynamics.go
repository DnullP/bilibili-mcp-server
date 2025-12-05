package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/CuteReimu/bilibili/v2"
	"github.com/mark3labs/mcp-go/mcp"
	"github.io/dnullp/bilimcp/internel/bili"
)

// GetUserDynamicsHandler handles getting user dynamic feeds.
func GetUserDynamicsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Get current user's account info
	myinfo, err := bili.Client().GetAccountInformation()
	if err != nil {
		return nil, err
	}
	
	// Get user space dynamic
	param := bilibili.GetUserSpaceDynamicParam{
		HostMid: fmt.Sprintf("%d", myinfo.Mid),
	}
	
	dynamics, err := bili.Client().GetUserSpaceDynamic(param)
	if err != nil {
		return nil, err
	}
	
	type DynamicItem struct {
		IDStr   string `json:"id_str"`
		Type    string `json:"type"`
		Content string `json:"content,omitempty"`
	}
	
	items := make([]DynamicItem, 0)
	
	for _, dyn := range dynamics.Items {
		item := DynamicItem{
			IDStr: dyn.IdStr.String(),
			Type:  dyn.Type,
		}
		// The content structure is complex, so we just include basic info
		items = append(items, item)
	}
	
	jsonData, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return nil, err
	}
	
	return mcp.NewToolResultText(string(jsonData)), nil
}
