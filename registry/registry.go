package registry

import (
	"fmt"
	"go-task-platform/api"
)


type Registry map[string]api.Executor

func NewRegistry() Registry {
	r := map[string]api.Executor{}
	r["demo"] = api.DemoExecutor

	return r
}

func (r Registry) register(jobType string, executor api.Executor) {
	if _, ok := r[jobType]; ok {
		fmt.Printf("Unsupported behavior: jobType %q existsed already!", jobType)
		return
	}
	r[jobType] = executor
}
