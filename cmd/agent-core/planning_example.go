
package main

import (
    "fmt"
    "ai-agent-platform/internal/models"
    "ai-agent-platform/internal/planning"
)

func runPlanningExample() {
    model := models.NewOpenAI("")
    planner := planning.NewPlanner(model)

    steps, _ := planner.ReAct("Solve: How to build a distributed AI system?")
    fmt.Println("ReAct:", steps[0].Thought)

    thoughts, _ := planning.TreeOfThought(model, "Design scalable agent memory.", 3)
    fmt.Println("Tree-of-Thought branches:", len(thoughts))

    improved, _ := planning.Reflect(model, thoughts[0])
    fmt.Println("Reflection:", improved)
}
