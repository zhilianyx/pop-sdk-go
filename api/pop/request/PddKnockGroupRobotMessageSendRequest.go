package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockGroupRobotMessageSendRequest struct {
	pop.BaseRequest
	Content *string `json:"content,omitempty"`
	Tokens []*string `json:"tokens,omitempty"`
}

func (r *PddKnockGroupRobotMessageSendRequest) GetType() string { return "pdd.knock.group.robot.message.send" }

func (r *PddKnockGroupRobotMessageSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "content", r.Content)
	pop.SetParam(m, "tokens", r.Tokens)
	return m
}
