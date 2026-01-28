// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/Dawanyezhi/my-go-im/user/api/internal/svc"
	"github.com/Dawanyezhi/my-go-im/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserLogic) GetUser(req *types.GetUserReq) (resp *types.GetUserResp, err error) {
	if queryUser, ok := svc.Users[req.Id]; ok {
		return &types.GetUserResp{
			Id:   queryUser.Id,
			Name: queryUser.Name,
		}, nil
	}

	return nil, nil
}
