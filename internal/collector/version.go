package collector

import (
	"context"
	"fmt"
)

// GetVersion retrieves the Kubernetes cluster version.
func (kc *KubeCollector) GetVersion(ctx context.Context) (*ClusterInfo, error) {
	sv, err := kc.clientset.Discovery().ServerVersion()
	if err != nil {
		return nil, fmt.Errorf("getting server version: %w", err)
	}

	return &ClusterInfo{
		Version:    fmt.Sprintf("%s.%s", sv.Major, sv.Minor),
		Platform:   sv.Platform,
		GitVersion: sv.GitVersion,
	}, nil
}
