package handler

import (
	"context"
	"net/http"

	httpsrv "go.unistack.org/micro-server-http/v5"
	pb "go.unistack.org/micro-tests/client/http/proto"
)

type GithubHandler struct{}

func NewGithubHandler() *GithubHandler {
	return &GithubHandler{}
}

func (h *GithubHandler) LookupUser(ctx context.Context, req *pb.LookupUserReq) (*pb.LookupUserRsp, error) {
	rsp := &pb.LookupUserRsp{}
	if req.GetUsername() == "" || req.GetUsername() != "vtolstov" {
		httpsrv.SetResponseStatusCode(ctx, http.StatusBadRequest)
		return nil, httpsrv.SetError(&pb.Error{Message: "name is not correct"})
	}
	rsp.Name = "Vasiliy Tolstov"
	httpsrv.SetResponseStatusCode(ctx, http.StatusOK)
	return rsp, nil
}
