package main

import(
	"fmt"
	"math"
)

func luasLingkaran(r float64)float64{
	return math.Pi * r * r
}

func kelilingLingkaran(r float64)float64{
	return 2 * math.Pi * r
}

func main(){
	var radius float64 = 7.0

	var luas float64 = luasLingkaran(radius)
	var keliling float64 = kelilingLingkaran(radius)

	fmt.Println("Radius:", radius)
	fmt.Println("Luas Lingkaran:", luas)
	fmt.Println("Keliling Lingkaran:", keliling)
}
