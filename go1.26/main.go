package main

import "fmt"

type Processor struct {
	Name string
}

// Generics Method: メソッド自体が型パラメータ [T any] を持つ
func (p *Processor) Process[T any](value T) {
	fmt.Printf("[%s] Value: %v, Type: %T\n", p.Name, value, value)
}

func main() {
	p := &Processor{Name: "MyProcessor"}

	// 型パラメータを明示的に指定して呼び出し
	p.Process[int](42)
	p.Process[string]("Hello, Generics Method!")

	// 型推論を利用して呼び出し
	p.Process(3.14)
}
