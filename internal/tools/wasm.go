package tools

import (
	"bytes"
	"context"
	"os"
	"time"

	"github.com/tetratelabs/wazero"
)

var runtime wazero.Runtime

// InitWASM should be called once at startup
func InitWASM(ctx context.Context) {
	runtime = wazero.NewRuntime(ctx)
}

// RunWASM executes a WASM plugin safely
func RunWASM(path string, input []byte) ([]byte, error) {

	// ✅ timeout protection
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	wasm, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// capture stdout
	var stdout bytes.Buffer

	cfg := wazero.NewModuleConfig().
		WithStdout(&stdout).
		WithStderr(os.Stderr)

	mod, err := runtime.InstantiateWithConfig(ctx, wasm, cfg)
	if err != nil {
		return nil, err
	}
	defer mod.Close(ctx)

	// ✅ call exported function "main"
	fn := mod.ExportedFunction("main")
	if fn == nil {
		return nil, err
	}

	_, err = fn.Call(ctx)
	if err != nil {
		return nil, err
	}

	return stdout.Bytes(), nil
}