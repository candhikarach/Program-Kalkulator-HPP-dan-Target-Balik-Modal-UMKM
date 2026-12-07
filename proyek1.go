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

	fmt.Println("=======================")
	fmt.Println("=== Pilih Menu HPP ===")
	fmt.Println("= makanan atau barang =")
	fmt.Println("=======================")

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
		fmt.Println("HPP barang per unit adalah : ", HPPakhir)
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
		fmt.Println("HPP makanan per porsi adalah : ", HPPakhir)
	} else {
		fmt.Println("ERROR, input tidak valid")
	}
	// HPP Jual Makanan-Selesai

	// Target Keuntungan
	fmt.Println("Masukan persentase keuntungan yang diinginkan (%) : ")
	fmt.Scan(&persentaseUntung)

	fmt.Println("Apakah dijual lewat aplikasi online (potongan 20%) ? (y/n) : ")
	fmt.Scan(&tanyaOnline)

	if tanyaOnline == "y" || tanyaOnline == "Y" {
		online = true
	} else {
		online = false
	}

	labaPerUnit = HPPakhir * (persentaseUntung / 100.0)
	hargaJualNormal = HPPakhir + labaPerUnit

	fmt.Println("---------------------------------------")
	fmt.Println("Laba per unit/porsi :", labaPerUnit)
	fmt.Println("Harga Jual Normal   :", hargaJualNormal)

	if online {
		hargaJualOnline = hargaJualNormal / 0.80
		fmt.Println("Harga Jual Online   :", hargaJualOnline)
	}

}
