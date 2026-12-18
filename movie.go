// One-shot download helper. No credentials are needed in this process.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/anacrolix/torrent"
)

func complete(f *torrent.File) bool {
	for _, piece := range f.State() {
		if !piece.Complete {
			return false
		}
	}
	return true
}

func download() error {
	cfg := torrent.NewDefaultClientConfig()
	cfg.DataDir = "data"
	cfg.NoUpload = true
	cfg.Seed = false
	cfg.NoDefaultPortForwarding = true
	cfg.DisableWebseeds = true
	cfg.DisableWebtorrent = true
	client, err := torrent.NewClient(cfg)
	if err != nil {
		return err
	}
	defer client.Close()
	t, err := client.AddTorrentFromFile("input.torrent")
	if err != nil {
		return err
	}
	var movie *torrent.File
	for _, f := range t.Files() {
		if !filepath.IsLocal(f.Path()) {
			return fmt.Errorf("недопустимый путь в торренте")
		}
		switch strings.ToLower(filepath.Ext(f.Path())) {
		case ".mp4", ".mkv", ".avi", ".mov", ".webm", ".m4v", ".ts", ".m2ts", ".mpg", ".mpeg":
			if movie == nil || f.Length() > movie.Length() {
				movie = f
			}
		}
	}
	if movie == nil || movie.Length() == 0 {
		return fmt.Errorf("в торренте нет видео")
	}
	fmt.Printf("Видео %q (%.2f ГиБ)\n", movie.Path(), float64(movie.Length())/(1<<30))
	movie.Download()
	lastChange := time.Now()
	var last int64
	for !complete(movie) {
		time.Sleep(3 * time.Second)
		n := movie.BytesCompleted()
		if n > last {
			lastChange = time.Now()
		}
		if time.Since(lastChange) > 5*time.Minute {
			return fmt.Errorf("нет прогресса за 5 минут")
		}
		fmt.Printf("Получено %.1f%% (%d МиБ)\n", 100*float64(n)/float64(movie.Length()), n>>20)
		last = n
	}
	return os.WriteFile("selected", []byte(movie.Path()), 0600)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("movie-client 1")
		return
	}
	if err := download(); err != nil {
		log.Fatal(err)
	}
}
