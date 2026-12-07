package main

import "fmt"

func main() {
	var pilih string
	var HPPakhir float64
	var hargaBeli, ongkir, packing float64
	var totalBelanja, biayaGasListrik, biayaKemasan float64
	var produkJadi int
	var tanyaOnline string
	var online bool
	var persentaseUntung, labaPerUnit, hargaJualNormal, hargaJualOnline float64
	var modalAwal, akumulasiLaba float64
	var jumlahTerjual, targetHarian, estimasiHari int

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

		HPPakhir = hargaBeli + ongkir + packing
		fmt.Println("HPP barang per unit : Rp", int(HPPakhir))
	} else if pilih == "makanan" {
		fmt.Println("Total belanja bahan : ")
		fmt.Scan(&totalBelanja)
		fmt.Println("Biaya gas dan listrik : ")
		fmt.Scan(&biayaGasListrik)
		fmt.Println("Biaya kemasan : ")
		fmt.Scan(&biayaKemasan)
		fmt.Println("Produk yang jadi : ")
		fmt.Scan(&produkJadi)

		HPPakhir = (totalBelanja + biayaGasListrik + biayaKemasan) / float64(produkJadi)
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
}
