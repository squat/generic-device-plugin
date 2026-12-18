// Copyright 2026 the generic-device-plugin authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package deviceplugin

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-kit/log"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"github.com/squat/generic-device-plugin/absolute"
)

type fakeListAndWatchServer struct {
	grpc.ServerStream
	ctx context.Context
	ch  chan *v1beta1.ListAndWatchResponse
}

func (s *fakeListAndWatchServer) Context() context.Context {
	return s.ctx
}

func (s *fakeListAndWatchServer) Send(res *v1beta1.ListAndWatchResponse) error {
	s.ch <- res
	return nil
}

func TestListAndWatchStopsWhenStreamIsDone(t *testing.T) {
	ds := &DeviceSpec{
		Name: "serial",
		Groups: []*Group{
			{
				Paths: []*Path{
					{
						Path: "/dev/ttyUSB*",
					},
				},
			},
		},
	}
	ds.Default()
	gp := &GenericPlugin{
		ds:          ds,
		devices:     make(map[string]device),
		logger:      log.NewNopLogger(),
		fs:          absolute.New(fstest.MapFS{"dev/ttyUSB0": {}}, "/"),
		deviceGauge: prometheus.NewGauge(prometheus.GaugeOpts{Name: "test"}),
	}

	// Run two streams against the same plugin, like the stream
	// from before a kubelet restart and the one from after it.
	streams := make([]*fakeListAndWatchServer, 2)
	errs := make([]chan error, len(streams))
	cancels := make([]context.CancelFunc, len(streams))
	for i := range streams {
		var ctx context.Context
		ctx, cancels[i] = context.WithCancel(context.Background())
		defer cancels[i]()
		streams[i] = &fakeListAndWatchServer{ctx: ctx, ch: make(chan *v1beta1.ListAndWatchResponse, 1)}
		errs[i] = make(chan error, 1)
		go func(s *fakeListAndWatchServer, errCh chan error) {
			errCh <- gp.ListAndWatch(&v1beta1.Empty{}, s)
		}(streams[i], errs[i])
	}

	for i, s := range streams {
		res := <-s.ch
		if len(res.Devices) != 1 {
			t.Errorf("stream %d: expected 1 device; got %d", i, len(res.Devices))
		}
		cancels[i]()
		select {
		case err := <-errs[i]:
			if err != nil {
				t.Errorf("stream %d: expected no error; got %v", i, err)
			}
		case <-time.After(time.Second):
			t.Fatalf("stream %d: ListAndWatch did not return after its stream was done", i)
		}
	}
}
