package worker_pool

import "log/slog"

type WorkerPool struct {
	jobQue  chan func()
	workers []worker
}

type worker struct {
	jobs <-chan func()
	id   int
}

func NewWorkerPool(channelBufferSize int, workerCount int) *WorkerPool {
	slog.Debug("Spawning pool", "channel buffer", channelBufferSize)
	jobQue := make(chan func(), channelBufferSize)
	return &WorkerPool{jobQue, initializeWorkers(workerCount, jobQue)}
}

func initializeWorkers(workerCount int, jobs <-chan func()) []worker {
	workers := make([]worker, workerCount)
	for i := 0; i < workerCount; i++ {
		workers[i] = worker{jobs, i}
	}
	return workers
}

func (workerPool WorkerPool) Start() {
	slog.Debug("Starting pool")
	for i := 0; i < len(workerPool.workers); i++ {
		go workerPool.workers[i].startWorker()
	}
	slog.Debug("Workpool started")
}

func (worker WorkerPool) Submit(job func()) {
	slog.Debug("Submiting job to channel")
	worker.jobQue <- job
}

func (worker worker) startWorker() {
	slog.Debug("Worker started", "id", worker.id)
	for task := range worker.jobs {
		slog.Info("Worker picked up a job", "id", worker.id)
		task()
		slog.Info("Worker finished job", "id", worker.id)
	}
}
