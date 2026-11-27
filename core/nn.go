package core

// nn.go — inference over pretrained neural-network weights.
//
// A dense NN layer is just a linear map between two vector spaces, so it
// needs no new abstraction beyond Space/Vector: Matrix is the weight
// matrix, MulVec is the forward pass, and the activation functions below
// are the elementwise/normalizing nonlinearities applied to its output.
// There is no training here — no autodiff, no gradients. Weights are
// loaded from a file exported by whatever trained the model elsewhere,
// never learned inside a .lin program.

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
)

// Matrix is a dense real-valued matrix — a neural-network layer's weights.
type Matrix struct {
	Rows, Cols int
	Data       [][]float64
}

// NewMatrix validates that every row has the same length before wrapping
// the data, so a ragged matrix fails here with a clear message instead of
// panicking deep inside MulVec.
func NewMatrix(data [][]float64) (*Matrix, error) {
	if len(data) == 0 {
		return nil, errors.New("matrix: no puede estar vacía")
	}
	cols := len(data[0])
	for i, row := range data {
		if len(row) != cols {
			return nil, fmt.Errorf("matrix: fila %d tiene %d columnas, se esperaban %d", i, len(row), cols)
		}
	}
	return &Matrix{Rows: len(data), Cols: cols, Data: data}, nil
}

// MulVec computes M·x.
func (m *Matrix) MulVec(x []float64) ([]float64, error) {
	if len(x) != m.Cols {
		return nil, fmt.Errorf("matmul: la matriz tiene %d columnas, el vector tiene %d componentes", m.Cols, len(x))
	}
	out := make([]float64, m.Rows)
	for i, row := range m.Data {
		sum := 0.0
		for j, w := range row {
			sum += w * x[j]
		}
		out[i] = sum
	}
	return out, nil
}

// LoadMatrixJSON reads a weight matrix from path. Accepts either a plain
// nested array ([[...], [...]]) or {"data": [[...], ...]}, whichever a
// model-export script finds more convenient to emit.
func LoadMatrixJSON(path string) (*Matrix, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load_matrix: %w", err)
	}
	data, err := decodeMatrixJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("load_matrix: %s: %w", path, err)
	}
	return NewMatrix(data)
}

func decodeMatrixJSON(raw []byte) ([][]float64, error) {
	var data [][]float64
	if err := json.Unmarshal(raw, &data); err == nil {
		return data, nil
	}
	var wrapped struct {
		Data [][]float64 `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Data == nil {
		return nil, errors.New(`formato inválido, se esperaba [[..]] o {"data":[[..]]}`)
	}
	return wrapped.Data, nil
}

// LoadVectorJSON reads a flat vector (a bias, or a raw feature row) from
// path, in the same two shapes LoadMatrixJSON accepts.
func LoadVectorJSON(path string) ([]float64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load_vector: %w", err)
	}
	var data []float64
	if err := json.Unmarshal(raw, &data); err == nil {
		return data, nil
	}
	var wrapped struct {
		Data []float64 `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Data == nil {
		return nil, fmt.Errorf(`load_vector: %s: formato inválido, se esperaba [..] o {"data":[..]}`, path)
	}
	return wrapped.Data, nil
}

// ── Activations ──────────────────────────────────────────────────────────────
// Elementwise (Softmax excepted), applied to a layer's post-matmul output.

func Relu(x []float64) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		if v > 0 {
			out[i] = v
		}
	}
	return out
}

func Sigmoid(x []float64) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = 1 / (1 + math.Exp(-v))
	}
	return out
}

func Tanh(x []float64) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = math.Tanh(v)
	}
	return out
}

// Softmax normalizes x into a probability distribution. Shifting by the
// max component first is the standard stabilization trick: it keeps
// math.Exp's argument ≤ 0 for every large-logit input without changing
// the normalized result (exp(v-max) all scale by the same exp(-max)
// factor, which cancels out in the division by sum).
func Softmax(x []float64) []float64 {
	out := make([]float64, len(x))
	if len(x) == 0 {
		return out
	}
	max := x[0]
	for _, v := range x[1:] {
		if v > max {
			max = v
		}
	}
	sum := 0.0
	for i, v := range x {
		out[i] = math.Exp(v - max)
		sum += out[i]
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

// ArgMax returns the index of x's largest component — a classifier's
// predicted class. Panics on an empty slice: an interpreter bug (an
// output vector is never zero-length), not a recoverable condition.
func ArgMax(x []float64) int {
	if len(x) == 0 {
		panic("argmax: vector vacío")
	}
	best := 0
	for i, v := range x {
		if v > x[best] {
			best = i
		}
	}
	return best
}
