package logic

import (
	"car/app/usercenter/cmd/rpc/usercenter"
	"car/common/xerr"
	"context"
	"github.com/pkg/errors"
	"time"

	"car/app/journey/cmd/rpc/internal/svc"
	"car/app/journey/cmd/rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type JourneyDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewJourneyDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyDetailLogic {
	return &JourneyDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *JourneyDetailLogic) JourneyDetail(in *pb.JourneyDetailReq) (*pb.JourneyDetailResp, error) {
	// todo: add your logic here and delete this line
	data := pb.JourneyDetailResp{}
	journeyData, err := l.svcCtx.JourneyModel.FindOne(l.ctx, in.Id)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyDetailLogic db Journey FindOne err:%v", err)
	}
	if journeyData != nil {
		userInfoResp, err := l.svcCtx.UserCenterRpc.GetUserInfo(l.ctx, &usercenter.GetUserInfoReq{
			UserId: journeyData.UserId,
		})
		if err != nil || userInfoResp.User == nil {
			return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyDetail UserCenterRpc GetUserInfo  err:%v", err)
		}
		data.Id = journeyData.Id
		data.Type = journeyData.Type
		data.Departure = journeyData.Departure
		data.Destination = journeyData.Destination
		data.DepartureTime = journeyData.DepartureTime.Format(time.DateTime)
		data.Seats = journeyData.Seats
		data.Remark = journeyData.Remark
		data.Views = journeyData.Views
		data.Username = userInfoResp.User.Nickname
		data.Avatar = userInfoResp.User.Avatar
		data.Mobile = userInfoResp.User.Mobile
		data.CreatedAt = journeyData.CreatedAt.Format(time.DateTime)
	}
	return &data, nil
}
