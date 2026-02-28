
package agent

type Agent struct {}

func New() *Agent {
    return &Agent{}
}

func (a *Agent) Run(input string) string {
    return "stub response"
}
