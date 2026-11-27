package core

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestRotYIsUnitary(t *testing.T) {
	h := NewHilbertSpace("Qubit", 2)
	for _, theta := range []float64{0, 0.3, math.Pi / 2, math.Pi, 2.7} {
		if g := RotY(h, theta); !g.IsUnitary() {
			t.Errorf("RotY(%v) is not unitary", theta)
		}
	}
}

func TestRotXAndRotZAreUnitary(t *testing.T) {
	h := NewHilbertSpace("Qubit", 2)
	for _, theta := range []float64{0, 0.3, math.Pi / 2, math.Pi} {
		if g := RotX(h, theta); !g.IsUnitary() {
			t.Errorf("RotX(%v) is not unitary", theta)
		}
		if g := RotZ(h, theta); !g.IsUnitary() {
			t.Errorf("RotZ(%v) is not unitary", theta)
		}
	}
}

// TestRotYExpectationMatchesCosTheta checks the textbook identity
// ⟨0|RY(θ)† Z RY(θ)|0⟩ = cos(θ) that the parameter-shift rule in
// parser/vqc_test.go relies on being exact.
func TestRotYExpectationMatchesCosTheta(t *testing.T) {
	h := NewHilbertSpace("Qubit", 2)
	ket0 := NewQuantumState(h, []complex128{1, 0})
	z := BuiltinZ(h)
	for _, theta := range []float64{0, 0.5, math.Pi / 3, math.Pi, -1.2} {
		psi := RotY(h, theta).Apply(ket0)
		got := z.Expectation(psi)
		want := math.Cos(theta)
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("⟨Z⟩ after RY(%v)|0⟩ = %v, want cos(θ) = %v", theta, got, want)
		}
	}
}

// TestParameterShiftMatchesAnalyticDerivative checks that the shift rule
// [f(θ+π/2) - f(θ-π/2)]/2 reproduces d/dθ cos(θ) = -sin(θ) exactly (up to
// floating-point error), confirming the gradient used to train the VQC
// classifier in parser/vqc_test.go is correct, not just plausible.
func TestParameterShiftMatchesAnalyticDerivative(t *testing.T) {
	h := NewHilbertSpace("Qubit", 2)
	ket0 := NewQuantumState(h, []complex128{1, 0})
	z := BuiltinZ(h)
	expectAt := func(theta float64) float64 {
		return z.Expectation(RotY(h, theta).Apply(ket0))
	}
	for _, theta := range []float64{0.2, 1.0, 2.3} {
		shifted := (expectAt(theta+math.Pi/2) - expectAt(theta-math.Pi/2)) / 2
		analytic := -math.Sin(theta)
		if math.Abs(shifted-analytic) > 1e-9 {
			t.Errorf("parameter-shift @ θ=%v = %v, want -sin(θ) = %v", theta, shifted, analytic)
		}
	}
}

func TestRotYComposesAdditively(t *testing.T) {
	// RY(a)·RY(b) = RY(a+b) — the rotation-composition identity the VQC
	// classifier's closed form (expect(θ,x) = cos(θ+x)) depends on.
	h := NewHilbertSpace("Qubit", 2)
	ket0 := NewQuantumState(h, []complex128{1, 0})
	a, b := 0.7, 1.1
	composed := RotY(h, a).Apply(RotY(h, b).Apply(ket0))
	direct := RotY(h, a+b).Apply(ket0)
	for i := range composed.Amplitudes {
		if cmplx.Abs(composed.Amplitudes[i]-direct.Amplitudes[i]) > 1e-9 {
			t.Errorf("RY(%v)RY(%v)|0> != RY(%v)|0>: got %v, want %v", a, b, a+b, composed.Amplitudes, direct.Amplitudes)
		}
	}
}
