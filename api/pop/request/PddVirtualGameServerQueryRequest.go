package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVirtualGameServerQueryRequest struct {
	pop.BaseRequest
	GoodsConfigCode *string `json:"goods_config_code,omitempty"`
}

func (r *PddVirtualGameServerQueryRequest) GetType() string { return "pdd.virtual.game.server.query" }

func (r *PddVirtualGameServerQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_config_code", r.GoodsConfigCode)
	return m
}
