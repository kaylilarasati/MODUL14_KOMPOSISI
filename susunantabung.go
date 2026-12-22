package main
import "fmt"
func main() {
	var w1, w2, w3, w4 string
	var percobaan int
	var berhasil bool

	berhasil = true
	for percobaan = 1; percobaan <= 5; percobaan++ {
		fmt.Scan(&w1, &w2, &w3, &w4)

		if w1 !="merah" || w2 !="putih" || w3 !="biru" || w4 !="kuning" {
			berhasil = false
		}
	}
	fmt.Println("BERHASIL:", berhasil)
}

// program SusunanTabung
// kamus
// 	var w1, w2, w3, w4 string
// 	var percobaan : integer
// 	var berhasil : boolean
// algoritma
// 	berhasil = true
// 	for percobaan = 1 to 5 do
// 		input(w1, w2, w3, w4)
// 		if w1 != "merah" or w2 != "putih" or w3 != "biru" or w4 != "kuning" then
// 			berhasil = false
// 		endif
// 	endfor
// 	output("BERHASIL: ", berhasil)
// endprogram