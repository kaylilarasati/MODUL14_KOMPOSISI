// package main
// import "fmt"
// func main() {
// 	var k int
// 	var x, f float64

// 	fmt.Print("Nilai K = ")
// 	fmt.Scan(&k)

// 	x = float64(k)
// 	f = ((4*x + 2) * (4*x + 2)) / ((4*x + 1) * (4*x + 3))

// 	fmt.Printf("Nilai f(K) = %.10f\n", f)
// }


package main
import "fmt"
func main() {
	var k, i int
	var x, hasil float64

	fmt.Print("Nilai K = ")
	fmt.Scan(&k)

	hasil = 1
	for i = 0; i <= k; i++ {
		x = float64(i)
		hasil = hasil * ((4*x + 2) * (4*x + 2)) / ((4*x + 1) * (4*x + 3))
	}

	fmt.Printf("Nilai akar 2 = %.10f\n", hasil)
}
