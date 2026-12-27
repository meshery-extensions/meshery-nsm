package nsm

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshery-adapter-library/common"
	adapterconfig "github.com/layer5io/meshery-adapter-library/config"
	"github.com/layer5io/meshery-adapter-library/meshes"
	"github.com/layer5io/meshery-adapter-library/status"
	internalconfig "github.com/layer5io/meshery-nsm/internal/config"
	"github.com/layer5io/meshkit/logger"
	"github.com/layer5io/meshkit/utils/events"
)

// fixedOperations is a config that only holds the operations.
type fixedOperations struct {
	adapterconfig.Handler
	operations adapter.Operations
}

func (f fixedOperations) GetObject(_ string, result interface{}) error {
	*result.(*adapter.Operations) = f.operations
	return nil
}

// When GitHub cannot be reached at startup there is no version to install. That
// used to crash the whole adapter instead of failing the one operation.
func TestApplyOperationWithoutVersions(t *testing.T) {
	log, err := logger.New("nsm test", logger.Options{Format: logger.SyslogLogFormat})
	if err != nil {
		t.Fatal(err)
	}
	for operation, summary := range map[string]string{
		internalconfig.NSMMeshOperation:             "NSM service mesh",
		internalconfig.NSMICMPResponderSampleApp:    "ICMP Responder application",
		internalconfig.NSMVPPICMPResponderSampleApp: "VPP ICMP Responder application",
		internalconfig.NSMVPMSampleApp:              "VPN application",
	} {
		for _, isDel := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s delete=%t", operation, isDel), func(t *testing.T) {
				streamer := events.NewEventStreamer()
				received := make(chan interface{}, 1)
				streamer.Subscribe(received)
				appName := strings.TrimSuffix(summary, " application")
				want := "Error while " + status.Installing + " " + summary
				if isDel {
					want = "Error while " + status.Removing + " " + summary
				}
				mesh := &Mesh{Adapter: adapter.Adapter{
					Config: fixedOperations{operations: adapter.Operations{
						internalconfig.NSMMeshOperation: &adapter.Operation{Versions: []adapter.Version{}},
						operation:                       &adapter.Operation{AdditionalProperties: map[string]string{common.ServiceName: appName}},
					}},
					Log:           log,
					EventStreamer: streamer,
				}}

				if err := mesh.ApplyOperation(context.Background(), adapter.OperationRequest{OperationName: operation, IsDeleteOperation: isDel}); err != nil {
					t.Fatal(err)
				}
				select {
				case got := <-received:
					event, ok := got.(*meshes.EventsResponse)
					if !ok {
						t.Fatalf("unexpected event %T", got)
					}
					if event.Summary != want {
						t.Errorf("summary = %q, want %q", event.Summary, want)
					}
					if event.ErrorCode != ErrFetchNSMVersionsCode {
						t.Errorf("error code = %q, want %q", event.ErrorCode, ErrFetchNSMVersionsCode)
					}
				case <-time.After(30 * time.Second):
					t.Fatal("no event received")
				}
			})
		}
	}
}

func TestNSMVersionIsTheFirstOne(t *testing.T) {
	version, err := nsmVersion(adapter.Operations{
		internalconfig.NSMMeshOperation: &adapter.Operation{Versions: []adapter.Version{"0.2.0", "0.1.0"}},
	})
	if err != nil || version != "0.2.0" {
		t.Errorf("nsmVersion = %q, %v, want 0.2.0", version, err)
	}
}
