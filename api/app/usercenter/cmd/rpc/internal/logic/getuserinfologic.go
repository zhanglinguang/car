package logic

import (
	"car/app/usercenter/cmd/rpc/internal/svc"
	"car/app/usercenter/cmd/rpc/pb"
	"car/app/usercenter/cmd/rpc/usercenter"
	"car/app/usercenter/model"
	"car/common/xerr"
	"context"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserInfoLogic) GetUserInfo(in *pb.GetUserInfoReq) (*pb.GetUserInfoResp, error) {
	// todo: add your logic here and delete this line

	userInfo, err := l.svcCtx.UserModel.FindOne(l.ctx, in.UserId)

	if err != nil && err != model.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "GetUserInfo find user db err , id:%d , err:%v", in.UserId, err)
	}
	if userInfo == nil {
		return nil, errors.Wrapf(ErrUserNoExistsError, "id:%d", in.UserId)
	}
	var respUser usercenter.User
	_ = copier.Copy(&respUser, userInfo)
	return &pb.GetUserInfoResp{
		User: &respUser,
	}, nil
}
