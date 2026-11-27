package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// writeJSON writes raw JSON content to a temp file and returns its path.
func writeJSON(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "w.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMatrixAndMatmul(t *testing.T) {
	wPath := writeJSON(t, `[[1,1],[1,-1]]`)
	rt := NewRuntime()
	rt.Parse(fmt.Sprintf(`
space In: a: Real, b: Real
space Out: c: Real, d: Real
let W = load_matrix("%s")
let x = In[3, 2]
let y = matmul(W, x, Out)
`, wPath))

	if rt.Matrices["W"] == nil {
		t.Fatal("expected matrix 'W' to be registered")
	}
	y := rt.Vectors["y"]
	if y == nil {
		t.Fatal("expected vector 'y' to exist")
	}
	if y.Space.Name != "Out" {
		t.Fatalf("expected y in space Out, got %s", y.Space.Name)
	}
	want := []float64{5, 1} // [1*3+1*2, 1*3-1*2]
	for i := range want {
		if y.Values[i] != want[i] {
			t.Errorf("y[%d] = %v, want %v", i, y.Values[i], want[i])
		}
	}
}

func TestMatmulWithBias(t *testing.T) {
	wPath := writeJSON(t, `[[1,1]]`)
	bPath := writeJSON(t, `[10]`)
	rt := NewRuntime()
	rt.Parse(fmt.Sprintf(`
space In: a: Real, b: Real
space Out: c: Real
let W = load_matrix("%s")
let bias = load_vector("%s", Out)
let x = In[3, 2]
let y = matmul(W, x, bias, Out)
`, wPath, bPath))

	y := rt.Vectors["y"]
	if y == nil {
		t.Fatal("expected vector 'y' to exist")
	}
	if y.Values[0] != 15 { // 3+2+10
		t.Errorf("y[0] = %v, want 15", y.Values[0])
	}
}

// TestXORInference reproduces the classic hand-crafted ReLU MLP that
// computes XOR exactly: h = relu(W1*x + b1), y = W2*h + b2. Verifying all
// four truth-table rows exercises load_matrix, load_vector, matmul (with
// and without bias) and relu together, end to end through a .lin program.
func TestXORInference(t *testing.T) {
	w1 := writeJSON(t, `[[1,1],[1,1]]`)
	b1 := writeJSON(t, `[0,-1]`)
	w2 := writeJSON(t, `[[1,-2]]`)

	rows := []struct {
		x1, x2, want float64
	}{
		{0, 0, 0},
		{1, 0, 1},
		{0, 1, 1},
		{1, 1, 0},
	}

	for _, row := range rows {
		rt := NewRuntime()
		rt.Parse(fmt.Sprintf(`
space Input: x1: Real, x2: Real
space Hidden: h1: Real, h2: Real
space Output: y: Real
let W1 = load_matrix("%s")
let b1 = load_vector("%s", Hidden)
let W2 = load_matrix("%s")
let x = Input[%v, %v]
let z1 = matmul(W1, x, b1, Hidden)
let a1 = relu(z1)
let out = matmul(W2, a1, Output)
`, w1, b1, w2, row.x1, row.x2))

		out := rt.Vectors["out"]
		if out == nil {
			t.Fatalf("x1=%v x2=%v: expected vector 'out' to exist", row.x1, row.x2)
		}
		if got := out.Values[0]; got != row.want {
			t.Errorf("XOR(%v, %v) = %v, want %v", row.x1, row.x2, got, row.want)
		}
	}
}

func TestSigmoidSoftmaxArgmaxBuiltins(t *testing.T) {
	rt := NewRuntime()
	rt.Parse(`
space Out: a: Real, b: Real, c: Real
let logits = Out[1, 3, 2]
let probs = softmax(logits)
let winner = argmax(probs)
let squashed = sigmoid(logits)
let smoothed = tanh(logits)
`)
	probs := rt.Vectors["probs"]
	if probs == nil {
		t.Fatal("expected vector 'probs' to exist")
	}
	sum := probs.Values[0] + probs.Values[1] + probs.Values[2]
	if sum < 0.999 || sum > 1.001 {
		t.Errorf("softmax should sum to 1, got %v", sum)
	}
	if got := rt.Scalars["winner"]; got != 1 {
		t.Errorf("argmax of [1,3,2] = %v, want 1 (index of 3)", got)
	}
	if rt.Vectors["squashed"] == nil || rt.Vectors["smoothed"] == nil {
		t.Fatal("expected sigmoid/tanh outputs to exist")
	}
}

func TestMatmulDimensionMismatchFails(t *testing.T) {
	wPath := writeJSON(t, `[[1,1,1]]`) // expects a 3-component input
	rt := NewRuntime()
	rt.Parse(fmt.Sprintf(`
space In: a: Real, b: Real
space Out: c: Real
let W = load_matrix("%s")
let x = In[1, 2]
let y = matmul(W, x, Out)
`, wPath))

	if rt.LastError == nil {
		t.Fatal("expected a DimensionError for mismatched matmul shapes")
	}
	if _, exists := rt.Vectors["y"]; exists {
		t.Fatal("'y' should not be registered after a failed matmul")
	}
}

func TestLoadVectorSpaceMismatchFails(t *testing.T) {
	bPath := writeJSON(t, `[1,2,3]`) // 3 components, but Out has 2 dims
	rt := NewRuntime()
	rt.Parse(fmt.Sprintf(`
space Out: c: Real, d: Real
let bias = load_vector("%s", Out)
`, bPath))

	if rt.LastError == nil {
		t.Fatal("expected a DimensionError for mismatched load_vector shape")
	}
}
