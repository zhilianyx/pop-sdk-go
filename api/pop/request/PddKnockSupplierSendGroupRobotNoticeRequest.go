package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierSendGroupRobotNoticeRequest struct {
	pop.BaseRequest
	GroupRobotSendNoticeReq *PddKnockSupplierSendGroupRobotNoticeRequestGroupRobotSendNoticeReq `json:"group_robot_send_notice_req,omitempty"`
}

func (r *PddKnockSupplierSendGroupRobotNoticeRequest) GetType() string { return "pdd.knock.supplier.send.group.robot.notice" }

func (r *PddKnockSupplierSendGroupRobotNoticeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "group_robot_send_notice_req", r.GroupRobotSendNoticeReq)
	return m
}

type PddKnockSupplierSendGroupRobotNoticeRequestGroupRobotSendNoticeReq struct {
	AtAll *bool `json:"at_all,omitempty"`
	Content *string `json:"content,omitempty"`
	GroupRobotToken *string `json:"group_robot_token,omitempty"`
}
