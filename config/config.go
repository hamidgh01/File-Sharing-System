package config

import (
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	SharedFilesDir string `yaml:"shared_files_dir"`
	DownloadDir    string `yaml:"download_dir"`
	StateStorePath string `yaml:"state_store_path"`

	TransferBufSizeKB               int `yaml:"transfer_buf_size_kb"`
	GracefulShutdownDeadlineSeconds int `yaml:"graceful_shutdown_deadline_seconds"`
	ConnectionIdleTimeoutSeconds    int `yaml:"connection_idle_timeout_seconds"`
}

func Load(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return Config{}, err
	}

	// ToDo: add validation for all fields

	return cfg, nil
}
