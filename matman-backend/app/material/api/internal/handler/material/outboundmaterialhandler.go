package material

import (
    "net/http"

    "matman-backend/app/material/api/internal/logic/material"
    "matman-backend/app/material/api/internal/svc"
    "matman-backend/app/material/api/internal/types"
    "matman-backend/common/utils/response"

    "github.com/zeromicro/go-zero/rest/httpx"
)

type stockOutReq struct {
    Code     string `path:"code"`
    Quantity int    `json:"quantity"`
}

func OutboundMaterialHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req stockOutReq
        if err := httpx.Parse(r, &req); err != nil {
            response.ClientError(r.Context(), w, response.RequestError, err.Error())
            return
        }
        l := material.NewOutboundMaterialLogic(r.Context(), svcCtx)
        if err := l.OutboundMaterial(req.Code, req.Quantity); err != nil {
            response.LogicError(r.Context(), w, err)
        } else {
            response.Ok(r.Context(), w, types.GeneralSuccessResponse{Success: true})
        }
    }
}
