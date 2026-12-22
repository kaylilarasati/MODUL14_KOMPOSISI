package main
import "fmt"
func main() {
	var bilangan, j, jumlah int
	fmt.Scan(&bilangan)
	for j = 1; j <= bilangan; j++{
		if bilangan%j == 0 {
			jumlah++
		}
	}
	if jumlah == 2 {
		fmt.Println("prima")
	}else{
		fmt.Println("bukan prima")
	}
}

// program BilanganPrima
// kamus
// 	bilangan, j, jumlah : integer
// algoritma
// 	input(bilangan)
// 	jumlah = 0
// 	for j = 1 to bilangan do
// 		if bilangan mod j == 0 then
// 			jumlah = jumlah + 1
// 		endif
// 	endfor
// 	if jumlah == 2 then
// 		output("prima")
// 	else
// 		output("bukan prima")
// 	endif
// endprogram