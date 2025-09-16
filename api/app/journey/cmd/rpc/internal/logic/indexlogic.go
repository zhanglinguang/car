package logic

import (
	"car/app/journey/cmd/rpc/internal/svc"
	"car/app/journey/cmd/rpc/pb"
	"car/common/xerr"
	"context"
	"github.com/Masterminds/squirrel"
	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"time"
)

type IndexLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IndexLogic {
	return &IndexLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *IndexLogic) Index(in *pb.IndexReq) (*pb.IndexResp, error) {
	// todo: add your logic here and delete this line
	whereBuilder := l.svcCtx.JourneyModel.SelectBuilder().
		Where(squirrel.Eq{"type": in.Type}).
		Where(squirrel.Gt{"departure_time": time.Now()})
	list, err := l.svcCtx.JourneyModel.FindPageListByIdDESC(l.ctx, whereBuilder, in.LastId, in.PageSize)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "type: %d ,err : %v", in.Type, err)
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

	return &pb.IndexResp{
		List: resp,
	}, nil
}
