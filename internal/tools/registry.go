
package tools

import (
    "errors"
)

type Tool func(input string) (string, error)

var registry = map[string]Tool{}

func Register(name string, tool Tool) {
    registry[name] = tool
}

func Get(name string) (Tool, error) {
    t, ok := registry[name]
    if !ok {
        return nil, errors.New("tool not found")
    }
    return t, nil
}
