package logic

import (
	"car/app/journey/model"
	"car/app/usercenter/cmd/rpc/usercenter"
	"car/common/xerr"
	"context"
	"github.com/pkg/errors"
	"time"

	"car/app/journey/cmd/rpc/internal/svc"
	"car/app/journey/cmd/rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishLogic {
	return &PublishLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PublishLogic) Publish(in *pb.PublishReq) (*pb.PublishResp, error) {
	// todo: add your logic here and delete this line

	userInfo, err := l.svcCtx.UserCenterRpc.GetUserInfo(l.ctx, &usercenter.GetUserInfoReq{
		UserId: in.UserId,
	})
	if err != nil || userInfo == nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "PublishLogic Publish UserId不存在: %d ,err : %v", in.UserId, err)
	}
	t, _ := time.ParseInLocation(time.DateOnly, in.DepartureTime, time.Local)
	journeyData := &model.Journey{
		Type:          in.Type,
		Departure:     in.Departure,
		Destination:   in.Destination,
		DepartureTime: t,
		UserId:        in.UserId,
		Username:      userInfo.User.Nickname,
		Avatar:        userInfo.User.Avatar,
		Seats:         in.Seats,
		Remark:        in.Remark,
		DelState:      0,
	}

	_, err = l.svcCtx.JourneyModel.Insert(l.ctx, journeyData)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "Register db user Insert err:%v", err)
	}
	return &pb.PublishResp{}, nil
}
