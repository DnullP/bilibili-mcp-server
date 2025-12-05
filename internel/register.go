package internel

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.io/dnullp/bilimcp/internel/handler/v1/tools"
)

func RegisterServer(s *server.MCPServer) {
	userProfile := mcp.NewTool("userProfile", mcp.WithDescription("提供Bilibili视频网站用户的基本信息"))
	s.AddTool(userProfile, tools.UserProfileHandler)

	newestFollowing := mcp.NewTool("newestFollowing", mcp.WithDescription("提供用户最新关注的50个up主的列表"))
	s.AddTool(newestFollowing, tools.NewestFollowingHandler)

	findVideo := mcp.NewTool("findVideo", mcp.WithDescription("根据关键词搜索视频"),
		mcp.WithString("keyword",
			mcp.Required(),
			mcp.Description("用于搜索视频的关键词"),
		))
	s.AddTool(findVideo, tools.FindVideoHandler)

	getVideoInfo := mcp.NewTool("getVideoInfo", mcp.WithDescription("获取视频的详细信息，包括播放量、点赞数、投币数等统计数据"),
		mcp.WithString("bvid",
			mcp.Description("视频的BVID，例如：BV1xx411c7mD"),
		),
		mcp.WithNumber("aid",
			mcp.Description("视频的AID，如果提供了BVID则不需要提供AID"),
		))
	s.AddTool(getVideoInfo, tools.GetVideoInfoHandler)

	getUserDynamics := mcp.NewTool("getUserDynamics", mcp.WithDescription("获取当前登录用户的动态列表"))
	s.AddTool(getUserDynamics, tools.GetUserDynamicsHandler)

	getTopRecommend := mcp.NewTool("getTopRecommend", mcp.WithDescription("获取首页推荐视频列表"),
		mcp.WithNumber("fresh_type",
			mcp.Description("推荐类型，3为默认推荐"),
		),
		mcp.WithNumber("ps",
			mcp.Description("每页数量，默认为10"),
		))
	s.AddTool(getTopRecommend, tools.GetTopRecommendVideoHandler)

	getUserVideos := mcp.NewTool("getUserVideos", mcp.WithDescription("获取指定用户上传的视频列表"),
		mcp.WithNumber("mid",
			mcp.Required(),
			mcp.Description("用户的UID"),
		),
		mcp.WithNumber("ps",
			mcp.Description("每页数量，默认为30"),
		),
		mcp.WithNumber("pn",
			mcp.Description("页码，默认为1"),
		))
	s.AddTool(getUserVideos, tools.GetUserVideosHandler)

	getHistory := mcp.NewTool("getHistory", mcp.WithDescription("获取当前登录用户的观看历史"),
		mcp.WithNumber("ps",
			mcp.Description("每页数量，默认为20，最大30"),
		))
	s.AddTool(getHistory, tools.GetHistoryHandler)
}
