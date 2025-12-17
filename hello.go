package main

import "fmt"

func main() {

	// ===== DEKLARASI TIPE DATA =====
	var nama string
	var nim string
	var totalPertemuan int
	var hadir, izin, alpha int
	var i int
	var status string

	// ===== INPUT DATA SISWA =====
	fmt.Println("===== STUDENT ATTENDANCE TRACKER =====")

	fmt.Print("Masukkan Nama Siswa : ")
	fmt.Scanln(&nama)

	fmt.Print("Masukkan NIM        : ")
	fmt.Scanln(&nim)

	fmt.Print("Masukkan Total Pertemuan : ")
	fmt.Scanln(&totalPertemuan)

	// ===== PERULANGAN INPUT ABSENSI =====
	for i = 1; i <= totalPertemuan; i++ {
		fmt.Println("\nPertemuan ke-", i)
		fmt.Print("Status (Hadir/Izin/Alpha): ")
		fmt.Scanln(&status)

		// ===== PERCABANGAN =====
		if status == "Hadir" || status == "hadir" {
			hadir = hadir + 1
		} else if status == "Izin" || status == "izin" {
			izin = izin + 1
		} else if status == "Alpha" || status == "alpha" {
			alpha = alpha + 1
		} else {
			fmt.Println("Status tidak valid, otomatis Alpha")
			alpha = alpha + 1
		}
	}

	// ===== PERHITUNGAN PERSENTASE =====
	persentase := float64(hadir) / float64(totalPertemuan) * 100

	// ===== OUTPUT REKAP =====
	fmt.Println("\n===== REKAP KEHADIRAN =====")
	fmt.Println("Nama Siswa       :", nama)
	fmt.Println("NIM              :", nim)
	fmt.Println("Total Pertemuan  :", totalPertemuan)
	fmt.Println("Hadir            :", hadir)
	fmt.Println("Izin             :", izin)
	fmt.Println("Alpha            :", alpha)
	fmt.Printf("Persentase Hadir : %.2f%%\n", persentase)

	// ===== PERCABANGAN PENENTUAN KELULUSAN =====
	if persentase >= 75 {
		fmt.Println("Keterangan       : LULUS ABSENSI")
	} else {
		fmt.Println("Keterangan       : TIDAK LULUS ABSENSI")
	}
}
