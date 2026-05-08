package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddSurveyQuerySpecialSurveyResponse struct {
	pop.PopBaseResponse
	Response *PddSurveyQuerySpecialSurveyResponseResponse `json:"response,omitempty"`
}

type PddSurveyQuerySpecialSurveyResponseResponse struct {
	Result *PddSurveyQuerySpecialSurveyResponseResponseResult `json:"result,omitempty"`
}

type PddSurveyQuerySpecialSurveyResponseResponseResult struct {
	AnswerList []PddSurveyQuerySpecialSurveyResponseResponseResultAnswerListItem `json:"answerList,omitempty"`
}

type PddSurveyQuerySpecialSurveyResponseResponseResultAnswerListItem struct {
	AnswerContent *string `json:"answerContent,omitempty"`
	QuestionContent *string `json:"questionContent,omitempty"`
}
