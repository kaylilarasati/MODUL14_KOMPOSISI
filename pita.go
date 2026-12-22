// package main

// import "fmt"

// func main() {
// 	var n, i int
// 	var bunga, pita string

// 	fmt.Print("N: ")
// 	fmt.Scan(&n)

// 	for i = 1; i <= n; i++ {
// 		fmt.Print("Bunga ", i, ": ")
// 		fmt.Scan(&bunga)
// 		pita = pita + bunga + " - "
// 	}

// 	fmt.Println("Pita:", pita)
// }

// program PitaBunga

// kamus
//     n, i : integer
//     bunga, pita : string

// algoritma
//     pita ← ""
//     output("N: ")
//     input(n)

//     for i ← 1 to n do
//         output("Bunga ", i, ": ")
//         input(bunga)
//         pita ← pita + bunga + " - "
//     endfor

//     output("Pita: ", pita)
// endprogram




package main
import "fmt"

func main() {
	var bunga, pita string
	var jumlah int

	fmt.Print("Bunga 1: ")
	fmt.Scan(&bunga)
	for bunga != "SELESAI" {
		pita = pita + bunga + " - "
		jumlah++

		fmt.Print("Bunga ", jumlah+1, ": ")
		fmt.Scan(&bunga)
	}
	fmt.Println("Pita:", pita)
	fmt.Println("Bunga:", jumlah)
}

// program PitaBungaSelesai

// kamus
//     bunga, pita : string
//     jumlah : integer

// algoritma
//     pita ← ""
//     jumlah ← 0
//     output("Bunga 1: ")
//     input(bunga)

//     while bunga ≠ "SELESAI" do
//         pita ← pita + bunga + " - "
//         jumlah ← jumlah + 1
//         output("Bunga ", jumlah + 1, ": ")
//         input(bunga)
//     endwhile

//     output("Pita: ", pita)
//     output("Bunga: ", jumlah)
// endprogram