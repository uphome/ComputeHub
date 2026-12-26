package collector

import (
	"strings"
	"testing"
)

func TestOptionalSensors(t *testing.T) {
	for _, tc := range []struct {
		fields string
		temp   int
		hasECC bool
	}{
		{`"temperatureC":61,"eccUncorrected":0`, 61, true},
		{`"temperatureC":"N/A","eccUncorrected":null`, 0, false},
		{`"temperatureC":200,"eccUncorrected":-1`, 0, false},
	} {
		n, ok := decode([]byte(`{"source":"smi","cpu":10,"ram":22,"gpus":[{"index":0,"name":"A","util":20,"usedMiB":10,"totalMiB":2048,"processes":[],`+tc.fields+`}]}`), "me")
		if !ok || n.GPUs[0].Temperature != tc.temp || (n.GPUs[0].ECC != nil) != tc.hasECC {
			t.Errorf("bad health decode %s", tc.fields)
		}
	}
}

func TestCardWatts(t *testing.T) {
	for raw, want := range map[string]float64{"": 0, ",\"watts\":null": 0, ",\"watts\":\"N/A\"": 0, ",\"watts\":-1": 0, ",\"watts\":6000": 0, ",\"watts\":284.9": 284.9} {
		n, ok := decode([]byte(`{"source":"smi","cpu":10,"ram":22,"gpus":[{"index":0,"name":"A","util":20,"usedMiB":10,"totalMiB":2048,"processes":[]`+raw+`}]}`), "me")
		if !ok || n.GPUs[0].Watts != want {
			t.Errorf("unexpected power for %q", raw)
		}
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
