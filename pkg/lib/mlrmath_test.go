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

func TestLogisticRegressionLargeX(t *testing.T) {
	xs := []float64{1, 2, 3, 4, 5, 6, 7, 8}
	ys := []float64{0, 1, 0, 1, 0, 1, 1, 1}

	for _, tc := range []struct {
		name          string
		scale, offset float64
	}{
		{"incomes", 10000, 0},
		{"epoch seconds", 60, 1765000000},
		{"small and offset", 0.001, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scaled := make([]float64, len(xs))
			for i := range xs {
				scaled[i] = tc.offset + tc.scale*xs[i]
			}
			m, b := LogisticRegression(scaled, ys)

			dldm := 0.0
			dldb := 0.0
			for i := range xs {
				p := lrp(scaled[i], m, b)
				dldm += xs[i] * (ys[i] - p)
				dldb += ys[i] - p
			}
			assert.InDelta(t, 0.0, dldm, 1e-6)
			assert.InDelta(t, 0.0, dldb, 1e-6)
		})
	}
}
