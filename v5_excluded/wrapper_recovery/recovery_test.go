//go:build ignore
// +build ignore

// v5-excluded (see v5_excluded/README.md) - excluded from v5 builds.


package recovery_test

import (
	"context"
	"testing"

	cli "go.unistack.org/micro-client-grpc/v5"
	jsoncodec "go.unistack.org/micro-codec-json/v5"
	rrouter "go.unistack.org/micro-router-register/v5"
	srv "go.unistack.org/micro-server-grpc/v5"
	recwrapper "go.unistack.org/micro-wrapper-recovery/v5"
	"go.unistack.org/micro/v5/client"
	"go.unistack.org/micro/v5/errors"
	mregister "go.unistack.org/micro/v5/register/memory"
	"go.unistack.org/micro/v5/router"
	"go.unistack.org/micro/v5/server"
)

type Test interface {
	Method(ctx context.Context, in *TestRequest, opts ...client.CallOption) (*TestResponse, error)
}

type TestRequest struct {
	IsPanic bool
}
type TestResponse struct{}

type testHandler struct{}

func (t *testHandler) Method(ctx context.Context, req *TestRequest) (*TestResponse, error) {
	if req.IsPanic {
		panic("panic here")
	}
	return &TestResponse{}, nil
}

func TestRecovery(t *testing.T) {
	// setup
	reg := mregister.NewRegister()

	name := "test"
	id := "id-1234567890"
	version := "1.2.3.4"
	rt := rrouter.NewRouter(router.Register(reg))

	c := cli.NewClient(
		client.Codec("application/grpc+json", jsoncodec.NewCodec()),
		client.Codec("application/json", jsoncodec.NewCodec()),
		client.Router(rt),
	)

	rfn := func(ctx context.Context, req server.Request, rsp interface{}, err error) error {
		return errors.BadRequest("id-1234567890", "handled panic: %v", err)
	}

	s := srv.NewServer(
		server.Codec("application/grpc+json", jsoncodec.NewCodec()),
		server.Codec("application/json", jsoncodec.NewCodec()),
		server.Name(name),
		server.Version(version),
		server.ID(id),
		server.Register(reg),
		server.Hooks(
			server.HookHandler(recwrapper.NewHook(recwrapper.ServerHandlerFunc(rfn)).ServerHandler),
		),
	)

	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	type Test struct {
		*testHandler
	}

	if err := s.Handle(s.NewHandler(&Test{new(testHandler)})); err != nil {
		t.Fatal(err)
	}

	if err := s.Start(); err != nil {
		t.Fatalf("Unexpected error starting server: %v", err)
	}
	defer func() {
		_ = s.Stop()
	}()

	req := c.NewRequest(name, "Test.Method", &TestRequest{IsPanic: true}, client.RequestContentType("application/json"))
	rsp := TestResponse{}

	err := c.Call(context.TODO(), req, &rsp)
	if err == nil {
		t.Fatalf("panic happens, but handler not return err")
	}

	// fmt.Printf("%v\n", err)
}
