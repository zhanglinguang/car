package journey

import (
	"car/app/journey/cmd/rpc/journeycenter"
	"car/common/ctxdata"
	"context"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"

	"car/app/journey/cmd/api/internal/svc"
	"car/app/journey/cmd/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishLogic {
	return &PublishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishLogic) Publish(req *types.JourneyPublishReq) (resp *types.JourneyPublishResp, err error) {
	// todo: add your logic here and delete this line
	userId := ctxdata.GetUidFromCtx(l.ctx)
	publishResp, err := l.svcCtx.JourneyCenterRpc.Publish(l.ctx, &journeycenter.PublishReq{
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

	resp = &types.JourneyPublishResp{}
	_ = copier.Copy(&resp, publishResp)

	return resp, nil
}
