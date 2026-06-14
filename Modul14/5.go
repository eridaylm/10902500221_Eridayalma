package main

import "fmt"

type Buku struct {
	id, judul, penulis, penerbit string
	eksemplar, tahun, rating     int
}

func DaftarkanBuku() []Buku {
	var n int
	fmt.Scan(&n)
	
	pustaka := make([]Buku, n)
	for i := range pustaka {
		fmt.Scan(&pustaka[i].id, &pustaka[i].judul, &pustaka[i].penulis,
			&pustaka[i].penerbit, &pustaka[i].eksemplar, &pustaka[i].tahun, &pustaka[i].rating)
	}
	return pustaka
}

func CetakTerfavorit(pustaka []Buku) {
	if len(pustaka) == 0 {
		return
	}
	idxMax := 0
	for i := 1; i < len(pustaka); i++ {
		if pustaka[i].rating > pustaka[idxMax].rating {
			idxMax = i
		}
	}
	b := pustaka[idxMax]
	fmt.Println(b.judul, b.penulis, b.penerbit, b.tahun)
}

func UrutBuku(pustaka []Buku) {
	for i := 1; i < len(pustaka); i++ {
		temp := pustaka[i]
		j := i - 1
		for j >= 0 && pustaka[j].rating < temp.rating {
			pustaka[j+1] = pustaka[j]
			j--
		}
		pustaka[j+1] = temp
	}
}

func Cetak5Terbaru(pustaka []Buku) {
	limit := min(5, len(pustaka))
	for i := 0; i < limit; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(pustaka[i].judul)
	}
	fmt.Println()
}

func CariBuku(pustaka []Buku, r int) {
	low, high := 0, len(pustaka)-1
	for low <= high {
		mid := (low + high) / 2
		if pustaka[mid].rating == r {
			b := pustaka[mid]
			fmt.Println(b.judul, b.penulis, b.penerbit, b.tahun, b.eksemplar, b.rating)
			return
		} else if pustaka[mid].rating > r {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	fmt.Println("Tidak ada buku dengan rating seperti itu")
}

func main() {
	pustaka := DaftarkanBuku()

	CetakTerfavorit(pustaka)

	UrutBuku(pustaka)
	Cetak5Terbaru(pustaka)

	var r int
	fmt.Scan(&r)
	CariBuku(pustaka, r)
}