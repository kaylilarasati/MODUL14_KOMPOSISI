package main 
import "fmt"
func main() {
	var bilangan, j int
	fmt.Scan(&bilangan)
	for j = 1; j <= bilangan; j+=1 {
		if j%2 != 0 {
			fmt.Printf("%d ", j)
		}
	}
}

// program BilanganGanjil
// kamus
//     bilangan, j : integer
// algoritma
// 	input(bilangan)
// 	for j := 1 to bilangan do
// 		if j mod 2 != 0 then
// 			output(j)
// 		end if
// 	end for
// endprogram