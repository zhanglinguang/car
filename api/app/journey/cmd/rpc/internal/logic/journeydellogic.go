package logic

import (
	"car/common/xerr"
	"context"
	"github.com/pkg/errors"

	"car/app/journey/cmd/rpc/internal/svc"
	"car/app/journey/cmd/rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type JourneyDelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewJourneyDelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyDelLogic {
	return &JourneyDelLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *JourneyDelLogic) JourneyDel(in *pb.JourneyDelReq) (*pb.JourneyDelResp, error) {
	// todo: add your logic here and delete this line
	journeyData, err := l.svcCtx.JourneyModel.FindOne(l.ctx, in.Id)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyDelLogic db Journey FindOne err:%v", err)
	}
	if journeyData != nil && journeyData.UserId == in.UserId {
		err := l.svcCtx.JourneyModel.Delete(l.ctx, in.Id)
		if err != nil {
			return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "JourneyDelLogic db Journey delete err:%v", err)
		}
	}
	return &pb.JourneyDelResp{}, nil
}
