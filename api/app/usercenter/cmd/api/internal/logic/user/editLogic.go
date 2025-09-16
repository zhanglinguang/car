package user

import (
	"car/app/usercenter/cmd/api/internal/svc"
	"car/app/usercenter/cmd/api/internal/types"
	"car/app/usercenter/cmd/rpc/usercenter"
	"car/common/ctxdata"
	"context"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"

	"github.com/zeromicro/go-zero/core/logx"
)

type EditLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EditLogic {
	return &EditLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EditLogic) Edit(req *types.UserInfoEditReq) (resp *types.UserInfoEditResp, err error) {
	// todo: add your logic here and delete this line
	userId := ctxdata.GetUidFromCtx(l.ctx)
	result, err := l.svcCtx.UserCenterRpc.EditUserInfo(l.ctx, &usercenter.EditUserInfoReq{
		UserId:   userId,
		Mobile:   req.Mobile,
		Nickname: req.Nickname,
		Sex:      req.Sex,
		Avatar:   req.Avatar,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "req: %+v", req)
	}
	_ = copier.Copy(&resp, result)

	return resp, nil
}
