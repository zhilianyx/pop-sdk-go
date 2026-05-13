package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSpuGetResponse struct {
	pop.PopBaseResponse
	SpuGetResponse *PddGoodsSpuGetResponseSpuGetResponse `json:"spu_get_response,omitempty"`
}

type PddGoodsSpuGetResponseSpuGetResponse struct {
	BindProp []PddGoodsSpuGetResponseSpuGetResponseBindPropItem `json:"bind_prop,omitempty"`
	CarouselGallery []*string `json:"carousel_gallery,omitempty"`
	CatId *int64 `json:"cat_id,omitempty"`
	DetailGallery []*string `json:"detail_gallery,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	KeyProp []PddGoodsSpuGetResponseSpuGetResponseKeyPropItem `json:"key_prop,omitempty"`
	PreTitle *string `json:"pre_title,omitempty"`
	SaleProp []PddGoodsSpuGetResponseSpuGetResponseSalePropItem `json:"sale_prop,omitempty"`
	SpuName *string `json:"spu_name,omitempty"`
}

type PddGoodsSpuGetResponseSpuGetResponseBindPropItem struct {
	Pname *string `json:"pname,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddGoodsSpuGetResponseSpuGetResponseKeyPropItem struct {
	Pname *string `json:"pname,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}

type PddGoodsSpuGetResponseSpuGetResponseSalePropItem struct {
	GroupId *int `json:"group_id,omitempty"`
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	Pname *string `json:"pname,omitempty"`
	RefPid *int64 `json:"ref_pid,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	ValueUnit *string `json:"value_unit,omitempty"`
	Value *string `json:"value,omitempty"`
	Vid *int64 `json:"vid,omitempty"`
}
