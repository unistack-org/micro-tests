package grpc_test

import (
	"context"
	"testing"

	gclient "go.unistack.org/micro-client-grpc/v5"
	//	protocodec "go.unistack.org/micro-codec-proto/v5"
	protocodec "go.unistack.org/micro-codec-segmentio/v5/proto"
	regRouter "go.unistack.org/micro-router-register/v5"
	gserver "go.unistack.org/micro-server-grpc/v5"
	gpb "go.unistack.org/micro-tests/codec/segmentio/proto"
	"go.unistack.org/micro/v5/client"
	"go.unistack.org/micro/v5/errors"
	mregister "go.unistack.org/micro/v5/register/memory"
	"go.unistack.org/micro/v5/router"
	"go.unistack.org/micro/v5/server"
)

type testServer struct{}

func (g *testServer) Call(ctx context.Context, req *gpb.Request) (*gpb.Response, error) {
	if req.Name == "Error" {
		return nil, &errors.Error{ID: "id", Code: 99, Detail: "detail"}
	}
	return &gpb.Response{Msg: "Hello " + req.Name}, nil
}

func TestGRPCServer(t *testing.T) {
	var err error

	r := mregister.NewRegister()
	s := gserver.NewServer(
		server.Codec("application/grpc+proto", protocodec.NewCodec()),
		server.Codec("application/grpc", protocodec.NewCodec()),
		server.Address("127.0.0.1:0"),
		server.Register(r),
		server.Name("helloworld"),
	)
	// create router
	rtr := regRouter.NewRouter(router.Register(r))

	h := &testServer{}
	err = gpb.RegisterTestServer(s, h)
	if err != nil {
		t.Fatalf("can't register handler: %v", err)
	}

	if err = s.Init(); err != nil {
		t.Fatal(err)
	}

	if err = s.Start(); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err = s.Stop(); err != nil {
			t.Fatal(err)
		}
	}()

	// create client
	c := gclient.NewClient(
		client.Codec("application/grpc+proto", protocodec.NewCodec()),
		client.Codec("application/grpc", protocodec.NewCodec()),
		client.Router(rtr),
		client.Register(r),
	)

	testMethods := []string{
		"Test.Call",
	}

	for _, method := range testMethods {
		req := c.NewRequest("helloworld", method, &gpb.Request{
			Name: "John",
		})

		rsp := &gpb.Response{}

		err = c.Call(context.TODO(), req, rsp)
		if err != nil {
			t.Fatalf("method: %s err: %v", method, err)
		}

		if rsp.Msg != "Hello John" {
			t.Fatalf("Got unexpected response %v", rsp.Msg)
		}
	}

	//rsp := rpb.ServerReflectionResponse{}
	//req := c.NewRequest("helloworld", "Test.ServerReflectionInfo", &rpb.ServerReflectionRequest{}, client.StreamingRequest())
	//if err := c.Call(context.TODO(), req, &rsp); err != nil {
	//	t.Fatal(err)
	//}

	//	select {}
}
