
package agents

type Task struct {
    ID      string
    Type    string
    Payload string
}

type Result struct {
    TaskID string
    Output string
}
