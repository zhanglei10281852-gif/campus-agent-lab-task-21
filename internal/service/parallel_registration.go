package service

import (
	"sync"

	"github.com/zhanglei10281852-gif/campus-agent-lab-go/internal/domain"
)

func parallelToolRevisions(values []domain.ToolRevision, visit func(int, domain.ToolRevision)) {
	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	ready.Add(len(values))
	done.Add(len(values))
	for index, value := range values {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			visit(index, value)
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
}
