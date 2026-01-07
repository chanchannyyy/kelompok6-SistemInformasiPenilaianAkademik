package main

import "fmt"

// --- STRUKTUR DATA ---

type Grade struct {
	Subject string
	Score   float64
}

type Student struct {
	Name          string
	Grades        []Grade
	MistakePoints int
}

// --- METHOD ---

// Menambah nilai (Tanpa tanggal karena "time" tidak boleh dipakai)
func (s *Student) AddGrade(subject string, score float64) {
	grade := Grade{
		Subject: subject,
		Score:   score,
	}
	s.Grades = append(s.Grades, grade)
	fmt.Printf(">> Berhasil: %s = %.2f\n", subject, score)
}

// Menambah poin kesalahan
func (s *Student) AddMistakePoints(points int) {
	s.MistakePoints += points
	fmt.Printf(">> Poin bertambah %d. Total: %d\n", points, s.MistakePoints)
	if s.MistakePoints >= 80 {
		fmt.Printf("⚠️ PERINGATAN: Siswa %s KENA SKORS!\n", s.Name)
	}
}

// Menghitung rata-rata
func (s *Student) CalculatePerformance() float64 {
	if len(s.Grades) == 0 {
		return 0.0
	}
	total := 0.0
	for _, grade := range s.Grades {
		total += grade.Score
	}
	return total / float64(len(s.Grades))
}

// Menampilkan status
func (s *Student) DisplayStatus() {
	fmt.Println("\n--- STATUS SISWA ---")
	fmt.Printf("Nama      : %s\n", s.Name)
	fmt.Printf("Rata-rata : %.2f\n", s.CalculatePerformance())
	fmt.Printf("Poin Salah: %d\n", s.MistakePoints)

	if s.MistakePoints >= 80 {
		fmt.Println("Status    : SKORS")
	} else {
		fmt.Println("Status    : AKTIF")
	}

	fmt.Println("\n[History Nilai]")
	if len(s.Grades) == 0 {
		fmt.Println("- Belum ada data -")
	} else {
		for i, grade := range s.Grades {
			fmt.Printf("%d. %s : %.2f\n", i+1, grade.Subject, grade.Score)
		}
	}
	fmt.Println("--------------------")
}

// --- MAIN (HANYA MENGGUNAKAN FMT) ---

func main() {
	var name string
	var choice int

	fmt.Println("=== SYSTEM PENILAIAN AKADEMIK MAHASISWA ===")
	fmt.Println("Catatan: Gunakan '_' pengganti spasi (Contoh: Budi_Santoso)")
	fmt.Print("Masukkan Nama Siswa: ")

	// Menggunakan Scan, bukan Scanln/bufio
	fmt.Scan(&name)

	student := Student{Name: name}

	// Loop manual menggunakan for true
	for {
		fmt.Println("\nMENU:")
		fmt.Println("1. Tambah Nilai")
		fmt.Println("2. Tambah Poin Pelanggaran")
		fmt.Println("3. Lihat Status")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih (1-4): ")

		fmt.Scan(&choice)

		if choice == 1 {
			var subject string
			var score float64

			fmt.Print("Masukkan Mapel (Satu_Kata): ")
			fmt.Scan(&subject)

			fmt.Print("Masukkan Nilai (Desimal pakai titik): ")
			fmt.Scan(&score)

			student.AddGrade(subject, score)

		} else if choice == 2 {
			var points int
			fmt.Print("Masukkan Jumlah Poin: ")
			fmt.Scan(&points)
			student.AddMistakePoints(points)

		} else if choice == 3 {
			student.DisplayStatus()

		} else if choice == 4 {
			fmt.Println("Keluar program.")
			break // Menghentikan loop

		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
