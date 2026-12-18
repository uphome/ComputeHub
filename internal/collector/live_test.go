package collector

import (
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	data := `{"source":"nvml","cpu":15,"ram":70,"gpus":[{"index":0,"name":"NVIDIA A100","util":0,"usedMiB":128,"totalMiB":40960,"processes":[{"user":"you","task":"other","seconds":3},{"user":"me","task":"train","seconds":12}]}]}`
	n, ok := decode([]byte(data), "me")
	if !ok || n.GPUs[0].User != "me" || len(n.GPUs[0].Processes) != 2 {
		t.Fatalf("processes: %+v", n)
	}
	for from, to := range map[string]string{`"util":0`: `"util":null`, `"usedMiB":128,`: "", `"index":0`: `"index":-1`, `"processes"`: `"missing"`, `"cpu":15`: `"cpu":115`} {
		if _, ok := decode([]byte(strings.Replace(data, from, to, 1)), "me"); ok {
			t.Error(from)
		}
	}
}
