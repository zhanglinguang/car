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

type JourneyDelLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewJourneyDelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyDelLogic {
	return &JourneyDelLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *JourneyDelLogic) JourneyDel(req *types.JourneyDelReq) (resp *types.JourneyDelResp, err error) {
	// todo: add your logic here and delete this line
	userId := ctxdata.GetUidFromCtx(l.ctx)
	Id, err := strconv.ParseInt(req.Id, 10, 64)
	if err != nil {
		return nil, errors.Wrapf(err, "JourneyDelLogic JourneyDel ParseInt: %+v", req)
	}
	JourneyDelResp, err := l.svcCtx.JourneyCenterRpc.JourneyDel(l.ctx, &journeycenter.JourneyDelReq{
		Id:     Id,
		UserId: userId,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "req: %+v", req)
	}

	_ = copier.Copy(&resp, JourneyDelResp)

	return resp, nil
}
