package worker

import (
	"log"
	"time"
)

func StartMonitor(stats *Stats, stop <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			log.Println("Monitor stopped")
			return
		case <-ticker.C:
			stats.Mu.Lock()
			log.Printf(
				"Stats - submitted: %d, completed: %d, in_progress: %d",
				stats.Submitted,
				stats.Completed,
				stats.InProgress,
			)
			stats.Mu.Unlock()
		}
	}
}
