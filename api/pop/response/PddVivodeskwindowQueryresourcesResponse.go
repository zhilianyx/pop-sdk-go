package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVivodeskwindowQueryresourcesResponse struct {
	pop.PopBaseResponse
	Response *PddVivodeskwindowQueryresourcesResponseResponse `json:"response,omitempty"`
}

type PddVivodeskwindowQueryresourcesResponseResponse struct {
	Code *int64 `json:"code,omitempty"`
	Data []PddVivodeskwindowQueryresourcesResponseResponseDataItem `json:"data,omitempty"`
	Msg *string `json:"msg,omitempty"`
}

type PddVivodeskwindowQueryresourcesResponseResponseDataItem struct {
	ContentId *string `json:"contentId,omitempty"`
	ContentType *int `json:"contentType,omitempty"`
	Cover *string `json:"cover,omitempty"`
	CoverQualityLevel *string `json:"coverQualityLevel,omitempty"`
	Deeplink *string `json:"deeplink,omitempty"`
	Duration *int `json:"duration,omitempty"`
	ExpireTime *int64 `json:"expireTime,omitempty"`
	LikedCount *int64 `json:"likedCount,omitempty"`
	PublishTime *int64 `json:"publishTime,omitempty"`
	SceneTag *string `json:"sceneTag,omitempty"`
	SubCategoryFirst *string `json:"subCategoryFirst,omitempty"`
	ThirdCategoryFirst *string `json:"thirdCategoryFirst,omitempty"`
	Title *string `json:"title,omitempty"`
	UserIcon *string `json:"userIcon,omitempty"`
	UserId *string `json:"userId,omitempty"`
	UserName *string `json:"userName,omitempty"`
	VideoQualityLevel *string `json:"videoQualityLevel,omitempty"`
}
