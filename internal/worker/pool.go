package worker

import (
	"log"
	"math/rand"
	"sync"
	"time"

	"Assignment2/internal/model"
	"Assignment2/internal/store"
)

type Pool struct {
	wg    sync.WaitGroup
	stop  chan struct{}
	repo  *store.Repository[string, *model.Task]
	queue <-chan string
	stats *Stats
}

type Stats struct {
	Mu         sync.Mutex
	Submitted  int
	Completed  int
	InProgress int
}

func NewPool(
	repo *store.Repository[string, *model.Task],
	queue <-chan string,
	stats *Stats,
) *Pool {
	return &Pool{
		stop:  make(chan struct{}),
		repo:  repo,
		queue: queue,
		stats: stats,
	}
}

func (p *Pool) Start(workers int) {
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	log.Printf("Worker %d started", id)

	for {
		select {
		case <-p.stop:
			log.Printf("Worker %d stopped", id)
			return
		case taskID, ok := <-p.queue:
			if !ok {
				log.Printf("Worker %d: queue closed", id)
				return
			}

			task, ok := p.repo.Get(taskID)
			if !ok {
				log.Printf("Worker %d: task %s not found", id, taskID)
				continue
			}

			p.stats.Mu.Lock()
			p.stats.InProgress++
			p.stats.Mu.Unlock()

			task.Status = model.InProgress
			p.repo.Set(taskID, task)

			log.Printf("Worker %d: processing task %s", id, taskID)

			processingTime := time.Duration(1+rand.Intn(3)) * time.Second
			time.Sleep(processingTime)

			task.Status = model.Done
			p.repo.Set(taskID, task)

			p.stats.Mu.Lock()
			p.stats.InProgress--
			p.stats.Completed++
			p.stats.Mu.Unlock()

			log.Printf("Worker %d: completed task %s (took %v)", id, taskID, processingTime)
		}
	}
}

func (p *Pool) Stop() {
	log.Println("Stopping worker pool.")
	close(p.stop)
	p.wg.Wait()
	log.Println("All workers finished.")
}
