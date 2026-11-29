package tools

type Calculator struct{}

type CalculatorInput struct {
	A         float64 `json:"a"`
	B         float64 `json:"b"`
	Operation string  `json:"operation"`
}

func (c *Calculator) Name() string {
	return "calculator"
}

func (c *Calculator) Description() string {
	return "Performs addition, subtraction, multiplication and division"
}
