package main

import "fmt"

func main() {
	var pilih string
	var HPPbarang, HPPmakanan float64
	var hargaBeli, ongkir, packing float64
	var totalBelanja, biayaGasListrik, biayaKemasan float64
	var produkJadi int


	fmt.Println("=======================")
	fmt.Println("=== Pilih Menu HPP ===")
	fmt.Println("= makanan atau barang =")
	fmt.Println("=======================")

	// HPP Jual Barang-Awal
	fmt.Scan(&pilih)
		if pilih == "barang" {
			fmt.Println("Harga beli barang : ")
			fmt.Scan(&hargaBeli)
			fmt.Println("Harga ongkir : ")
			fmt.Scan(&ongkir)
			fmt.Println("Harga packing : ")
			fmt.Scan(&packing)

			HPPbarang = hargaBeli + ongkir + packing
			fmt.Println("HPP barang per unit adalah : ", HPPbarang)
		}
		
		if pilih == "makanan" {
			fmt.Println("Total belanja bahan : ")
			fmt.Scan(&totalBelanja)
			fmt.Println("Biaya gas dan listrik : ")
			fmt.Scan(&biayaGasListrik)
			fmt.Println("Biaya kemasan : ")
			fmt.Scan(&biayaKemasan)
			fmt.Println("Produk yang jadi : ")
			fmt.Scan(&produkJadi)

			HPPmakanan = (totalBelanja + biayaGasListrik + biayaKemasan) / produkJadi
			fmt.Println("HPP makanan per porsi adalah : ", HPPmakanan)
		}
	// HPP Jual Barang-Selesai




	// HPP Jual Makanan-Awal






	// HPP Jual Makanan-Selesai




}
