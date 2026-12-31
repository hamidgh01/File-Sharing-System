package config

import (
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	SharedFilesDir string `yaml:"shared_files_dir"`
	DownloadDir    string `yaml:"download_dir"`
	StateStorePath string `yaml:"state_store_path"`

	ReportDownloadProgressEveryMS int `yaml:"report_download_progress_every__milliseconds"`

	MaximumDataFramePayloadSizeKB   int `yaml:"max_data_frame_payload_size__kb"`
	GracefulShutdownDeadlineSeconds int `yaml:"graceful_shutdown_deadline__seconds"`
	ConnectionIdleTimeoutSeconds    int `yaml:"connection_idle_timeout__seconds"`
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
