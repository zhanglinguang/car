package user

import (
	"car/app/usercenter/cmd/api/internal/svc"
	"car/app/usercenter/cmd/api/internal/types"
	"car/app/usercenter/cmd/rpc/usercenter"
	"car/app/usercenter/model"
	"context"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (*types.LoginResp, error) {
	// todo: add your logic here and delete this line

	loginResp, err := l.svcCtx.UserCenterRpc.Login(l.ctx, &usercenter.LoginReq{
		AuthType: model.UserAuthTypeSystem,
		AuthKey:  req.Mobile,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	var resp types.LoginResp
	_ = copier.Copy(&resp, loginResp)

	return &resp, nil
}

//func (l *LoginLogic) test() {
//
//	logx.WithContext(context.Background()).Info("请求成功")
//	store := redis.New("localhost:6379")
//	limiter := limit.NewTokenLimiter(3, 10, store, "example-key")
//
//	if limiter.AllowN(time.Now().Add(time.Second*10), 10) {
//		fmt.Println("Request allowed")
//	} else {
//		fmt.Println("Request not allowed")
//	}
//}
