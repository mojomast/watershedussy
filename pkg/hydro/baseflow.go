package hydro

// Alpha is the recession constant for the linear reservoir baseflow model.
const Alpha = 0.9

// ComputeBaseflow runs the linear reservoir model over a time series of effective precipitation inputs.
// Baseflow_t = alpha * Baseflow_{t-1} + (1 - alpha) * Input_t.
func ComputeBaseflow(inputs []float64, initialBaseflow float64) []float64 {
	baseflows := make([]float64, len(inputs))
	bf := initialBaseflow
	for i, input := range inputs {
		bf = Alpha*bf + (1-Alpha)*input
		if bf < 0 {
			bf = 0
		}
		baseflows[i] = bf
	}
	return baseflows
}
