package kak

import (
	"log"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
)

func ReadTmp(tmp *os.File, c chan string) {
	// create a watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	// add file to watch
	err = watcher.Add(tmp.Name())
	if err != nil {
		log.Fatal(err)
	}

	// Simple approach: Poll the file size until it stabilizes
	// This avoids all the fsnotify race conditions and complexity
	const pollInterval = 10 * time.Millisecond
	const stableCount = 2 // File size must be stable for this many checks
	const maxPolls = 10   // Max 3 seconds of polling

	var lastSize int64
	var stableChecks int

	for polls := 0; polls < maxPolls; polls++ {
		time.Sleep(pollInterval)

		stat, err := os.Stat(tmp.Name())
		if err != nil {
			continue // File doesn't exist yet
		}

		currentSize := stat.Size()
		if currentSize > 0 && currentSize == lastSize {
			stableChecks++
			if stableChecks >= stableCount {
				// Size stable, read it
				dat, err := os.ReadFile(tmp.Name())
				if err != nil {
					log.Fatal(err)
				}
				c <- string(dat)
				watcher.Close()
				tmp.Close()
				os.Remove(tmp.Name())
				return
			}
		} else {
			stableChecks = 0
			lastSize = currentSize
		}
	}

	// Timeout - read whatever we have
	dat, err := os.ReadFile(tmp.Name())
	if err != nil {
		log.Fatal(err)
	}
	c <- string(dat)
	watcher.Close()
	tmp.Close()
	os.Remove(tmp.Name())
}
