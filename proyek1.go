package main

import "fmt"

func main() {
	var pilih string
	var HPPakhir float64
	var hargaBeli, ongkir, packing float64
	var totalBelanja, tenagaKerja, biayaKemasan float64
	var overhead float64
	var produkJadi int
	var tanyaOnline, lanjut string
	var online bool
	var persentaseUntung, labaPerUnit, hargaJualNormal, hargaJualOnline float64
	var modalAwal, akumulasiLaba float64
	var jumlahTerjual, targetHarian, estimasiHari int

	lanjut = "y"

	for lanjut == "y" || lanjut == "Y" {

		fmt.Println("-----------------------")
		fmt.Println("----- Pilih Menu ------")
		fmt.Println("- makanan atau barang -")
		fmt.Println("-----------------------")

		fmt.Scan(&pilih)
		// HPP Jual Barang-Awal
		if pilih == "barang" {
			fmt.Println("Harga beli barang : ")
			fmt.Scan(&hargaBeli)
			fmt.Println("Harga ongkir : ")
			fmt.Scan(&ongkir)
			fmt.Println("Harga packing : ")
			fmt.Scan(&packing)
			fmt.Println("Biaya tenaga kerja : ")
			fmt.Scan(&tenagaKerja)

			HPPakhir = (hargaBeli + ongkir + packing + tenagaKerja)
			fmt.Println("HPP barang per unit   : Rp", int(HPPakhir))
		} else if pilih == "makanan" {
			fmt.Println("Total belanja bahan : ")
			fmt.Scan(&totalBelanja)
			fmt.Println("Biaya kemasan : ")
			fmt.Scan(&biayaKemasan)
			fmt.Println("Produk yang jadi : ")
			fmt.Scan(&produkJadi)
			fmt.Println("Biaya tenaga kerja : ")
			fmt.Scan(&tenagaKerja)

			if produkJadi <= 0 {
				fmt.Println("ERROR, produk yang jadi minimal 1 porsi!")
				continue
			}

			overhead = (totalBelanja + tenagaKerja + biayaKemasan) * 0.10
			HPPakhir = (totalBelanja + tenagaKerja + biayaKemasan + overhead) / float64(produkJadi)
			fmt.Println("Biaya overhead (10%)  : Rp", int(overhead))
			fmt.Println("HPP makanan per porsi : Rp", int(HPPakhir))
		} else {
			fmt.Println("ERROR, input tidak valid")
		}
		// HPP Jual Makanan-Selesai

		// Target Keuntungan
		fmt.Println("Masukan persentase keuntungan yang diinginkan (%) : ")
		fmt.Scan(&persentaseUntung)

		fmt.Println("Apakah dijual lewat aplikasi online (potongan 20%) ? (y/n) : ")
		fmt.Scan(&tanyaOnline)

		// Opsi online
		if tanyaOnline == "y" || tanyaOnline == "Y" {
			online = true
		} else {
			online = false
		}

		// Menghitung keuntungan
		labaPerUnit = HPPakhir * (persentaseUntung / 100.0)
		hargaJualNormal = HPPakhir + labaPerUnit

		fmt.Println("---------------------------------------")
		fmt.Println("Laba per unit/porsi : Rp", int(labaPerUnit))
		fmt.Println("Harga Jual Normal   : Rp", int(hargaJualNormal))

		if online {
			hargaJualOnline = hargaJualNormal / 0.80
			fmt.Println("Harga Jual Online   : Rp", int(hargaJualOnline))
		}

		// Target balik modal
		fmt.Println("------------------------")
		fmt.Println("Masukan modal awal (Rp) : ")
		fmt.Scan(&modalAwal)

		fmt.Println("------------------------")
		fmt.Println("Masukan target penjualan per hari (unit/porsi) : ")
		fmt.Scan(&targetHarian)

		if modalAwal <= 0 {
			fmt.Println("ERROR, modal awal tidak boleh kurang dari atau sama dengan 0")
		}

		akumulasiLaba = 0.0
		jumlahTerjual = 0
		for akumulasiLaba < modalAwal {
			akumulasiLaba = akumulasiLaba + labaPerUnit
			jumlahTerjual = jumlahTerjual + 1
		}

		// Menghitung estimasi hari balik modal (pembulatan ke atas dengan modulus)
		estimasiHari = jumlahTerjual / targetHarian
		if jumlahTerjual%targetHarian > 0 {
			estimasiHari = estimasiHari + 1
		}

		fmt.Println("=======================================")
		fmt.Println("Target Balik Modal  :", jumlahTerjual, "unit/porsi terjual")
		fmt.Println("Total Laba Terkumpul: Rp", int(akumulasiLaba))
		fmt.Println("Estimasi Waktu BEP  :", estimasiHari, "hari")
		fmt.Println("=======================================")

		fmt.Println("Hitung produk lainnya? (y/n) : ")
		fmt.Scan(&lanjut)

	}

	fmt.Println("Terima kasih telah menggunakan Kalkulator UMKM!")

}
