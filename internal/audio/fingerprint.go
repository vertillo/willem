package audio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"os/exec"
	"runtime"
	"time"
)

type Fingerprint struct {
	Duration int
	Value    string
}

func CalcFingerprint(ctx context.Context, file *os.File) (Fingerprint, error) {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	source := "/dev/fd/3"
	if runtime.GOOS == "linux" {
		source = "/proc/self/fd/3"
	}
	command := exec.CommandContext(ctx, "fpcalc", "-json", "-length", "120", source)
	command.ExtraFiles = []*os.File{file}
	var output bytes.Buffer
	command.Stdout = &output
	err := command.Run()
	var result struct {
		Duration    float64
		Fingerprint string
	}
	// fpcalc can report EOF after emitting a usable result for a short clip.
	if len(output.Bytes()) > 64*1024 || json.Unmarshal(output.Bytes(), &result) != nil || result.Duration <= 0 || result.Fingerprint == "" {
		if ctx.Err() != nil {
			return Fingerprint{}, ctx.Err()
		}
		if err != nil {
			return Fingerprint{}, errors.New("could not calculate an audio fingerprint")
		}
		return Fingerprint{}, errors.New("audio fingerprint was empty")
	}
	return Fingerprint{Duration: int(math.Round(result.Duration)), Value: result.Fingerprint}, nil
}
