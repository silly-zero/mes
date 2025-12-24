package material

import (
    "context"
    "matman-backend/app/material/api/internal/logic/errcode"
    "matman-backend/app/material/api/internal/svc"
    "github.com/zeromicro/go-zero/core/logx"
)

type InboundMaterialLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewInboundMaterialLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InboundMaterialLogic {
    return &InboundMaterialLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InboundMaterialLogic) InboundMaterial(code string, qty int) error {
    if qty <= 0 {
        return errcode.ErrBadRequest
    }
    mat, err := l.svcCtx.MaterialRepo.FindByCode(l.ctx, code)
    if err != nil {
        return errcode.ErrMaterialNotFound
    }
    mat.StockQuantity += qty
    if err := l.svcCtx.MaterialRepo.Update(l.ctx, mat); err != nil {
        return errcode.ErrInternalError
    }
    return nil
}
