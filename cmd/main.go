package main

import (
	"log"

	"github.com/hamidgh01/File-Sharing-System/config"
	"github.com/hamidgh01/File-Sharing-System/internal/downloader"
	"github.com/hamidgh01/File-Sharing-System/internal/state_store"
	"github.com/hamidgh01/File-Sharing-System/internal/uploader"

	"github.com/spf13/cobra"
)

func main() {
	cobra.CheckErr(rootCmd.Execute())
}

var rootCmd = &cobra.Command{
	Use:   "simple-fs",
	Short: "simple file sharing system",
}

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().String("host", "127.0.0.1", "host to bind the upload-server")
	runCmd.Flags().IntP("port", "p", 9000, "port to bind the upload-server")
	runCmd.Flags().String("config-path", "./config.yml", "path to config file")
}

var runCmdExample string = `  simple-fs run uploader
  simple-fs run uploader --host 127.0.0.1 -p 9000
  simple-fs run downloader`

var runCmd = &cobra.Command{
	Use:       "run <uploader|downloader> [flags]",
	Short:     "run uploader or downloader",
	Example:   runCmdExample,
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []cobra.Completion{"uploader", "downloader"},
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "uploader":
			runUploader(cmd)
		case "downloader":
			lunchDownloader(cmd)
		}
	},
}

func runUploader(cmd *cobra.Command) {
	host, err := cmd.Flags().GetString("host")
	if err != nil {
		log.Fatal("failed to get --host flag: ", err)
	}
	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		log.Fatal("failed to get --port flag: ", err)
	}
	configFilePath, err := cmd.Flags().GetString("config-path")
	if err != nil {
		log.Fatal("failed to get --config-path flag: ", err)
	}

	cfg, err := config.Load(configFilePath)
	if err != nil {
		log.Fatal("failed to load configurations: ", err)
	}

	uploadServer := uploader.NewUploadServer(host, port, cfg)
	uploadServer.ListenAndServe()
}

func lunchDownloader(cmd *cobra.Command) {
	configFilePath, err := cmd.Flags().GetString("config-path")
	if err != nil {
		log.Fatal("failed to get --config-path flag: ", err)
	}

	cfg, err := config.Load(configFilePath)
	if err != nil {
		log.Fatal("failed to load configurations: ", err)
	}

	stateDB, err := state_store.OpenStateStore(cfg.StateStorePath)
	if err != nil {
		log.Fatal("failed to open state store: ", err)
	}
	defer stateDB.Close()

	downloaderEngine := downloader.NewDownloaderEngine(cfg, stateDB)
	downloaderEngine.Lunch()
}
