package parser

import (
	"fmt"
	"math"
	"testing"
)

// TestRotYAndExpectReproduceCosTheta exercises rot_y/apply/expect purely
// through .lin source (not the Go API in core/gates_test.go), confirming
// the parser dispatch wiring is correct end to end.
func TestRotYAndExpectReproduceCosTheta(t *testing.T) {
	for _, theta := range []float64{0, 0.4, math.Pi / 2, 2.1} {
		rt := NewRuntime()
		rt.Parse(fmt.Sprintf(`
hilbert Qubit: dim 2
let psi0 = ket(Qubit, 1, 0)
let r = rot_y(Qubit, %v)
let psi1 = apply(r, psi0)
let z = expect(Z_Qubit, psi1)
`, theta))
		got, ok := rt.Scalars["z"]
		if !ok {
			t.Fatalf("theta=%v: expected scalar 'z' to exist", theta)
		}
		if want := math.Cos(theta); math.Abs(got-want) > 1e-9 {
			t.Errorf("theta=%v: z = %v, want cos(theta) = %v", theta, got, want)
		}
	}
}

// expectZ runs RY(x) then RY(theta) on |0> and returns ⟨Z⟩, entirely via a
// generated .lin snippet — the same shape of circuit the VQC classifier
// below trains, just invoked directly for one evaluation.
func expectZ(t *testing.T, x, theta float64) float64 {
	t.Helper()
	rt := NewRuntime()
	rt.Parse(fmt.Sprintf(`
hilbert Qubit: dim 2
let psi0 = ket(Qubit, 1, 0)
let enc = rot_y(Qubit, %v)
let psi1 = apply(enc, psi0)
let rot = rot_y(Qubit, %v)
let psi2 = apply(rot, psi1)
let z = expect(Z_Qubit, psi2)
`, x, theta))
	z, ok := rt.Scalars["z"]
	if !ok {
		t.Fatal("expected scalar 'z' to exist")
	}
	return z
}

// TestParameterShiftViaLinMatchesAnalytic checks the shift rule computed
// through two full .lin circuit evaluations — not the closed-form shortcut
// in core/gates_test.go — against the known closed form d/dθ cos(θ+x) =
// -sin(θ+x). This is the gradient the training loop below actually uses.
func TestParameterShiftViaLinMatchesAnalytic(t *testing.T) {
	theta, x := 0.6, 0.3
	grad := (expectZ(t, x, theta+math.Pi/2) - expectZ(t, x, theta-math.Pi/2)) / 2
	want := -math.Sin(theta + x)
	if math.Abs(grad-want) > 1e-9 {
		t.Errorf("parameter-shift gradient = %v, want -sin(theta+x) = %v", grad, want)
	}
}

// TestVQCBinaryClassifierTrainsViaParameterShift trains a single-qubit
// variational classifier end to end: angle-encode a classical feature x
// with rot_y(x), apply a trainable rot_y(theta), read the prediction off
// expect(Z, .). Every quantum step runs as real LinLang source via
// rt.Parse — Go's role here is only the classical training loop (epoch
// count, per-sample parameter-shift combination, gradient-descent
// update), the same division of labor cmd/todo-server uses between its
// Go request handlers and the LinLang business logic in todo.lin.
//
// LinLang's `for` loop only iterates declared Collections, with no
// numeric range/repeat construct, so a multi-epoch loop can't be
// expressed as a single .lin program today; driving it from Go is the
// straightforward alternative without inventing new control flow.
func TestVQCBinaryClassifierTrainsViaParameterShift(t *testing.T) {
	// Dataset: x=-1 -> label 0, x=+1 -> label 1. Since RY composes
	// additively (RY(a)RY(b)=RY(a+b), see core/gates_test.go), the exact
	// forward pass is pred(x) = (1 - cos(theta+x)) / 2.
	dataset := []struct{ x, label float64 }{
		{-1, 0},
		{1, 1},
	}
	theta := 0.0 // deliberately uninformative start
	const lr = 0.5
	const epochs = 60

	lossAt := func(theta float64) float64 {
		total := 0.0
		for _, s := range dataset {
			z := expectZ(t, s.x, theta)
			pred := (1 - z) / 2
			d := pred - s.label
			total += d * d
		}
		return total / float64(len(dataset))
	}

	initialLoss := lossAt(theta)

	for epoch := 0; epoch < epochs; epoch++ {
		gradSum := 0.0
		for _, s := range dataset {
			z := expectZ(t, s.x, theta)
			pred := (1 - z) / 2
			// d(pred)/d(theta) via parameter-shift on <Z>, then chain rule
			// through pred = (1-z)/2: d(pred)/d(theta) = -gradZ/2.
			gradZ := (expectZ(t, s.x, theta+math.Pi/2) - expectZ(t, s.x, theta-math.Pi/2)) / 2
			dPred := -gradZ / 2
			gradSum += 2 * (pred - s.label) * dPred
		}
		theta -= lr * gradSum / float64(len(dataset))
	}

	finalLoss := lossAt(theta)
	if finalLoss >= initialLoss/5 {
		t.Fatalf("training did not converge: loss %.6f -> %.6f (theta=%.4f)", initialLoss, finalLoss, theta)
	}

	for _, s := range dataset {
		z := expectZ(t, s.x, theta)
		pred := (1 - z) / 2
		predictedLabel := 0.0
		if pred > 0.5 {
			predictedLabel = 1.0
		}
		if predictedLabel != s.label {
			t.Errorf("x=%v: pred=%.4f, predicted class %v, want %v (theta=%.4f)", s.x, pred, predictedLabel, s.label, theta)
		}
	}
}
