package main

import "github.com/gin-gonic/gin"

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
	Data    any    `json:"data"`
}

func Index(c *gin.Context) {
	c.JSON(200, Response{
		Code:    0,
		Message: "Hello World!",
		Data:    map[string]any{},
	})
}

// 一个最简单的 Gin 示例 + POST JSON 接口
func main() {
	// 1.初始化
	gin.SetMode(gin.ReleaseMode) //不显示一些debug信息
	r := gin.Default()

	// 2.挂在路由 定义一个 POST 接口，接收 JSON 数据
	r.POST("/hello", func(c *gin.Context) {
		// 定义请求体结构
		var req struct {
			Name string `json:"name"`
		}

		// 绑定 JSON 到结构体
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		// 返回 JSON 响应
		c.JSON(200, gin.H{
			"message": "hello " + req.Name,
		})
	})

	//2.挂载路有
	r.GET("/index", Index)

	// 启动 HTTP 服务，默认监听 :8080
	_ = r.Run(":8080") //内外可访问；如果只想本机访问则前面加上 127.0.0.1
}
