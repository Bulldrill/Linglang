package core

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestMatrixMulVec(t *testing.T) {
	m, err := NewMatrix([][]float64{{1, 1}, {1, -1}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := m.MulVec([]float64{3, 2})
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{5, 1}
	for i := range want {
		if out[i] != want[i] {
			t.Errorf("out[%d] = %v, want %v", i, out[i], want[i])
		}
	}
}

func TestMatrixMulVecDimMismatch(t *testing.T) {
	m, _ := NewMatrix([][]float64{{1, 1}})
	if _, err := m.MulVec([]float64{1, 2, 3}); err == nil {
		t.Fatal("se esperaba error por dimensiones incompatibles")
	}
}

func TestNewMatrixRagged(t *testing.T) {
	if _, err := NewMatrix([][]float64{{1, 2}, {1}}); err == nil {
		t.Fatal("se esperaba error por fila de distinto largo")
	}
}

func TestNewMatrixEmpty(t *testing.T) {
	if _, err := NewMatrix(nil); err == nil {
		t.Fatal("se esperaba error por matriz vacía")
	}
}

func TestRelu(t *testing.T) {
	out := Relu([]float64{-1, 0, 2})
	want := []float64{0, 0, 2}
	for i := range want {
		if out[i] != want[i] {
			t.Errorf("Relu[%d] = %v, want %v", i, out[i], want[i])
		}
	}
}

func TestSigmoidBounds(t *testing.T) {
	out := Sigmoid([]float64{0})
	if math.Abs(out[0]-0.5) > 1e-9 {
		t.Errorf("sigmoid(0) = %v, want 0.5", out[0])
	}
}

func TestTanhZero(t *testing.T) {
	out := Tanh([]float64{0})
	if out[0] != 0 {
		t.Errorf("tanh(0) = %v, want 0", out[0])
	}
}

func TestSoftmaxSumsToOne(t *testing.T) {
	out := Softmax([]float64{1, 2, 3})
	sum := 0.0
	for _, v := range out {
		sum += v
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("softmax suma %v, se esperaba 1", sum)
	}
}

func TestSoftmaxLargeLogitsNoOverflow(t *testing.T) {
	out := Softmax([]float64{1000, 1001, 999})
	sum := 0.0
	for _, v := range out {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("softmax produjo un valor no finito: %v", out)
		}
		sum += v
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("softmax suma %v, se esperaba 1", sum)
	}
}

func TestArgMax(t *testing.T) {
	if got := ArgMax([]float64{0.1, 0.9, 0.3}); got != 1 {
		t.Errorf("ArgMax = %d, want 1", got)
	}
}

func TestArgMaxPanicsOnEmpty(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("se esperaba panic con slice vacío")
		}
	}()
	ArgMax(nil)
}

func TestLoadMatrixJSONPlainArray(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.json")
	if err := os.WriteFile(path, []byte(`[[1,2],[3,4]]`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := LoadMatrixJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if m.Rows != 2 || m.Cols != 2 {
		t.Errorf("dims = %dx%d, want 2x2", m.Rows, m.Cols)
	}
}

func TestLoadMatrixJSONWrapped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.json")
	if err := os.WriteFile(path, []byte(`{"data":[[1,2],[3,4]]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := LoadMatrixJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if m.Rows != 2 {
		t.Errorf("rows = %d, want 2", m.Rows)
	}
}

func TestLoadMatrixJSONMissingFile(t *testing.T) {
	if _, err := LoadMatrixJSON(filepath.Join(t.TempDir(), "no-existe.json")); err == nil {
		t.Fatal("se esperaba error de archivo inexistente")
	}
}

func TestLoadVectorJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(path, []byte(`[0.5,-0.5]`), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := LoadVectorJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 2 || v[0] != 0.5 || v[1] != -0.5 {
		t.Errorf("v = %v, want [0.5 -0.5]", v)
	}
}

func TestLoadVectorJSONWrapped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.json")
	if err := os.WriteFile(path, []byte(`{"data":[1,2,3]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := LoadVectorJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 3 {
		t.Errorf("len = %d, want 3", len(v))
	}
}
