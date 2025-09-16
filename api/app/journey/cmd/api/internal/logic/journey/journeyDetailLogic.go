package journey

import (
	"car/app/journey/cmd/api/internal/svc"
	"car/app/journey/cmd/api/internal/types"
	"car/app/journey/cmd/rpc/journeycenter"
	"context"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
)

type JourneyDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewJourneyDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyDetailLogic {
	return &JourneyDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *JourneyDetailLogic) JourneyDetail(req *types.JourneyDetailReq) (resp *types.JourneyDetailResp, err error) {
	// todo: add your logic here and delete this line

	Id, err := strconv.ParseInt(req.Id, 10, 64)
	if err != nil {
		return nil, errors.Wrapf(err, "JourneyDetailLogic JourneyDetail ParseInt: %+v", req)
	}
	JourneyDetailResp, err := l.svcCtx.JourneyCenterRpc.JourneyDetail(l.ctx, &journeycenter.JourneyDetailReq{
		Id: Id,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "req: %+v", req)
	}

	resp = &types.JourneyDetailResp{}
	_ = copier.Copy(resp, JourneyDetailResp)
	resp.Id = strconv.FormatInt(JourneyDetailResp.Id, 10)
	return resp, nil
}
