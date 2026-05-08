package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierSendGroupRobotMessageRequest struct {
	pop.BaseRequest
	GroupRobotSendMsgReq *PddKnockSupplierSendGroupRobotMessageRequestGroupRobotSendMsgReq `json:"group_robot_send_msg_req,omitempty"`
}

func (r *PddKnockSupplierSendGroupRobotMessageRequest) GetType() string { return "pdd.knock.supplier.send.group.robot.message" }

func (r *PddKnockSupplierSendGroupRobotMessageRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "group_robot_send_msg_req", r.GroupRobotSendMsgReq)
	return m
}

type PddKnockSupplierSendGroupRobotMessageRequestGroupRobotSendMsgReq struct {
	AtAll *string `json:"at_all,omitempty"`
	Content *string `json:"content,omitempty"`
	GroupRobotToken *string `json:"group_robot_token,omitempty"`
	MsgType *string `json:"msg_type,omitempty"`
	KnockIds []*string `json:"knock_ids,omitempty"`
}
