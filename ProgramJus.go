package main

import "fmt"

func main() {
	var jus, mix, jumlah int
	var namaJus, namaMix, jawaban string
	var hargaJus, hargaMix, total float64
	var valid, lanjut bool

	menuJus := []string{"Alpukat", "Pisang", "Mangga"}

	// FOR LOOP: Mengulang transaksi
	for transaksi := 1; ; transaksi++ {

		fmt.Println("\n===== PROGRAM PEMBAYARAN JUS MIX =====")
		fmt.Println("Transaksi ke-", transaksi)

		// FOR LOOP: Menampilkan menu jus
		fmt.Println("\nMenu Jus:")
		for i := 0; i < len(menuJus); i++ {
			fmt.Printf("%d. %s - Rp11.000\n", i+1, menuJus[i])
		}

		// WHILE STYLE LOOP: Validasi pilihan jus
		valid = false
		for !valid {
			fmt.Print("Pilih jus (1-3): ")
			fmt.Scan(&jus)

			if jus >= 1 && jus <= 3 {
				valid = true
			} else {
				fmt.Println("Pilihan jus tidak tersedia!")
			}
		}

		hargaJus = 11000

		// SWITCH: Menentukan jus dan menu mix
		switch jus {
		case 1:
			namaJus = "Alpukat"
			fmt.Println("\nPilihan Mix:")
			fmt.Println("1. Pisang - Rp6.000")
			fmt.Println("2. Mangga - Rp5.000")
			fmt.Println("3. Stroberi - Rp6.000")

		case 2:
			namaJus = "Pisang"
			fmt.Println("\nPilihan Mix:")
			fmt.Println("1. Alpukat - Rp7.000")
			fmt.Println("2. Mangga - Rp5.000")
			fmt.Println("3. Stroberi - Rp6.000")

		case 3:
			namaJus = "Mangga"
			fmt.Println("\nPilihan Mix:")
			fmt.Println("1. Pisang - Rp6.000")
			fmt.Println("2. Alpukat - Rp7.000")
			fmt.Println("3. Stroberi - Rp6.000")
		}

		// WHILE STYLE LOOP: Validasi pilihan mix
		valid = false
		for !valid {
			fmt.Print("Pilih mix (1-3): ")
			fmt.Scan(&mix)

			if mix >= 1 && mix <= 3 {
				valid = true
			} else {
				fmt.Println("Pilihan mix tidak tersedia!")
			}
		}

		// NESTED SELECTION
		switch jus {
		case 1:
			switch mix {
			case 1:
				namaMix, hargaMix = "Pisang", 6000
			case 2:
				namaMix, hargaMix = "Mangga", 5000
			case 3:
				namaMix, hargaMix = "Stroberi", 6000
			}

		case 2:
			switch mix {
			case 1:
				namaMix, hargaMix = "Alpukat", 7000
			case 2:
				namaMix, hargaMix = "Mangga", 5000
			case 3:
				namaMix, hargaMix = "Stroberi", 6000
			}

		case 3:
			switch mix {
			case 1:
				namaMix, hargaMix = "Pisang", 6000
			case 2:
				namaMix, hargaMix = "Alpukat", 7000
			case 3:
				namaMix, hargaMix = "Stroberi", 6000
			}
		}

		// WHILE STYLE LOOP: Validasi jumlah pesanan
		valid = false
		for !valid {
			fmt.Print("\nMasukkan jumlah pesanan: ")
			fmt.Scan(&jumlah)

			if jumlah > 0 {
				valid = true
			} else {
				fmt.Println("Jumlah harus lebih dari 0!")
			}
		}

		// PERHITUNGAN
		total = (hargaJus + hargaMix) * float64(jumlah)

		// OUTPUT PEMBAYARAN
		fmt.Println("\n===== DETAIL PEMBAYARAN =====")
		fmt.Println("Jus            :", namaJus)
		fmt.Println("Mix            :", namaMix)
		fmt.Printf("Harga Jus      : Rp%.0f\n", hargaJus)
		fmt.Printf("Harga Mix      : Rp%.0f\n", hargaMix)
		fmt.Println("Jumlah Pesanan :", jumlah)
		fmt.Printf("TOTAL BAYAR    : Rp%.0f\n", total)

		// BOOLEAN DAN IF-ELSE
		fmt.Print("\nApakah ingin memesan lagi? (y/n): ")
		fmt.Scan(&jawaban)

		if jawaban == "y" || jawaban == "Y" {
			lanjut = true
		} else {
			lanjut = false
		}

		if !lanjut {
			fmt.Println("\nTerima kasih telah memesan!")
			break
		}
	}
}
