package journey

import (
	"car/app/journey/cmd/api/internal/svc"
	"car/app/journey/cmd/api/internal/types"
	"car/app/journey/cmd/rpc/journeycenter"
	"context"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"strconv"
)

type IndexLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IndexLogic {
	return &IndexLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *IndexLogic) Index(req *types.JourneyIndexReq) (resp *types.JourneyIndexResp, err error) {
	// todo: add your logic here and delete this line
	//time.Sleep(time.Second * 10)
	LastId, err := strconv.ParseInt(req.LastId, 10, 64)
	if err != nil && LastId != 0 {
		return nil, errors.Wrapf(err, "IndexLogic Index ParseInt: %+v", req)
	}
	IndexListsResp, err := l.svcCtx.JourneyCenterRpc.Index(l.ctx, &journeycenter.IndexReq{
		LastId:   LastId,
		Type:     req.Type,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "IndexLogic Index publishResp: %+v", req)
	}

	resp = &types.JourneyIndexResp{}
	for _, item := range IndexListsResp.List {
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
