//*
//*

package main

import (
	"crypto/rand"
	"fmt"
	"sync"
	"time"
)

type Task struct {
	Id        int
	JobId     int
	Status    string
	CreatedOn time.Time
}

func (t *Task) Run() {

	sleep := rand.Int63n(1000)
	//delaying the execution for the sake of example
	time.Sleep(time.Duration(sleep) * time.Millisecond)
	t.Status = "completed"
}

// * wg is used to wait for the program to finish all the goroutines
var wg sync.WaitGroup

const noOfWorkers = 3

// * main is the entry point for all go program
func main() {

	//* create a buffered channel to manage the task queue
	taskQueue := make(chan *Task, 10)

	// Launc goroutines to handle the works.
	// the worker process is distributing with the value of noOfWorkers constant
	wg.Add(noOfWorkers)
	for gr := 1; gr <= noOfWorkers; gr++ {
		go worker(taskQueue, gr)
	}

	// Add tasks into the buffered channels
	for i := 1; i <= 10; i++ {
		taskQueue <- &Task{
			Id:        i,
			JobId:     100 + i,
			CreatedOn: time.Now(),
		}
	}

	//Close the channel
	close(taskQueue)

	// wait for all the work to get done.
	wg.Wait()
}

// workes is launched as a goroutine to process tasks from
// the buffered channel
func worker(taskQueue <-chan *Task, workerId int) {

	defer wg.Done()
	for v := range taskQueue {
		fmt.Printf("Worker%d: received request for Task:%d - Job:%d\n", workerId, v.Id, v.JobId)
		v.Run()
		fmt.Printf("Worker%d: Status:%s for Task:%d - Job:%d\n", workerId, v.Status, v.Id, v.JobId)
	}
}
