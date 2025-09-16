package logic

import (
	"car/app/usercenter/cmd/rpc/internal/svc"
	"car/app/usercenter/cmd/rpc/pb"
	"car/app/usercenter/model"
	"car/common/tool"
	"car/common/xerr"
	"context"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

var ErrUserAlreadyRegisterError = xerr.NewErrMsg("user has been registered")

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *pb.RegisterReq) (*pb.RegisterResp, error) {
	// todo: add your logic here and delete this line

	user, err := l.svcCtx.UserModel.FindOneByMobile(l.ctx, in.Mobile)
	if err != nil && err != model.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "mobile:%s,err:%v", in.Mobile, err)
	}
	if user != nil {
		return nil, errors.Wrapf(ErrUserAlreadyRegisterError, "Register user exists mobile:%s,err:%v", in.Mobile, err)
	}

	//判断用户是否存在，不存在就注册

	l.svcCtx.UserModel.Trans(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		user := &model.User{}
		user.Mobile = in.Mobile
		user.Nickname = tool.Krand(8, tool.KC_RAND_KIND_ALL)
		user.Password = tool.Md5ByString(in.Password)

		insertResult, err := l.svcCtx.UserModel.Insert(ctx, session, user)

		if err != nil {
			return errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "Register db user Insert err:%v,user:%+v", err, user)
		}

		lastId, err := insertResult.LastInsertId()

		if err != nil {
			return errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "Register db user insertResult.LastInsertId err:%v,user:%+v", err, user)
		}
		userAuth := &model.UserAuth{}
		userAuth.AuthKey = in.AuthKey
		userAuth.AuthType = in.AuthType
		userAuth.UserId = lastId
		_, err = l.svcCtx.UserAuthModel.Insert(ctx, session, userAuth)
		if err != nil {
			return errors.Wrapf(xerr.NewErrCode(xerr.DB_ERROR), "Register db user_auth Insert err:%v,userAuth:%v", err, userAuth)
		}
		return nil
	})
	return &pb.RegisterResp{}, nil
}
