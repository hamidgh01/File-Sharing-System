package downloader

import "fmt"

var describeUtils = `help, h, ?              help for available utils of Downloader Engine
connect <host:port>     connect to an upload server (e.g. connect 127.0.0.1:9000)
disconnect              disconnect from current connected upload server
ls                      list downloads with their status
  -a --all              all downloads (default)
  -p --paused           just paused (half downloaded) downloads
  -c --completed        just completed downloads
rm                      remove downloads from downloads list (1 required flag)
  -a --all              all downloads
  -p --paused           just paused (half downloaded) downloads
  -c --completed        just completed downloads
  -f --file <filename>  a specific file
ls-files                list accessible files to download from upload server
download                start downloading a file from upload server
stop, pause             stop/pause downloading a file
resume                  resume downloading a paused download
exit, quit, q           exit from Downloader Engine
`

func (dlEngine *DownloaderEngine) help() {
	fmt.Println(describeUtils)
}
