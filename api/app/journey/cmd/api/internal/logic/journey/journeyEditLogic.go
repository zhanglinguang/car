package journey

import (
	"car/app/journey/cmd/rpc/journeycenter"
	"car/common/ctxdata"
	"context"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
	"strconv"

	"car/app/journey/cmd/api/internal/svc"
	"car/app/journey/cmd/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type JourneyEditLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewJourneyEditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyEditLogic {
	return &JourneyEditLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *JourneyEditLogic) JourneyEdit(req *types.JourneyEditReq) (resp *types.JourneyEditResp, err error) {
	// todo: add your logic here and delete this line
	userId := ctxdata.GetUidFromCtx(l.ctx)
	Id, err := strconv.ParseInt(req.Id, 10, 64)
	if err != nil {
		return nil, errors.Wrapf(err, "JourneyEditLogic JourneyEdit ParseInt: %+v", req)
	}
	journeyEditResp, err := l.svcCtx.JourneyCenterRpc.JourneyEdit(l.ctx, &journeycenter.JourneyEditReq{
		Id:            Id,
		Type:          req.Type,
		Departure:     req.Departure,
		Destination:   req.Destination,
		DepartureTime: req.DepartureTime,
		Remark:        req.Remark,
		UserId:        userId,
		Seats:         req.Seats,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "req: %+v", req)
	}
	resp = &types.JourneyEditResp{}
	_ = copier.Copy(&resp, journeyEditResp)

	return resp, nil
}
