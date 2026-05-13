package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierSendRobotMessageRequest struct {
	pop.BaseRequest
	SupplierSendRobotMsgReq *PddKnockSupplierSendRobotMessageRequestSupplierSendRobotMsgReq `json:"supplier_send_robot_msg_req,omitempty"`
}

func (r *PddKnockSupplierSendRobotMessageRequest) GetType() string { return "pdd.knock.supplier.send.robot.message" }

func (r *PddKnockSupplierSendRobotMessageRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "supplier_send_robot_msg_req", r.SupplierSendRobotMsgReq)
	return m
}

type PddKnockSupplierSendRobotMessageRequestSupplierSendRobotMsgReq struct {
	ContentJsonBody *string `json:"content_json_body,omitempty"`
	EncryptUuidList []*string `json:"encrypt_uuid_list,omitempty"`
	MsgType *string `json:"msg_type,omitempty"`
	RobotName *string `json:"robot_name,omitempty"`
	SendMsgId *string `json:"send_msg_id,omitempty"`
}
