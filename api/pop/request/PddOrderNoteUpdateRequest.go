package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderNoteUpdateRequest struct {
	pop.BaseRequest
	Note *string `json:"note,omitempty"`
	Tag *int `json:"tag,omitempty"`
	TagName *string `json:"tag_name,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderNoteUpdateRequest) GetType() string { return "pdd.order.note.update" }

func (r *PddOrderNoteUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "note", r.Note)
	pop.SetParam(m, "tag", r.Tag)
	pop.SetParam(m, "tag_name", r.TagName)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
