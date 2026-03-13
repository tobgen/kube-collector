package collector

import (
	"context"
	"io"
	"log"
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// DebugLog is the logger for diagnostic output. Defaults to discard.
var DebugLog = log.New(io.Discard, "", 0)

// EnableDebugLog sets up debug logging to a file.
func EnableDebugLog(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	DebugLog = log.New(f, "", log.LstdFlags)
	return nil
}

// Collector defines the interface for gathering cluster data.
type Collector interface {
	GetVersion(ctx context.Context) (*ClusterInfo, error)
	GetNodes(ctx context.Context) ([]NodeInfo, error)
	GetHelmReleases(ctx context.Context, namespaces []string, noSDK bool) ([]HelmRelease, error)
	GetWorkloads(ctx context.Context, namespaces []string) ([]WorkloadInfo, error)
}

// KubeCollector implements Collector using client-go and the Helm SDK.
type KubeCollector struct {
	clientset   kubernetes.Interface
	contextName string
	kubeconfig  string
}

// NewKubeCollector creates a collector for the given kubeconfig context.
func NewKubeCollector(contextName string) (*KubeCollector, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{
		CurrentContext: contextName,
	}
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)

	restConfig, err := kubeConfig.ClientConfig()
	if err != nil {
		return nil, err
	}

	// Set reasonable timeouts.
	restConfig.Timeout = 10_000_000_000 // 10 seconds

	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, err
	}

	// Resolve kubeconfig path for Helm.
	kubeconfigPath := ""
	if paths := loadingRules.GetLoadingPrecedence(); len(paths) > 0 {
		kubeconfigPath = paths[0]
	}

	return &KubeCollector{
		clientset:   clientset,
		contextName: contextName,
		kubeconfig:  kubeconfigPath,
	}, nil
}
