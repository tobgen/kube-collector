package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

// Config is the top-level application configuration.
type Config struct {
	RefreshSeconds int              `yaml:"refreshSeconds"`
	Namespaces     []string         `yaml:"namespaces"`
	NoHelmSDK      bool             `yaml:"noHelmSDK"`
	Contexts       []ContextConfig  `yaml:"contexts"`
	Resolved       []ResolvedContext `yaml:"-"`
}

// ContextConfig represents a cluster context from the config file.
type ContextConfig struct {
	Name       string   `yaml:"name"`
	Label      string   `yaml:"label"`
	Group      string   `yaml:"group"`
	Namespaces []string `yaml:"namespaces"`
}

// ResolvedContext is a fully resolved context ready for collection.
type ResolvedContext struct {
	Name       string
	Label      string
	Group      string
	Namespaces []string
}

// Flags holds CLI flag values.
type Flags struct {
	Contexts    []string
	AllContexts bool
	ConfigFile  string
	Debug       bool
	NoHelmSDK   bool
}

// Load resolves the final configuration by merging the config file,
// kubeconfig contexts, and CLI flags. Priority: flags > config file > current context.
func Load(flags Flags) (*Config, error) {
	cfg := &Config{
		RefreshSeconds: 60,
		Namespaces:     []string{""},
	}

	// Load config file if it exists.
	cfgPath, err := resolveConfigPath(flags.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("invalid config path: %w", err)
	}
	if cfgPath != "" {
		if data, err := os.ReadFile(cfgPath); err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("parsing config file %s: %w", cfgPath, err)
			}
		}
	}

	// Load kubeconfig.
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	kubeConfig, err := loadingRules.Load()
	if err != nil {
		return nil, err
	}

	// CLI flag overrides config file.
	if flags.NoHelmSDK {
		cfg.NoHelmSDK = true
	}

	// Resolve contexts based on priority.
	cfg.Resolved = resolveContexts(flags, cfg, kubeConfig)
	return cfg, nil
}

// resolveConfigPath validates and resolves the config file path.
// Returns "" if no config file should be loaded.
func resolveConfigPath(flagPath string) (string, error) {
	if flagPath != "" {
		// User-supplied path: resolve to absolute and verify it's a regular file.
		abs, err := filepath.Abs(flagPath)
		if err != nil {
			return "", fmt.Errorf("resolving path %q: %w", flagPath, err)
		}
		// Verify the file exists and is a regular file (not a directory or device).
		info, err := os.Stat(abs)
		if err != nil {
			if os.IsNotExist(err) {
				return "", fmt.Errorf("config file not found: %s", abs)
			}
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("config path is not a regular file: %s", abs)
		}
		return abs, nil
	}

	// Default path: ~/.kube-collector.yaml (skip silently if missing).
	home, err := os.UserHomeDir()
	if err != nil {
		return "", nil
	}
	defaultPath := filepath.Join(home, ".kube-collector.yaml")
	if _, err := os.Stat(defaultPath); err != nil {
		return "", nil // Missing default config is fine.
	}
	return defaultPath, nil
}

func resolveContexts(flags Flags, cfg *Config, kubeConfig *api.Config) []ResolvedContext {
	// Priority 1: explicit --context flags
	if len(flags.Contexts) > 0 {
		var resolved []ResolvedContext
		for _, name := range flags.Contexts {
			rc := ResolvedContext{
				Name:       name,
				Label:      name,
				Namespaces: cfg.Namespaces,
			}
			// Enrich from config file if available.
			for _, cc := range cfg.Contexts {
				if cc.Name == name {
					if cc.Label != "" {
						rc.Label = cc.Label
					}
					rc.Group = cc.Group
					if len(cc.Namespaces) > 0 {
						rc.Namespaces = cc.Namespaces
					}
					break
				}
			}
			resolved = append(resolved, rc)
		}
		return resolved
	}

	// Priority 2: --all-contexts
	if flags.AllContexts {
		var resolved []ResolvedContext
		for name := range kubeConfig.Contexts {
			rc := ResolvedContext{
				Name:       name,
				Label:      name,
				Namespaces: cfg.Namespaces,
			}
			for _, cc := range cfg.Contexts {
				if cc.Name == name {
					if cc.Label != "" {
						rc.Label = cc.Label
					}
					rc.Group = cc.Group
					if len(cc.Namespaces) > 0 {
						rc.Namespaces = cc.Namespaces
					}
					break
				}
			}
			resolved = append(resolved, rc)
		}
		return resolved
	}

	// Priority 3: contexts from config file
	if len(cfg.Contexts) > 0 {
		var resolved []ResolvedContext
		for _, cc := range cfg.Contexts {
			rc := ResolvedContext{
				Name:       cc.Name,
				Label:      cc.Name,
				Group:      cc.Group,
				Namespaces: cfg.Namespaces,
			}
			if cc.Label != "" {
				rc.Label = cc.Label
			}
			if len(cc.Namespaces) > 0 {
				rc.Namespaces = cc.Namespaces
			}
			resolved = append(resolved, rc)
		}
		return resolved
	}

	// Priority 4: all kubeconfig contexts (auto-discover)
	if len(kubeConfig.Contexts) > 0 {
		var resolved []ResolvedContext
		for name := range kubeConfig.Contexts {
			resolved = append(resolved, ResolvedContext{
				Name:       name,
				Label:      name,
				Namespaces: cfg.Namespaces,
			})
		}
		return resolved
	}

	return nil
}
