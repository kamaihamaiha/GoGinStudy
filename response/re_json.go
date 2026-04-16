package main

import (
	"gin_study/response/res"

	"github.com/gin-gonic/gin"
)

func main() {

	response := gin.Default()

	response.GET("/login", func(c *gin.Context) {
		res.OkWithMessage(c, "登录成功")
	})

	response.GET("/index", func(c *gin.Context) {
		res.OkWithMessage(c, "hello!")
	})

	response.GET("/users", func(c *gin.Context) {
		res.OkWithData(c, map[string]any{
			"name": "zhangkx",
		})
	})

	response.POST("/users", func(c *gin.Context) {

		// 模拟错误
		res.FailWithMessage(c, "创建用户失败: 参数错误")
	})

	response.Run(":8080")
}
