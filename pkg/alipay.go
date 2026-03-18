package pkg

import (
	"log"
	"strconv"

	"github.com/smartwalle/alipay/v3"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

func AliPay(orderSn string, total float64) string {
	cfg := config.GlobalConf.AliPay
	// 1. 参数验证
	if cfg.PrivateKey == "" {
		log.Println("[AliPay] 错误：PrivateKey 为空")
		return ""
	}
	if cfg.AppId == "" {
		log.Println("[AliPay] 错误：AppId 为空")
		return ""
	}
	if orderSn == "" {
		log.Println("[AliPay] 错误：订单号为空")
		return ""
	}
	if total <= 0 {
		log.Println("[AliPay] 错误：金额必须大于0")
		return ""
	}

	// 2. 创建支付宝客户端
	client, err := alipay.New(cfg.AppId, cfg.PrivateKey, false)
	if err != nil {
		log.Printf("[AliPay] 创建客户端失败：%v (AppId=%s)", err, cfg.AppId)
		return ""
	}

	// 3. 构建支付请求
	var p = alipay.TradePagePay{}
	p.NotifyURL = cfg.NotifyURL
	p.ReturnURL = cfg.ReturnURL
	p.Subject = "订单支付"
	p.OutTradeNo = orderSn
	p.TotalAmount = strconv.FormatFloat(total, 'f', 2, 64)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"

	log.Printf("[AliPay] 创建支付请求：订单号=%s, 金额=%.2f", orderSn, total)

	// 4. 获取支付URL
	url, err := client.TradePagePay(p)
	if err != nil {
		log.Printf("[AliPay] 创建支付URL失败：%v", err)
		return ""
	}

	payURL := url.String()
	log.Printf("[AliPay] 支付URL生成成功")
	return payURL
}
