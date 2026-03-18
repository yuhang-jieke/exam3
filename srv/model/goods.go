package model

import (
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	OrderCode string  `gorm:"type:varchar(32);comment:订单号" json:"order_code"`
	GoodsId   int     `gorm:"type:int(11);comment:商品ID" json:"goods_id"`
	Num       int     `gorm:"type:int(11);comment:数量" json:"num"`
	Price     float64 `gorm:"type:decimal(10,2);comment:总价格" json:"price"`
	Status    int     `gorm:"type:int(1);default:0;comment:状态:0待支付,1支付成功" json:"status"`
}

func (o *Order) OrderAdd(db *gorm.DB) error {
	return db.Create(&o).Error
}

func (o *Order) UpdateStatus(db *gorm.DB, orderCode string, status int) error {
	return db.Model(&Order{}).Where("order_code = ?", orderCode).Update("status", status).Error
}

func (o *Order) FindByOrderCode(db *gorm.DB, orderCode string) error {
	return db.Where("order_code = ?", orderCode).First(&o).Error
}

type Goods struct {
	gorm.Model
	Name  string  `gorm:"type:varchar(30);comment:名称" json:"name"`
	Price float64 `gorm:"type:decimal(10,2);comment:价格" json:"price"`
	Stock int     `gorm:"type:int(11);comment:库存" json:"stock"`
}

func (o *Order) OrderFind(db *gorm.DB, ordercode string) error {
	return db.Model(&Order{}).Where("order_code=?", ordercode).First(&o).Error
}
func (g *Goods) GoodsAdd(db *gorm.DB) error {
	return db.Create(&g).Error
}

func (g *Goods) FindGoods(db *gorm.DB, id int64) error {
	return db.Model(&Goods{}).Where("id=?", id).First(&g).Error
}
func (g *Goods) UploadGoods(db *gorm.DB, id int64, num int64) error {
	return db.Model(&Goods{}).Where("id=?", id).Update("stock", gorm.Expr("stock-?", num)).Error
}
