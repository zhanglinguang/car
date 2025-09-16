package logic

import (
	"car/common/xerr"
	"context"
	"github.com/pkg/errors"

	"car/app/usercenter/cmd/rpc/internal/svc"
	"car/app/usercenter/cmd/rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type EditUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewEditUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EditUserInfoLogic {
	return &EditUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *EditUserInfoLogic) EditUserInfo(in *pb.EditUserInfoReq) (*pb.EditUserInfoResp, error) {
	// todo: add your logic here and delete this line

	userInfo, err := l.svcCtx.UserModel.FindOne(l.ctx, in.UserId)
	if err == nil && userInfo != nil {
		userInfo.Mobile = in.Mobile
		userInfo.Sex = in.Sex
		userInfo.Nickname = in.Nickname
		userInfo.Avatar = in.Avatar
		err := l.svcCtx.UserModel.Update(l.ctx, userInfo)
		if err != nil {
			return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "EditUserInfo db user Update err:%v,user:%+v", err, userInfo)
		}
	}
	return &pb.EditUserInfoResp{}, nil
}
