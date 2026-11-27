package parser

// nn.go — inference over pretrained neural-network weights.
//
// A dense layer is just a linear map between two declared Spaces, so it
// needs no syntax beyond function calls over existing Vectors/Spaces —
// the same shape as dot/norm/scale/add. There is no training here: no
// autodiff, no gradients. Weights come from a JSON file exported by
// whatever trained the model elsewhere.
//
// New let-expressions:
//
//	load_matrix(path)                     → Matrix (weights)
//	load_vector(path, SpaceName)          → Vector, in SpaceName (bias)
//	matmul(W, v, SpaceName)               → Vector = W·v, in SpaceName
//	matmul(W, v, bias, SpaceName)         → Vector = W·v + bias, in SpaceName
//	relu(v) / sigmoid(v) / tanh(v) / softmax(v) → Vector, same space as v
//	argmax(v)                             → scalar: index of v's largest component
//
// The target space is always explicit (never inferred by arity, as
// bracket literals do — issue #32's arity trick assumes a single
// declared space of that width, which does not hold for two layers of
// equal width in the same network).
import (
	"fmt"
	"strings"

	"linlang-go/core"
)

func unquotePath(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

// parseNNFuncCall handles the neural-network inference built-ins; returns
// false for anything else so parseFuncCall falls through to the
// classical/quantum/transform dispatch — the same convention
// parseQuantumFuncCall uses.
func (rt *Runtime) parseNNFuncCall(varName, fnName string, args []string) bool {
	switch fnName {

	case "load_matrix":
		if len(args) < 1 {
			fmt.Printf("[❌] load_matrix: uso: load_matrix(\"ruta.json\")\n")
			return true
		}
		path := unquotePath(args[0])
		m, err := core.LoadMatrixJSON(path)
		if err != nil {
			rt.fail("IOError", "%v", err)
			return true
		}
		rt.Matrices[varName] = m
		fmt.Printf("[✔️] %s = load_matrix(%q)  %dx%d\n", varName, path, m.Rows, m.Cols)
		return true

	case "load_vector":
		if len(args) < 2 {
			fmt.Printf("[❌] load_vector: uso: load_vector(\"ruta.json\", Espacio)\n")
			return true
		}
		path := unquotePath(args[0])
		spName := strings.TrimSpace(args[1])
		sp := rt.Spaces[spName]
		if sp == nil {
			rt.fail("NotFound", "load_vector: espacio '%s' no encontrado", spName)
			return true
		}
		vals, err := core.LoadVectorJSON(path)
		if err != nil {
			rt.fail("IOError", "%v", err)
			return true
		}
		if len(vals) != len(sp.Dimensions) {
			rt.fail("DimensionError", "load_vector: %s tiene %d valores, el espacio '%s' tiene %d dimensiones",
				path, len(vals), spName, len(sp.Dimensions))
			return true
		}
		rt.Vectors[varName] = core.NewVector(sp, vals)
		fmt.Printf("[✔️] %s = load_vector(%q)  →  %v  (espacio: %s)\n", varName, path, vals, spName)
		return true

	case "matmul":
		if len(args) != 3 && len(args) != 4 {
			fmt.Printf("[❌] matmul: uso: matmul(W, v, Espacio) o matmul(W, v, bias, Espacio)\n")
			return true
		}
		m := rt.Matrices[strings.TrimSpace(args[0])]
		v := rt.Vectors[strings.TrimSpace(args[1])]
		if m == nil || v == nil {
			rt.fail("NotFound", "matmul: matriz o vector no encontrado")
			return true
		}
		var biasName, spName string
		if len(args) == 4 {
			biasName = strings.TrimSpace(args[2])
			spName = strings.TrimSpace(args[3])
		} else {
			spName = strings.TrimSpace(args[2])
		}
		sp := rt.Spaces[spName]
		if sp == nil {
			rt.fail("NotFound", "matmul: espacio '%s' no encontrado", spName)
			return true
		}
		out, err := m.MulVec(v.Values)
		if err != nil {
			rt.fail("DimensionError", "%v", err)
			return true
		}
		if biasName != "" {
			bias := rt.Vectors[biasName]
			if bias == nil {
				rt.fail("NotFound", "matmul: bias '%s' no encontrado", biasName)
				return true
			}
			if len(bias.Values) != len(out) {
				rt.fail("DimensionError", "matmul: bias tiene %d componentes, la salida tiene %d", len(bias.Values), len(out))
				return true
			}
			for i := range out {
				out[i] += bias.Values[i]
			}
		}
		if len(out) != len(sp.Dimensions) {
			rt.fail("DimensionError", "matmul: la salida tiene %d componentes, el espacio '%s' tiene %d dimensiones",
				len(out), spName, len(sp.Dimensions))
			return true
		}
		rt.Vectors[varName] = core.NewVector(sp, out)
		fmt.Printf("[✔️] %s = matmul(%s, %s)  →  %v  (espacio: %s)\n",
			varName, strings.TrimSpace(args[0]), strings.TrimSpace(args[1]), out, spName)
		return true

	case "relu", "sigmoid", "tanh", "softmax":
		if len(args) < 1 {
			fmt.Printf("[❌] %s: uso: %s(v)\n", fnName, fnName)
			return true
		}
		v := rt.Vectors[strings.TrimSpace(args[0])]
		if v == nil {
			rt.fail("NotFound", "%s: vector '%s' no encontrado", fnName, strings.TrimSpace(args[0]))
			return true
		}
		var out []float64
		switch fnName {
		case "relu":
			out = core.Relu(v.Values)
		case "sigmoid":
			out = core.Sigmoid(v.Values)
		case "tanh":
			out = core.Tanh(v.Values)
		case "softmax":
			out = core.Softmax(v.Values)
		}
		rt.Vectors[varName] = core.NewVector(v.Space, out)
		fmt.Printf("[✔️] %s = %s(%s)  →  %v\n", varName, fnName, strings.TrimSpace(args[0]), out)
		return true

	case "argmax":
		if len(args) < 1 {
			fmt.Printf("[❌] argmax: uso: argmax(v)\n")
			return true
		}
		v := rt.Vectors[strings.TrimSpace(args[0])]
		if v == nil {
			rt.fail("NotFound", "argmax: vector '%s' no encontrado", strings.TrimSpace(args[0]))
			return true
		}
		idx := core.ArgMax(v.Values)
		rt.Scalars[varName] = float64(idx)
		fmt.Printf("[✔️] %s = argmax(%s) = %d\n", varName, strings.TrimSpace(args[0]), idx)
		return true
	}
	return false
}
