package collector

import (
	"strings"
	"testing"
)

func TestPower(t *testing.T) {
	if p := decodePower([]byte(`{"source":"dcmi","watts":681,"ageMs":3700}`), 10000); p.Watts != 681 || p.MeasuredAt != 6300 {
		t.Fatal(p)
	}
	for _, raw := range []string{
		`{"source":"dcmi","watts":0,"ageMs":1}`,
		`{"source":"dcmi","watts":65535,"ageMs":1}`,
		`{"source":"dcmi","watts":200,"ageMs":-1}`,
		`{"source":"dcmi","watts":200}`,
		`{"source":"sensor info","watts":200,"ageMs":1}`,
		`{"reason":"private error"}`,
	} {
		p := decodePower([]byte(raw), 10000)
		if p.Reason != "failed" || p.Watts != 0 {
			t.Fatal(p)
		}
	}
	n, ok := decode([]byte(`{"source":"smi","cpu":10,"ram":22,"power":"bad","gpus":[{"index":0,"name":"A","util":20,"usedMiB":10,"totalMiB":2048,"watts":"N/A","processes":[]}]}`), "me")
	if !ok || n.Power.Reason != "failed" || n.GPUs[0].Watts != 0 {
		t.Fatal("malformed optional telemetry interrupted sampling")
	}
}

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
