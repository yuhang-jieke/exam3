package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/exam3/api/handler/server"
)

func Router() *gin.Engine {
	r := gin.Default()
	r.POST("/order/add", server.PayNotify)
	r.POST("/notify/pay", server.AliPayNotify)
	return r
}
