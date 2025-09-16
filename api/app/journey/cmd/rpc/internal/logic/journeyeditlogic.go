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

type JourneyEditLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewJourneyEditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyEditLogic {
	return &JourneyEditLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *JourneyEditLogic) JourneyEdit(in *pb.JourneyEditReq) (*pb.JourneyEditResp, error) {
	// todo: add your logic here and delete this line
	userInfo, err := l.svcCtx.UserCenterRpc.GetUserInfo(l.ctx, &usercenter.GetUserInfoReq{
		UserId: in.UserId,
	})
	if err != nil || userInfo == nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyEditLogic JourneyEdit UserId不存在: %d ,err : %v", in.UserId, err)
	}

	JourneyData, err := l.svcCtx.JourneyModel.FindOne(l.ctx, in.Id)
	if err != nil || JourneyData == nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyEditLogic JourneyEdit Id不存在: %d ,err : %v", in.Id, err)
	}
	if JourneyData.UserId != in.UserId {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyEditLogic JourneyEdit 非法操作: UserId : %d , Id : %d,err : %v", in.UserId, in.Id, err)
	}

	t, _ := time.ParseInLocation(time.DateOnly, in.DepartureTime, time.Local)
	journeyData := &model.Journey{
		Id:            in.Id,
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

	err = l.svcCtx.JourneyModel.Update(l.ctx, journeyData)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyEditLogic JourneyEdit update err:%v", err)
	}
	return &pb.JourneyEditResp{}, nil
}
