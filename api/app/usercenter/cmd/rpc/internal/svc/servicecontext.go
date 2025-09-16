package svc

import (
	"car/app/usercenter/cmd/rpc/internal/config"
	"car/app/usercenter/cmd/rpc/internal/initialize"
	"car/app/usercenter/model"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config        config.Config
	UserModel     model.UserModel
	UserAuthModel model.UserAuthModel
	Gorm          *gorm.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
	sqlConn := sqlx.NewMysql(c.DB.DataSource)
	db := initialize.Gorm(c)
	return &ServiceContext{
		Config:        c,
		Gorm:          db,
		UserModel:     model.NewUserModel(sqlConn, c.Cache),
		UserAuthModel: model.NewUserAuthModel(sqlConn, c.Cache),
	}
}
