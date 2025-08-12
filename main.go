package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/robfig/cron/v3"
)

var c = cron.New()
var mu sync.Mutex

func addJob(w http.ResponseWriter, r *http.Request) {
	spec := r.URL.Query().Get("spec")
	msg := r.URL.Query().Get("msg")
	if spec == "" { spec = "@every 10s" }
	mu.Lock()
	id, err := c.AddFunc(spec, func(){ fmt.Println("JOB:", msg) })
	mu.Unlock()
	if err != nil { http.Error(w, err.Error(), 400); return }
	fmt.Fprintf(w, "added job %d\n", id)
}

func main() {
	c.Start()
	defer c.Stop()
	http.HandleFunc("/add", addJob)
	log.Println("Cron scheduler em :8083 -> /add?spec=@every+5s&msg=olá")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
