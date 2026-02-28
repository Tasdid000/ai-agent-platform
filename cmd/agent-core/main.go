
package main

import (
    "fmt"
    "ai-agent-platform/internal/agents"
    "ai-agent-platform/internal/models"
)

func main() {
    supervisor := agents.NewSupervisor()

    worker := agents.NewWorker(
        "worker-1",
        models.NewOpenAI(""),
    )

    worker.Start(supervisor.Tasks, supervisor.Results)

    supervisor.Submit(agents.Task{
        ID: "1",
        Type: "general",
        Payload: "Explain multi-agent systems",
    })

    result := <-supervisor.Results
    fmt.Println(result.Output)

    results := supervisor.Collect()
    fmt.Println(results[0].Output)
}
