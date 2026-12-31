package lib

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogisticRegressionConverges(t *testing.T) {
	xs := []float64{1, 2, 3, 4, 5, 6, 7, 8}
	ys := []float64{0, 0, 1, 0, 1, 0, 1, 1}
	m, b := LogisticRegression(xs, ys)

	dldm := 0.0
	dldb := 0.0
	for i := range xs {
		p := lrp(xs[i], m, b)
		dldm += xs[i] * (ys[i] - p)
		dldb += ys[i] - p
	}
	assert.InDelta(t, 0.0, dldm, 1e-6)
	assert.InDelta(t, 0.0, dldb, 1e-6)
}

// The eigenvectors don't depend on the units of the data, and the eigenvalues
// scale with them.
func TestGetRealSymmetricEigensystemAtAnyScale(t *testing.T) {
	// Eigenvalues 7 and 2, with eigenvectors along (2, 1) and (-1, 2).
	for _, scale := range []float64{1e-300, 1e-12, 1e-7, 1.0, 1e7, 1e12, 1e18, 1e300} {
		l1, l2, v1, v2 := GetRealSymmetricEigensystem([2][2]float64{
			{6 * scale, 2 * scale},
			{2 * scale, 3 * scale},
		})
		assert.InEpsilon(t, 7.0, l1/scale, 1e-14)
		assert.InEpsilon(t, 2.0, l2/scale, 1e-14)
		assert.InEpsilon(t, 0.5, v1[1]/v1[0], 1e-14)
		assert.InEpsilon(t, -2.0, v2[1]/v2[0], 1e-14)
		assert.InEpsilon(t, 1.0, math.Hypot(v1[0], v1[1]), 1e-14)
		assert.InEpsilon(t, 1.0, math.Hypot(v2[0], v2[1]), 1e-14)
	}
}

func TestGetRealSymmetricEigensystemDiagonal(t *testing.T) {
	l1, l2, v1, v2 := GetRealSymmetricEigensystem([2][2]float64{{2, 0}, {0, 3}})
	assert.Equal(t, 3.0, l1)
	assert.Equal(t, 2.0, l2)
	assert.Equal(t, [2]float64{0, 1}, v1)
	assert.Equal(t, [2]float64{1, 0}, v2)
}
