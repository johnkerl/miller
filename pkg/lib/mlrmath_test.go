package lib

import (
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
