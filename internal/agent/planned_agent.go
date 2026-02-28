package agent

import (
		"ai-agent-platform/internal/models"
			"ai-agent-platform/internal/planning"
			)

			type PlannedAgent struct {
					Planner *planning.Planner
						Model   models.LLM
			}

			func NewPlannedAgent(model models.LLM) *PlannedAgent {
					return &PlannedAgent{
								Model:   model,
										Planner: planning.NewPlanner(model),
					}
					}

					func (a *PlannedAgent) Run(input string) (string, error) {

							// 1️⃣ ReAct reasoning
								steps, err := a.Planner.ReAct(input)
									if err != nil {
												return "", err
									}

										thought := steps[0].Thought

											// 2️⃣ Tree-of-Thought exploration
												branches, _ := planning.TreeOfThought(a.Model, thought, 3)

													best := branches[0]

														// 3️⃣ Reflection improvement
															final, _ := planning.Reflect(a.Model, best)

																return final, nil
								}
									}
					}
					}
			}
			}
)