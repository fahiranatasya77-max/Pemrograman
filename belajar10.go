package main

import "fmt"

// 1. Definisi Struct Dasar
type MahasiswaDasar struct {
	Nama  string
	Umur  int
	Aktif bool
}

// 2. Definisi Nested Struct (Struct di dalam Struct)
type Alamat struct {
	Kota  string
	Jalan string
}

type MahasiswaLengkap struct {
	Nama   string
	Umur   int
	Alamat Alamat // Menyisipkan struct Alamat sebagai tipe data
}

// 3. Fungsi dengan Pointer ke Struct untuk mengubah data asli
func ubahUmur(m *MahasiswaLengkap) {
	// Di Go, untuk pointer struct Anda bisa langsung menulis m.Umur
	// tanpa harus menulis (*m).Umur
	m.Umur = 25
}

func main() {
	// Cara 1: Deklarasi dengan var lalu isi field satu per satu
	var mhs1 MahasiswaDasar
	mhs1.Nama = "Fahira"
	mhs1.Umur = 18
	mhs1.Aktif = true
	fmt.Println("Data mhs1:", mhs1)

	// Cara 2: Deklarasi langsung dengan nilai awal (Struct Literal)
	mhs2 := MahasiswaDasar{
		Nama:  "Rara",
		Umur:  20,
		Aktif: false,
	}
	fmt.Println("Nama mhs2:", mhs2.Nama)
	fmt.Println("Umur mhs2:", mhs2.Umur)

	fmt.Println("----------------------------")

	// Cara 3: Menggunakan Nested Struct
	mhs := MahasiswaLengkap{
		Nama: "Arini",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Tinambung",
			Jalan: "Jl. Tinambung",
		},
	}
	fmt.Println("Kota Arini:", mhs.Alamat.Kota) // Output: Tinambung

	fmt.Println("----------------------------")

	// Cara 4: Mengubah data struct lewat fungsi menggunakan Pointer (&)
	m := MahasiswaLengkap{Nama: "Alwan", Umur: 19}
	ubahUmur(&m)
	fmt.Println("Umur Alwan setelah diubah:", m.Umur) // Output: 25
}
