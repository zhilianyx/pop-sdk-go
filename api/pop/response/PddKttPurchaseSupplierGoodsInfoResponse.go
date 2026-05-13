package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseSupplierGoodsInfoResponse struct {
	pop.PopBaseResponse
	Response *PddKttPurchaseSupplierGoodsInfoResponseResponse `json:"response,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttPurchaseSupplierGoodsInfoResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResult struct {
	Result []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItem `json:"result,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItem struct {
	BrandInfo *PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemBrandInfo `json:"brand_info,omitempty"`
	CategoryInfo *PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemCategoryInfo `json:"category_info,omitempty"`
	CreateTime *string `json:"create_time,omitempty"`
	DetailGallery []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemDetailGalleryItem `json:"detail_gallery,omitempty"`
	ExclusivePriceUserInfoList []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemExclusivePriceUserInfoListItem `json:"exclusive_price_user_info_list,omitempty"`
	GoodsDesc *string `json:"goods_desc,omitempty"`
	GoodsFrontStatus *int `json:"goods_front_status,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsPropertyInfo []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemGoodsPropertyInfoItem `json:"goods_property_info,omitempty"`
	IsCommissionRestrict *bool `json:"is_commission_restrict,omitempty"`
	IsPriceRestrict *bool `json:"is_price_restrict,omitempty"`
	RefuseReason *string `json:"refuse_reason,omitempty"`
	RestrictCommission *int `json:"restrict_commission,omitempty"`
	SkuList []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemSkuListItem `json:"sku_list,omitempty"`
	VideoInfo []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemVideoInfoItem `json:"video_info,omitempty"`
	VisibleType *int `json:"visible_type,omitempty"`
	VisibleUserInfoList []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemVisibleUserInfoListItem `json:"visible_user_info_list,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemBrandInfo struct {
	BrandLogo *string `json:"brand_logo,omitempty"`
	BrandName *string `json:"brand_name,omitempty"`
	BrandSn *string `json:"brand_sn,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemCategoryInfo struct {
	CategoryId *int `json:"category_id,omitempty"`
	CategoryName *string `json:"category_name,omitempty"`
	DefaultPropertyInfo []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemCategoryInfoDefaultPropertyInfoItem `json:"default_property_info,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemCategoryInfoDefaultPropertyInfoItem struct {
	IsRequired *bool `json:"is_required,omitempty"`
	Name *string `json:"name,omitempty"`
	Values []*string `json:"values,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemDetailGalleryItem struct {
	CoverUrl *string `json:"cover_url,omitempty"`
	Type *int `json:"type,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemExclusivePriceUserInfoListItem struct {
	Avatar *string `json:"avatar,omitempty"`
	NickName *string `json:"nick_name,omitempty"`
	UserNo *string `json:"user_no,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemGoodsPropertyInfoItem struct {
	IsRequired *bool `json:"is_required,omitempty"`
	Name *string `json:"name,omitempty"`
	Values []*string `json:"values,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemSkuListItem struct {
	ExclusivePrice *int64 `json:"exclusive_price,omitempty"`
	ExternalSkuId *string `json:"external_sku_id,omitempty"`
	GroupPrice *int64 `json:"group_price,omitempty"`
	Price *int64 `json:"price,omitempty"`
	QuantityType *int `json:"quantity_type,omitempty"`
	RemainQuantity *int64 `json:"remain_quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SoldQuantity *int64 `json:"sold_quantity,omitempty"`
	SpecList []PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemSkuListItemSpecListItem `json:"spec_list,omitempty"`
	Status *int `json:"status,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
	TotalQuantity *int64 `json:"total_quantity,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemSkuListItemSpecListItem struct {
	Name *string `json:"name,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemVideoInfoItem struct {
	CoverUrl *string `json:"cover_url,omitempty"`
	Type *int `json:"type,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddKttPurchaseSupplierGoodsInfoResponseResponseResultResultItemVisibleUserInfoListItem struct {
	Avatar *string `json:"avatar,omitempty"`
	NickName *string `json:"nick_name,omitempty"`
	UserNo *string `json:"user_no,omitempty"`
}
