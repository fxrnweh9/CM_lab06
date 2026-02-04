package main

import (
	"fmt"
	"math"
)

func fEuler(x, y float64) float64 {
	return y
}

func exactEuler(x float64) float64 {
	return math.Exp(x)
}

func Euler(x0, y0, xTarget, h float64) float64 {
	steps := int(math.Round((xTarget - x0) / h))
	x := x0
	y := y0

	for i := 0; i < steps; i++ {
		y = y + h*fEuler(x, y)
		x = x + h
	}
	return y
}

func ModifiedEuler(x0, y0, xTarget, h float64) float64 {
	steps := int(math.Round((xTarget - x0) / h))
	x := x0
	y := y0

	for i := 0; i < steps; i++ {
		k1 := fEuler(x, y)
		yp := y + h*k1
		k2 := fEuler(x+h, yp)
		y = y + (h/2)*(k1+k2)
		x = x + h
	}
	return y
}

func RK4(x0, y0, xTarget, h float64) float64 {
	steps := int(math.Round((xTarget - x0) / h))
	x := x0
	y := y0

	for i := 0; i < steps; i++ {
		k1 := fEuler(x, y)
		k2 := fEuler(x+h/2, y+h*k1/2)
		k3 := fEuler(x+h/2, y+h*k2/2)
		k4 := fEuler(x+h, y+h*k3)
		y = y + (h/6)*(k1+2*k2+2*k3+k4)
		x = x + h
	}
	return y
}

func TaylorExp(x0, y0, xTarget float64, order int) float64 {
	dx := xTarget - x0
	res := y0
	term := y0

	for k := 1; k <= order; k++ {
		term *= dx / float64(k)
		res += term
	}
	return res
}

func main() {
	x0 := 0.0
	y0 := 1.0
	xTarget := 1.0
	h := 0.1
	order := 8

	e := Euler(x0, y0, xTarget, h)
	me := ModifiedEuler(x0, y0, xTarget, h)
	rk := RK4(x0, y0, xTarget, h)
	t := TaylorExp(x0, y0, xTarget, order)
	ex := exactEuler(xTarget)

	fmt.Println("Euler:         ", e, "error:", math.Abs(ex-e))
	fmt.Println("Modified Euler:", me, "error:", math.Abs(ex-me))
	fmt.Println("RK4:           ", rk, "error:", math.Abs(ex-rk))
	fmt.Println("Taylor:        ", t, "error:", math.Abs(ex-t))
	fmt.Println("Exact:         ", ex)
}
