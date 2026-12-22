package main
import "fmt"
func main() {
	var n, j, jumlah int
	fmt.Scan(&n)
	for j = 1; j <= n; j+=1 {
		if j%2 != 0 {
			jumlah ++
		}
	}
	fmt.Printf("Terdapat %d bilangan ganjil", jumlah)
}

// program BanyakGanjil
// kamus
// 	n, j, jumlah : integer
// algoritma
// 	input(n)
// 	jumlah = 0
// 	for j = 1 to n do
// 		if j mod 2 != 0 then
// 			jumlah = jumlah + 1
// 		end if
// 	end for
// 	output("Terdapat ", jumlah, " bilangan ganjil")
// endprogram
