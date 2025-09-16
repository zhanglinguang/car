package user

import (
	"car/app/usercenter/cmd/api/internal/svc"
	"car/app/usercenter/cmd/api/internal/types"
	"car/app/usercenter/cmd/rpc/usercenter"
	"car/common/ctxdata"
	"context"
	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logx"
)

type DetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DetailLogic {
	return &DetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DetailLogic) Detail(req *types.UserInfoReq) (*types.UserInfoResp, error) {
	// todo: add your logic here and delete this line
	userId := ctxdata.GetUidFromCtx(l.ctx)
	userInfoResp, err := l.svcCtx.UserCenterRpc.GetUserInfo(l.ctx, &usercenter.GetUserInfoReq{
		UserId: userId,
	})
	if err != nil {
		return nil, err
	}
	var userInfo types.User
	copier.Copy(&userInfo, userInfoResp.User)
	return &types.UserInfoResp{
		UserInfo: userInfo,
	}, nil

}
