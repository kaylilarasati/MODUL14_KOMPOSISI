// package main

// import "fmt"

// func main() {
// 	var kiri, kanan float64

// 	for kiri < 9 && kanan < 9 {
// 		fmt.Print("Masukan berat belanjaan di kedua kantong: ")
// 		fmt.Scan(&kiri, &kanan)
// 	}

// 	fmt.Println("Proses selesai.")
// }

package main
import "fmt"
func main() {
	var kiri, kanan, selisih float64
	var selesai bool

	for !selesai {
		fmt.Print("Masukan berat belanjaan di kedua kantong: ")
		fmt.Scan(&kiri, &kanan)

		if kiri < 0 || kanan < 0 || kiri+kanan > 150 {
			selesai = true
		} else {
			selisih = kiri - kanan
			if selisih < 0 {
				selisih = -selisih
			}
			fmt.Println("Sepeda motor pak Andi akan oleng:", selisih >= 9)
		}
	}
	fmt.Println("Proses selesai.")
}
