package broker_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	kg "github.com/twmb/franz-go/pkg/kgo"
	kgo "go.unistack.org/micro-broker-kgo/v5"
	jsoncodec "go.unistack.org/micro-codec-json/v5"
	"go.unistack.org/micro/v5/broker"
	"go.unistack.org/micro/v5/logger"
	"go.unistack.org/micro/v5/metadata"
)

var (
	msgcnt    = int64(60000)
	group     = "33"
	prefill   = true
	subtopic  = "subtest"
	pubtopic  = "pubtest"
	rateRecs  int64
	rateBytes int64
)

// subbm and pubbm are concrete v5 broker messages. The v5 kgo broker only
// publishes its own *kgoMessage type, so they are built inside TestKgo via
// b.NewMessage once the broker is initialised.
var (
	subbm broker.Message
	pubbm broker.Message
)

func printRate() {
	recs := atomic.SwapInt64(&rateRecs, 0)
	bytes := atomic.SwapInt64(&rateBytes, 0)
	fmt.Printf("%0.2f MiB/s; %0.2fk records/s\n", float64(bytes)/(1024*1024), float64(recs)/1000)
}

func TestKgo(t *testing.T) {
	if tr := os.Getenv("INTEGRATION_TESTS"); len(tr) > 0 {
		return
		// t.Skip()
	}

	_ = logger.DefaultLogger.Init(logger.WithLevel(logger.TraceLevel))
	ctx := context.Background()

	var addrs []string
	if addr := os.Getenv("BROKER_ADDRS"); len(addr) == 0 {
		addrs = []string{"172.18.0.201:29091", "172.18.0.202:29092", "172.18.0.203:29093"}
	} else {
		addrs = strings.Split(addr, ",")
	}

	jc := jsoncodec.NewCodec()
	b := kgo.NewBroker(
		broker.Codec(jc.String(), jc),
		broker.ContentType(jc.String()),
		broker.Addrs(addrs...),
		kgo.CommitInterval(5*time.Second),
		kgo.Options(kg.ClientID("test"), kg.FetchMaxBytes(1*1024*1024)),
	)
	if err := b.Init(); err != nil {
		t.Fatal(err)
	}

	if err := b.Connect(ctx); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := b.Disconnect(ctx); err != nil {
			t.Fatal(err)
		}
	}()

	// Build the shared messages through the broker so they are the concrete
	// *kgoMessage type the v5 kgo Publish accepts (it skips any other type).
	{
		var err error
		subbm, err = b.NewMessage(ctx,
			metadata.NewWithMetadata(map[string]string{"hkey": "hval", metadata.HeaderTopic: subtopic}),
			`"bodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybody"`)
		if err != nil {
			t.Fatal(err)
		}

		pubbm, err = b.NewMessage(ctx,
			metadata.NewWithMetadata(map[string]string{"hkey": "hval", metadata.HeaderTopic: pubtopic}),
			`"bodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybodybody"`)
		if err != nil {
			t.Fatal(err)
		}
	}

	if prefill {
		msgs := make([]broker.Message, 0, msgcnt)
		for i := int64(0); i < msgcnt; i++ {
			msgs = append(msgs, subbm)
		}

		if err := b.Publish(ctx, subtopic, msgs...); err != nil {
			t.Fatal(err)
		}
	}

	done := make(chan bool, 1)
	idx := int64(0)

	fn := func(m broker.Message) error {
		atomic.AddInt64(&idx, 1)
		time.Sleep(20 * time.Millisecond)
		if err := b.Publish(ctx, pubtopic, pubbm); err != nil {
			return err
		}
		atomic.AddInt64(&rateRecs, 1)
		atomic.AddInt64(&rateBytes, int64(len(m.Body())))
		return m.Ack()
	}

	sub, err := b.Subscribe(ctx, subtopic, fn,
		broker.SubscribeAutoAck(true),
		broker.SubscribeGroup(group),
		broker.SubscribeBodyOnly(true))
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := sub.Unsubscribe(ctx); err != nil {
			t.Fatal(err)
		}
	}()

	// ticker := time.NewTicker(10 * time.Second)
	// defer ticker.Stop()

	pticker := time.NewTicker(1 * time.Second)
	defer pticker.Stop()

	go func() {
		for {
			select {
			case <-pticker.C:
				printRate()
				if prc := atomic.LoadInt64(&idx); prc == msgcnt {
					close(done)
				}
				//	case <-ticker.C:
				//		close(done)
			}
		}
	}()

	<-done
}
