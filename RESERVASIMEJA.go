package main
import "fmt"

const MAX = 500

// ======================
// STRUCT
// ======================

type Meja struct { // menyimpan data meja 
	Nomor      int
	Kapasitas  int
	Status     string
	TotalOrder int
}

type Pelanggan struct { // menyimpan data pelanggan
	ID       int
	Nama     string
	Telepon  string
}

type Reservasi struct { // menyimpan data reservasi
	NamaPelanggan string
	NomorMeja     int
	Tanggal       string
	Jam           string
}

// ======================
// VARIABEL GLOBAL
// ======================

var daftarMeja [10]Meja // array untuk simpan data meja, max meja = 10
var jumlahMeja int

var daftarPelanggan [MAX]Pelanggan // array untuk simpan data pelanggan, max pelanggan = 500
var jumlahPelanggan int

var daftarReservasi [MAX]Reservasi // array untuk simpan data reservasi, max reservasi = 500
var jumlahReservasi int

// ======================
// MAIN MENU              
// ======================

func main() {
	var pilihan int

	for {
		fmt.Println("\n=============== RESERVARESTO ===============")
		fmt.Println("1. Data Meja")
		fmt.Println("2. Data Pelanggan")
		fmt.Println("3. Reservasi")
		fmt.Println("4. Cari Meja")
		fmt.Println("5. Urutkan Kapasitas Meja")
		fmt.Println("6. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("MENU: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			menuMeja()
		case 2:
			menuPelanggan()
		case 3:
			menuReservasi()
		case 4:
			menuPencarian()
		case 5:
			menuPengurutan()
		case 6:
			menuStatistik()
		case 0:
			fmt.Println("Terima kasih!")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

// ======================
// MENU MEJA
// ======================

func menuMeja() { // 
	var pilih int

	fmt.Println("\n========== DATA MEJA ==========")
	fmt.Println("1. Tambah Meja") 
	fmt.Println("2. Lihat Meja")
	fmt.Println("3. Update Meja")
	fmt.Println("4. Hapus Meja")
	fmt.Println("0. Kembali")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		tambahMeja()
	case 2:
		lihatMeja()
	case 3:
		updateMeja()
	case 4:
		hapusMeja()
	case 0:
		return
	default:
		fmt.Println("Pilihan tidak valid!")
	}
}

func tambahMeja() { // tambah data meja baru ke array daftarMeja
	if jumlahMeja >= 10 {
		fmt.Println("Data meja penuh!")
		return
	}

	var nomor int

	fmt.Print("Nomor Meja: ")
	fmt.Scan(&nomor)

	// Cek nomor meja sudah ada atau belum, supaya tidak ada nomor meja yang sama
	for i := 0; i < jumlahMeja; i++ {
		if daftarMeja[i].Nomor == nomor {
			fmt.Println("Nomor meja sudah digunakan!")
			return
		}
	}

	daftarMeja[jumlahMeja].Nomor = nomor

	fmt.Print("Kapasitas: ")
	fmt.Scan(&daftarMeja[jumlahMeja].Kapasitas)

	daftarMeja[jumlahMeja].Status = "Tersedia"
	daftarMeja[jumlahMeja].TotalOrder = 0

	jumlahMeja++ // tambah jumlah meja setelah berhasil menambahkan meja baru

	fmt.Println("Meja berhasil ditambahkan!")
}

func lihatMeja() { // tampilkan semua data meja yang ada di array daftarMeja
	if jumlahMeja == 0 {
		fmt.Println("Belum ada data meja!")
		return
	}

	fmt.Println("\n========== DAFTAR MEJA ==========")

	for i := 0; i < jumlahMeja; i++ { // tampilkan semua data meja 
		fmt.Printf(
			"Meja %d | Kapasitas %d | %s | Total Pesanan %d\n",
			daftarMeja[i].Nomor,
			daftarMeja[i].Kapasitas,
			daftarMeja[i].Status,
			daftarMeja[i].TotalOrder,
		)
	}
}

func updateMeja() { // update data meja berdasarkan nomor meja
	if jumlahMeja == 0 {
		fmt.Println("Belum ada data meja!")
		return
	}

	var nomor int

	fmt.Print("Masukkan nomor meja: ")
	fmt.Scan(&nomor)

	for i := 0; i < jumlahMeja; i++ {
		if daftarMeja[i].Nomor == nomor {

			fmt.Print("Kapasitas baru: ")
			fmt.Scan(&daftarMeja[i].Kapasitas)

			fmt.Println("Data meja berhasil diperbarui!")
			return
		}
	}

	fmt.Println("Meja tidak ditemukan!")
}

func hapusMeja() { // hapus data meja berdasarkan nomor meja
	if jumlahMeja == 0 {
		fmt.Println("Belum ada data meja!")
		return
	}

	var nomor int

	fmt.Print("Masukkan nomor meja: ")
	fmt.Scan(&nomor)

	for i := 0; i < jumlahMeja; i++ {
		if daftarMeja[i].Nomor == nomor {

			// Geser data ke kiri, supaya tidak ada data kosong di tengah array
			for j := i; j < jumlahMeja-1; j++ {
				daftarMeja[j] = daftarMeja[j+1]
			}

			jumlahMeja--

			fmt.Println("Meja berhasil dihapus!")
			return
		}
	}

	fmt.Println("Meja tidak ditemukan!")
}

// ======================
// MENU PELANGGAN
// ======================

func menuPelanggan() {
	var pilih int

	fmt.Println("\n====== DATA PELANGGAN ======")
	fmt.Println("1. Tambah Pelanggan")
	fmt.Println("2. Update Pelanggan")
	fmt.Println("3. Hapus Pelanggan")
	fmt.Println("4. Lihat Pelanggan")
	fmt.Println("0. Kembali")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		tambahPelanggan()
	case 2:
		updatePelanggan()
	case 3:
		hapusPelanggan()
	case 4:
		lihatPelanggan()
	case 0:
		return
	default:
		fmt.Println("Pilihan tidak valid!")
	}
}

func tambahPelanggan() {
	if jumlahPelanggan >= MAX {
		fmt.Println("Data pelanggan penuh!")
		return
	}

	var p Pelanggan

	p.ID = jumlahPelanggan + 1 // membuat ID pelanggan secara otomatis

	fmt.Print("Nama Pelanggan: ")
	fmt.Scan(&p.Nama)

	fmt.Print("Nomor Telepon: ")
	fmt.Scan(&p.Telepon)

	daftarPelanggan[jumlahPelanggan] = p 
	jumlahPelanggan++

	fmt.Println("Pelanggan berhasil ditambahkan!")
}

func lihatPelanggan() {
	if jumlahPelanggan == 0 {
		fmt.Println("Belum ada data pelanggan!")
		return
	}

	fmt.Println("\n====== DAFTAR PELANGGAN ======")

	for i := 0; i < jumlahPelanggan; i++ {
		fmt.Printf(
			"ID: %d | Nama: %s | Telepon: %s\n",
			daftarPelanggan[i].ID,
			daftarPelanggan[i].Nama,
			daftarPelanggan[i].Telepon,
		)
	}
}

func updatePelanggan() {
	if jumlahPelanggan == 0 {
		fmt.Println("Belum ada data pelanggan!")
		return
	}

	var telepon string

	fmt.Print("Masukkan nomor telepon pelanggan: ")
	fmt.Scan(&telepon)

	for i := 0; i < jumlahPelanggan; i++ {

		if daftarPelanggan[i].Telepon == telepon { // cari pelanggan berdasarkan nomor telepon

			fmt.Print("Nama baru: ")
			fmt.Scan(&daftarPelanggan[i].Nama)

			fmt.Print("Nomor telepon baru: ")
			fmt.Scan(&daftarPelanggan[i].Telepon)

			fmt.Println("Data pelanggan berhasil diperbarui!")
			return
		}
	}

	fmt.Println("Pelanggan tidak ditemukan!")
}

func hapusPelanggan() {
	if jumlahPelanggan == 0 {
		fmt.Println("Belum ada data pelanggan!")
		return
	}

	var telepon string

	fmt.Print("Masukkan nomor telepon pelanggan: ")
	fmt.Scan(&telepon)

	for i := 0; i < jumlahPelanggan; i++ {

		if daftarPelanggan[i].Telepon == telepon {

			// Geser data ke kiri, supaya tidak ada data kosong di tengah array
			for j := i; j < jumlahPelanggan-1; j++ {
				daftarPelanggan[j] = daftarPelanggan[j+1]
			}

			jumlahPelanggan--

			fmt.Println("Pelanggan berhasil dihapus!")
			return
		}
	}

	fmt.Println("Pelanggan tidak ditemukan!")
}
// ======================
// MENU RESERVASI
// ======================

func menuReservasi() {
	var pilih int

	fmt.Println("\n====== RESERVASI ======")
	fmt.Println("1. Tambah Reservasi")
	fmt.Println("2. Hapus Reservasi")
	fmt.Println("3. Lihat Reservasi")
	fmt.Println("0. Kembali")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		tambahReservasi()
	case 2:
		hapusReservasi()
	case 3:
		lihatReservasi()
	case 0:
		return
	default:
		fmt.Println("Pilihan tidak valid!")
	}
}

func tambahReservasi() {
	if jumlahReservasi >= MAX {
		fmt.Println("Data reservasi penuh!")
		return
	}

	var r Reservasi

	fmt.Print("Nama Pelanggan: ")
	fmt.Scan(&r.NamaPelanggan)

	fmt.Print("Nomor Meja: ")
	fmt.Scan(&r.NomorMeja)

	fmt.Print("Tanggal: ")
	fmt.Scan(&r.Tanggal)

	fmt.Print("Jam: ")
	fmt.Scan(&r.Jam)

	// Cek bentrok reservasi
	for i := 0; i < jumlahReservasi; i++ {

		// Cek apakah ada reservasi dengan nomor meja, tanggal, dan jam yang sama
		if daftarReservasi[i].NomorMeja == r.NomorMeja &&
			daftarReservasi[i].Tanggal == r.Tanggal &&
			daftarReservasi[i].Jam == r.Jam {

			fmt.Println("Meja sudah direservasi pada tanggal dan jam tersebut!")
			return
		}
	}

	// Cari meja
	for i := 0; i < jumlahMeja; i++ {

		if daftarMeja[i].Nomor == r.NomorMeja {

			// Tambah total pesanan untuk statistik
			daftarMeja[i].TotalOrder++

			daftarReservasi[jumlahReservasi] = r
			jumlahReservasi++

			fmt.Println("Reservasi berhasil ditambahkan!")
			return
		}
	}

	fmt.Println("Nomor meja tidak ditemukan!")
}

func lihatReservasi() {
	if jumlahReservasi == 0 {
		fmt.Println("Belum ada data reservasi!")
		return
	}

	fmt.Println("\n====== DAFTAR RESERVASI ======")

	for i := 0; i < jumlahReservasi; i++ {
		fmt.Printf(
			"Pelanggan: %s | Meja: %d | Tanggal: %s | Jam: %s\n",
			daftarReservasi[i].NamaPelanggan,
			daftarReservasi[i].NomorMeja,
			daftarReservasi[i].Tanggal,
			daftarReservasi[i].Jam,
		)
	}
}

func hapusReservasi() {
	if jumlahReservasi == 0 {
		fmt.Println("Belum ada data reservasi!")
		return
	}

	var meja int
	fmt.Print("Nomor meja: ")
	fmt.Scan(&meja)

	for i := 0; i < jumlahReservasi; i++ {
		if daftarReservasi[i].NomorMeja == meja {
			for j := i; j < jumlahReservasi-1; j++ { // Geser data ke kiri, supaya tidak ada data kosong di tengah array
				daftarReservasi[j] = daftarReservasi[j+1]
			}

			jumlahReservasi--
			fmt.Println("Reservasi berhasil dihapus!")
			return
		}
	}

	fmt.Println("Reservasi tidak ditemukan!")
}

// ======================
// PENCARIAN MEJA
// ======================

func menuPencarian() {
	var pilih int

	fmt.Println("\n========== PENCARIAN MEJA ==========")
	fmt.Println("1. Cari Meja Berdasarkan Nomor")
	fmt.Println("2. Cari Meja Berdasarkan Kapasitas")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		sequentialSearchMeja()
	case 2:
		insertionSort() // urutkan dulu berdasarkan kapasitas
		binarySearchMeja()
	default:
		fmt.Println("Pilihan tidak valid!")
	}
}

func sequentialSearchMeja() { // cari meja berdasarkan nomor
	if jumlahMeja == 0 {
		fmt.Println("Data meja masih kosong!")
		return
	}

	var nomor int

	fmt.Print("Masukkan nomor meja: ")
	fmt.Scan(&nomor)

	for i := 0; i < jumlahMeja; i++ { // memeriksa semua data meja di array daftarMeja

		if daftarMeja[i].Nomor == nomor {

			fmt.Println("\nMeja ditemukan")
			fmt.Println("Nomor     :", daftarMeja[i].Nomor)
			fmt.Println("Kapasitas :", daftarMeja[i].Kapasitas)
			fmt.Println("Status    :", daftarMeja[i].Status)

			return
		}
	}

	fmt.Println("Meja tidak ditemukan!")
}

func binarySearchMeja() { // cari meja berdasarkan kapasitas
	if jumlahMeja == 0 {
		fmt.Println("Data meja masih kosong!")
		return
	}

	var kapasitas int

	fmt.Print("Masukkan kapasitas meja: ")
	fmt.Scan(&kapasitas)

	low := 0
	high := jumlahMeja - 1

	for low <= high {
		mid := (low + high) / 2 // cari posisi tengah array daftarMeja
		
		if daftarMeja[mid].Kapasitas == kapasitas {
			fmt.Println("\nMeja ditemukan:")

			// Cari posisi awal kapasitas yang sama
			i := mid
			for i >= 0 &&
				daftarMeja[i].Kapasitas == kapasitas {
				i--
			}

			// Tampilkan semua meja dengan kapasitas yang sama
			for j := i + 1;
				j < jumlahMeja &&
					daftarMeja[j].Kapasitas == kapasitas;
				j++ {

				fmt.Println("----------------------")
				fmt.Println("Nomor     :", daftarMeja[j].Nomor)
				fmt.Println("Kapasitas :", daftarMeja[j].Kapasitas)
				fmt.Println("Status    :", daftarMeja[j].Status)
			}

			return
		}

		if daftarMeja[mid].Kapasitas < kapasitas {
			low = mid + 1 // cari di bagian kanan array
		} else {
			high = mid - 1 // cari di bagian kiri array
		}
	}

	fmt.Println("Meja tidak ditemukan!")
}
// ======================
// PENGURUTAN MEJA
// ======================

func menuPengurutan() {
	var pilih int

	if jumlahMeja == 0 {
		fmt.Println("Data meja masih kosong!")
		return
	}

	fmt.Println("\n========== PENGURUTAN MEJA ==========")
	fmt.Println("1. Selection Sort")
	fmt.Println("2. Insertion Sort")
	fmt.Print("Pilih metode: ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		selectionSort()
		fmt.Println("\nData berhasil diurutkan dengan Selection Sort")
	case 2:
		insertionSort()
		fmt.Println("\nData berhasil diurutkan dengan Insertion Sort")
	default:
		fmt.Println("Pilihan tidak valid!")
		return
	}

	fmt.Println("\n===== HASIL PENGURUTAN =====")

	for i := 0; i < jumlahMeja; i++ {
		fmt.Printf(
			"Meja %d | Kapasitas %d | %s\n",
			daftarMeja[i].Nomor,
			daftarMeja[i].Kapasitas,
			daftarMeja[i].Status,
		)
	}
}

// Selection Sort
func selectionSort() {
	for i := 0; i < jumlahMeja-1; i++ {

		min := i // simpan indeks elemen terkecil

		for j := i + 1; j < jumlahMeja; j++ {
			if daftarMeja[j].Kapasitas < daftarMeja[min].Kapasitas {
				min = j
			}
		}

		// tukar elemen terkecil dengan elemen pertama
		daftarMeja[i], daftarMeja[min] =
			daftarMeja[min], daftarMeja[i]
	}
}

// Insertion Sort
func insertionSort() {
	for i := 1; i < jumlahMeja; i++ {

		key := daftarMeja[i] // data meja yang akan disisipkan
		j := i - 1

		for j >= 0 &&
			daftarMeja[j].Kapasitas > key.Kapasitas {

			daftarMeja[j+1] = daftarMeja[j] // geser data ke kanan
			j--
		}

		daftarMeja[j+1] = key // sisipkan data meja ke posisi yang tepat
	}
}

// ======================
// STATISTIK
// ======================

func menuStatistik() {
	var pilih int

	fmt.Println("\n========== STATISTIK ==========")
	fmt.Println("1. Meja Terlaris")
	fmt.Println("2. Jumlah Reservasi per Hari")
	fmt.Print("Pilih: ")
	fmt.Scan(&pilih)

	switch pilih {
	case 1:
		statistikMejaTerlaris()
	case 2:
		statistikReservasiPerHari()
	default:
		fmt.Println("Pilihan tidak valid!")
	}
}

func statistikMejaTerlaris() {
	if jumlahMeja == 0 {
		fmt.Println("Belum ada data meja!")
		return
	}

	max := daftarMeja[0]

	// cari meja dengan total order terbanyak
	for i := 1; i < jumlahMeja; i++ {
		if daftarMeja[i].TotalOrder > max.TotalOrder {
			max = daftarMeja[i]
		}
	}

	fmt.Println("\n===== MEJA TERLARIS =====")
	fmt.Println("Nomor Meja   :", max.Nomor)
	fmt.Println("Kapasitas    :", max.Kapasitas)
	fmt.Println("Total Pesanan:", max.TotalOrder)
}

func statistikReservasiPerHari() {
	if jumlahReservasi == 0 {
		fmt.Println("Belum ada data reservasi!")
		return
	}

	fmt.Println("\n===== JUMLAH RESERVASI PER HARI =====")

	for i := 0; i < jumlahReservasi; i++ {

		sudahDitampilkan := false 

		// cek apakah tanggal sudah pernah dihitung
		for j := 0; j < i; j++ {
			if daftarReservasi[i].Tanggal ==
				daftarReservasi[j].Tanggal {

				sudahDitampilkan = true
				break
			}
		}

		if !sudahDitampilkan {

			jumlah := 0

			// hitung jumlah reservasi pada tanggal yang sama
			for k := 0; k < jumlahReservasi; k++ {
				if daftarReservasi[k].Tanggal ==
					daftarReservasi[i].Tanggal {

					jumlah++ // tambah jumlah reservasi pada tanggal tersebut
				}
			}

			fmt.Printf(
				"%s : %d reservasi\n",
				daftarReservasi[i].Tanggal,
				jumlah,
			)
		}
	}
}