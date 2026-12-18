package optstats

import (
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/stats"
)

type PoolCustomStats[T any] struct {
	respCh   chan stats.Result
	errCh    chan error
	QueueCh  chan JobCustomStats[T]
	customCh chan T
	StopCh   chan bool
}

type JobCustomStats[T any] struct {
	File    *ast.File
	Cfg     *info.ActionList
	Actions ast.Node
	Seed    int64
	Cstat   NewStatsFuncCustomStats[T]
}

// New creates a new Pool. Jobs can be sent to new pool by sending to p.QueueCh
// Closing p.StopCh will cause the pool to stop executing any queued jobs and currently working
// workers will no longer send back responses
func WorkerNewWithCustomStats[T any](maxWorker int, respCh chan stats.Result, errCh chan error, customCh chan T) *PoolCustomStats[T] {
	p := &PoolCustomStats[T]{
		respCh:   respCh,
		errCh:    errCh,
		customCh: customCh,
		QueueCh:  make(chan JobCustomStats[T]),
		StopCh:   make(chan bool),
	}
	// create workers
	for range maxWorker {
		go p.worker()
	}
	return p
}

func (p *PoolCustomStats[T]) worker() {
	for {
		select {
		case job := <-p.QueueCh:
			result, custom, err := job.run()
			if err != nil {
				p.errCh <- err
				continue
			}
			p.customCh <- custom
			p.respCh <- result

		case _, ok := <-p.StopCh:
			if !ok {
				// stopping
				return
			}
		}
	}
}

func (job JobCustomStats[T]) run() (stats.Result, T, error) {
	var zero T
	c, err := simulation.NewCore(job.Seed, false, job.Cfg)
	if err != nil {
		return stats.Result{}, zero, err
	}
	evaluator, err := eval.NewEvaluator(job.File, job.Actions, c)
	if err != nil {
		return stats.Result{}, zero, err
	}
	s, err := simulation.New(job.Cfg, evaluator, c)
	if err != nil {
		return stats.Result{}, zero, err
	}
	collector, err := job.Cstat(c)
	if err != nil {
		return stats.Result{}, zero, err
	}
	result, err := s.Run()
	if err != nil {
		return stats.Result{}, zero, err
	}
	return result, collector.Flush(c), nil
}
