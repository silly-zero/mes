package material

import (
    "context"
    "matman-backend/app/material/api/internal/logic/errcode"
    "matman-backend/app/material/api/internal/svc"
    "github.com/zeromicro/go-zero/core/logx"
)

type OutboundMaterialLogic struct {
    logx.Logger
    ctx    context.Context
    svcCtx *svc.ServiceContext
}

func NewOutboundMaterialLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OutboundMaterialLogic {
    return &OutboundMaterialLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *OutboundMaterialLogic) OutboundMaterial(code string, qty int) error {
    if qty <= 0 {
        return errcode.ErrBadRequest
    }
    mat, err := l.svcCtx.MaterialRepo.FindByCode(l.ctx, code)
    if err != nil {
        return errcode.ErrMaterialNotFound
    }
    if mat.StockQuantity < qty {
        return errcode.ErrStockNotEnough
    }
    mat.StockQuantity -= qty
    if err := l.svcCtx.MaterialRepo.Update(l.ctx, mat); err != nil {
        return errcode.ErrInternalError
    }
    return nil
}
