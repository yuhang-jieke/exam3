package server

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/yuhang-jieke/exam3/pkg"
	__ "github.com/yuhang-jieke/exam3/proto"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
	"github.com/yuhang-jieke/exam3/srv/model"
)

type Server struct {
	__.UnimplementedEcommerceServiceServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) AddGoods(_ context.Context, in *__.AddGoodsReq) (*__.AddGoodsResp, error) {
	goods := model.Goods{
		Name:  in.Name,
		Price: in.Price,
		Stock: int(in.Stock),
	}
	err := goods.GoodsAdd(config.DB)
	if err != nil {
		return nil, errors.New("商品添加失败")
	}
	return &__.AddGoodsResp{
		Message: "商品添加成功",
	}, nil
}

func (s *Server) OrderAdd(ctx context.Context, in *__.OrderReq) (*__.OrderResp, error) {
	var goods model.Goods
	if err := goods.FindGoods(config.DB, in.GoodsId); err != nil {
		return nil, errors.New("商品不存在")
	}

	orderCode := uuid.NewString()[:16]
	price := float64(in.Num) * goods.Price

	order := model.Order{
		OrderCode: orderCode,
		GoodsId:   int(in.GoodsId),
		Num:       int(in.Num),
		Price:     price,
		Status:    0,
	}
	err := order.OrderAdd(config.DB)
	if err != nil {
		return nil, errors.New("订单添加失败")
	}

	log.Printf("[下单成功] 订单号: %s", orderCode)

	pay := pkg.AliPay(orderCode, price)
	return &__.OrderResp{
		Message: "下单成功，请支付",
		PayUrl:  pay,
	}, nil
}
