package logic

import (
	"context"

	"github.com/Dawanyezhi/my-go-im/user/rpc/internal/svc"
	"github.com/Dawanyezhi/my-go-im/user/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取用户信息
func (l *GetUserLogic) GetUser(in *user.GetUserReq) (*user.GetUserResp, error) {
	if queryUser, ok := Users[in.Id]; ok {
		return &user.GetUserResp{
			Id:   queryUser.Id,
			Name: queryUser.Name,
		}, nil
	}
	return nil, nil
}
