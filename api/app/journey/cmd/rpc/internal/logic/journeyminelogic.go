package logic

import (
	"car/common/xerr"
	"context"
	"github.com/Masterminds/squirrel"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
	"time"

	"car/app/journey/cmd/rpc/internal/svc"
	"car/app/journey/cmd/rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type JourneyMineLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewJourneyMineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JourneyMineLogic {
	return &JourneyMineLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *JourneyMineLogic) JourneyMine(in *pb.JourneyMineReq) (*pb.JourneyMineResp, error) {
	// todo: add your logic here and delete this line
	whereBuilder := l.svcCtx.JourneyModel.SelectBuilder().Where(squirrel.Eq{"user_id": in.UserId})
	list, err := l.svcCtx.JourneyModel.FindPageListByIdDESC(l.ctx, whereBuilder, in.LastId, in.PageSize)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "UserId: %d ,err : %v", in.UserId, err)
	}
	var resp []*pb.IndexList
	if len(list) > 0 {
		for _, v := range list {
			typeList := new(pb.IndexList) // 分配内存
			_ = copier.Copy(typeList, v)
			typeList.DepartureTime = v.DepartureTime.Format(time.DateTime)
			typeList.CreatedAt = v.CreatedAt.Format(time.DateTime)
			resp = append(resp, typeList)
		}
	}
	return &pb.JourneyMineResp{
		List: resp,
	}, nil
}
