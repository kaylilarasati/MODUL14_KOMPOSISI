package main
import "fmt"
func main() {
	var bilangan, j int
	fmt.Scan(&bilangan)
	for j = 1; j <= bilangan; j+=1 {
		if bilangan%j == 0 {
			fmt.Printf("%d ", j)
		}
	}
}

// program FaktorBilangan
// kamus
// 	bilangan, j : integer
// algoritma
// 	input(bilangan)
// 	for j := 1 to bilangan do
// 		if bilangan mod j == 0 then
// 			output(j)
// 		endif
// 	endfor
// endprogram