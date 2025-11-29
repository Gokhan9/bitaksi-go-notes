//*
//*   WORKER POOL + CHANNEL + GOROUTINES ÖRNEĞİ
//*

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Task struct {
	Id        int
	JobId     int
	Status    string
	CreatedOn time.Time
}

// task'ın çalışmasını sağlayan metod, rastgele bir süre bekleyip işlemi tamamlanmış olarak işaretliyoruz.
func (t *Task) Run() {

	sleep := rand.Int63n(1000)                          //* 0-1000 ms arası gecikme
	time.Sleep(time.Duration(sleep) * time.Millisecond) // örnek amaçlı geçikme.
	t.Status = "completed"                              // İş tamamlandı olarak işaretleniyor
}

// * wg: Bütün worker goroutineleri bitene kadar bekletir.
var wg sync.WaitGroup

// * kaç worker çalışacağı..
const noOfWorkers = 3

// * main is the entry point for all go program
func main() {

	//* İş kuyruğunu yönetmek için "BUFFERED CHANNEL" oluşturduk.
	//* 10 Task sığabilir.
	taskQueue := make(chan *Task, 10)

	// "Worker" goroutinelerini başlatıyoruz, "noOfWorkers" kadar goroutine açılacak.
	wg.Add(noOfWorkers)
	for gr := 1; gr <= noOfWorkers; gr++ {
		go worker(taskQueue, gr) // Her worker kendine özel bir ID alır
	}

	// "BUFFERED" kanalına 10 adet task gönderdik.
	for i := 1; i <= 10; i++ {
		taskQueue <- &Task{
			Id:        i,
			JobId:     100 + i,
			CreatedOn: time.Now(),
		}
	}

	//task gönderildikten sonra kanal kapatılır.
	close(taskQueue)

	// tüm workerların bitmesini bekler.
	wg.Wait()
}

// "worker func:" her worker bir goroutine olarak çalışır, bu worker gelen taskları sırayla işler. "taskQueue" sadece okunabilir (<-chan) olarak alınıyor.
func worker(taskQueue <-chan *Task, workerId int) {

	defer wg.Done()
	for v := range taskQueue {
		fmt.Printf("Worker%d: received request for Task:%d - Job:%d\n", workerId, v.Id, v.JobId)
		v.Run()
		fmt.Printf("Worker%d: Status:%s for Task:%d - Job:%d\n", workerId, v.Status, v.Id, v.JobId)
	}
}
