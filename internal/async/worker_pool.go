package async

type Job struct {
	Request string
}

var JobQueue = make(chan Job, 100)

func worker() {
	for job := range JobQueue {
		processJob(job)
	}
}

func processJob(job Job) {
	// heavy logic
}

func InitWorkerPool(n int) {
	for i := 0; i < n; i++ {
		go worker()
	}
}
