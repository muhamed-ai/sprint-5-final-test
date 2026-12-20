package personaldata

import (
	"fmt"
)

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Метод Print выводит структуры Personal на экран
func (p Personal) Print() {
	fmt.Printf(
		"Имя: %s\nВес: %.2f\nРост: %.2f\n",
		p.Name, p.Weight, p.Height)
}
