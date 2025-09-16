package journey

import (
	"car/app/journey/cmd/rpc/journeycenter"
	"car/common/ctxdata"
	"context"
	"github.com/pkg/errors"
	"strconv"

	"car/app/journey/cmd/api/internal/svc"
	"car/app/journey/cmd/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type JourneyMineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewJourneyMineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyMineLogic {
	return &JourneyMineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *JourneyMineLogic) JourneyMine(req *types.JourneyMineReq) (resp *types.JourneyMineResp, err error) {
	// todo: add your logic here and delete this line
	userId := ctxdata.GetUidFromCtx(l.ctx)
	LastId, err := strconv.ParseInt(req.LastId, 10, 64)
	if err != nil {
		return nil, errors.Wrapf(err, "JourneyMineLogic JourneyMine ParseInt: %+v", req)
	}
	journeyMineResp, err := l.svcCtx.JourneyCenterRpc.JourneyMine(l.ctx, &journeycenter.JourneyMineReq{
		UserId:   userId,
		LastId:   LastId,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "req: %+v", req)
	}

	resp = &types.JourneyMineResp{}
	for _, item := range journeyMineResp.List {
		listItem := types.JourneyList{
			Id:            strconv.FormatInt(item.Id, 10),
			Type:          item.Type,
			Avatar:        item.Avatar,
			Username:      item.Username,
			Departure:     item.Departure,
			Destination:   item.Destination,
			Seats:         item.Seats,
			Remark:        item.Remark,
			Views:         item.Views,
			DepartureTime: item.DepartureTime,
			CreatedAt:     item.CreatedAt,
		}
		resp.List = append(resp.List, listItem)
	}

	return resp, nil
}
