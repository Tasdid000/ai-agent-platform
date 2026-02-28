
package observability

import "go.uber.org/zap"

var Logger *zap.Logger

func Init() {
    Logger, _ = zap.NewProduction()
}

func Sync() {
    _ = Logger.Sync()
}
