package main
import "fmt"
func main() {
	var b1, b2, b3, max, min int
	fmt.Scan(&b1, &b2, &b3)
	if b1 > b2{
		max = b1
		min = b2
	} else {
		max = b2
		min = b1
	}
	if b3 > max {
		max = b3
	}
	if b3 < min {
		min = b3
	}
	fmt.Printf("Besar: %d\n", max)
	fmt.Printf("Kecil: %d\n", min)
}

// program BesarKecil
// kamus
// 	b1, b2, b3, max, min : integer
// algoritma
// 	input(b1, b2, b3)
// 	if b1 > b2 then
// 		max := b1
// 		min := b2
// 	else
// 		max := b2
// 		min := b1
// 	end if	
// 	if b3 > max then
// 		max := b3
// 	end if
// 	if b3 < min then
// 		min := b3
// 	endif
// 	output("Besar: ", max)
// 	output("Kecil: ", min)
// endprogram