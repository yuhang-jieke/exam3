package server

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/smartwalle/alipay/v3"
	"github.com/yuhang-jieke/exam3/api/basic/config"
	"github.com/yuhang-jieke/exam3/api/mq"
	__ "github.com/yuhang-jieke/exam3/proto"
)

var alipayClient *alipay.Client

func InitAlipay(appId, privateKey string) {
	var err error
	alipayClient, err = alipay.New(appId, privateKey, false)
	if err != nil {
		log.Fatalf("支付宝初始化失败: %v", err)
	}
}

func PayNotify(c *gin.Context) {
	var form __.OrderReq
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	r, err := config.GoodsClient.OrderAdd(c, &__.OrderReq{
		GoodsId: form.GoodsId,
		Num:     form.Num,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "订单添加失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "订单添加成功",
		"url":  r,
	})
}

func AliPayNotify(c *gin.Context) {
	c.Request.ParseForm()
	tradeStatus := c.PostForm("trade_status")
	orderCode := c.PostForm("out_trade_no")

	log.Printf("[回调] 订单: %s, 状态: %s", orderCode, tradeStatus)

	if tradeStatus == "TRADE_SUCCESS" {
		mq.PublishOrder(orderCode)
	}
	c.String(200, "success")
}
