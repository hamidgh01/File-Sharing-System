package main

import (
	"fmt"
	"log"

	"github.com/hamidgh01/File-Sharing-System/config"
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
		log.Fatal("failed to get --host flag:", err)
	}
	port, err := cmd.Flags().GetInt("port")
	if err != nil {
		log.Fatal("failed to get --port flag:", err)
	}
	configFilePath, err := cmd.Flags().GetString("config-path")
	if err != nil {
		log.Fatal("failed to get --config-path flag:", err)
	}

	cfg, err := config.Load(configFilePath)
	if err != nil {
		log.Fatal("failed to load configurations:", err)
	}

	fmt.Printf("received flags:\n  host: %s\n  port: %d\n  config-path: %s\n", host, port, configFilePath)
	fmt.Printf("configuration loaded successfully: %#v \n", cfg)
	fmt.Println("upload server will init and run here...")
}

func lunchDownloader(cmd *cobra.Command) {
	configFilePath, err := cmd.Flags().GetString("config-path")
	if err != nil {
		log.Fatal("failed to get --config-path flag:", err)
	}

	cfg, err := config.Load(configFilePath)
	if err != nil {
		log.Fatal("failed to load configurations:", err)
	}

	fmt.Printf("configuration loaded successfully: %#v \n", cfg)
	fmt.Println("downloader engine will lunch here...")
}
