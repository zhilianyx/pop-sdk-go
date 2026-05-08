package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsRoleGetRequest struct {
	pop.BaseRequest
}

func (r *PddFdsRoleGetRequest) GetType() string { return "pdd.fds.role.get" }

func (r *PddFdsRoleGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
