package metrics_exporter

import (
	"context"
	"io"
	"testing"

	"github.com/ethpandaops/syncoor/pkg/kurtosis"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// stubKurtosisClient knows one EL and one CL service, without port information.
type stubKurtosisClient struct {
	kurtosis.Client

	clServiceName string
}

func (c stubKurtosisClient) GetServiceEndpoints(context.Context, string) (map[string]*kurtosis.ServiceEndpointInfo, error) {
	return map[string]*kurtosis.ServiceEndpointInfo{
		"el-1-geth":     {ServiceName: "el-1-geth", InternalIP: "172.16.0.2"},
		c.clServiceName: {ServiceName: c.clServiceName, InternalIP: "172.16.0.3"},
	}, nil
}

func (c stubKurtosisClient) GetClientDataVolumes(context.Context, string) (map[string][]kurtosis.VolumeMount, error) {
	return map[string][]kurtosis.VolumeMount{}, nil
}

func TestDiscoverServicesWithNamesConsensusURL(t *testing.T) {
	t.Parallel()

	log := logrus.New()
	log.SetOutput(io.Discard)

	tests := map[string]string{
		"cl-1-lighthouse-geth": "http://172.16.0.3:4000",
		"cl-1-prysm-geth":      "http://172.16.0.3:3500",
		"cl-1-ethlambda-geth":  "http://172.16.0.3:5052",
	}

	for serviceName, want := range tests {
		t.Run(serviceName, func(t *testing.T) {
			t.Parallel()

			discovery := NewServiceDiscovery(stubKurtosisClient{clServiceName: serviceName}, nil, nil, log)

			services, err := discovery.DiscoverServicesWithNames(context.Background(), "test", "el-1-geth", serviceName)
			require.NoError(t, err)
			require.Equal(t, want, discovery.BuildConsensusURL(services))
		})
	}
}
