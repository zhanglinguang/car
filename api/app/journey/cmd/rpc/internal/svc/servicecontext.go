package svc

import (
	"car/app/journey/cmd/rpc/internal/config"
	"car/app/journey/cmd/rpc/internal/initialize"
	"car/app/journey/model"
	"car/app/usercenter/cmd/rpc/usercenter"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config        config.Config
	Gorm          *gorm.DB
	JourneyModel  model.JourneyModel
	UserCenterRpc usercenter.Usercenter
}

func NewServiceContext(c config.Config) *ServiceContext {
	sqlConn := sqlx.NewMysql(c.DB.DataSource)
	db := initialize.Gorm(c)
	return &ServiceContext{
		Config:        c,
		Gorm:          db,
		JourneyModel:  model.NewJourneyModel(sqlConn, c.Cache),
		UserCenterRpc: usercenter.NewUsercenter(zrpc.MustNewClient(c.UsercenterRpcConf)),
	}
}
