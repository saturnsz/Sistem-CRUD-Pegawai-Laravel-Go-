package config

import (
	"fmt"
	"os"
	"pegawai-go/models"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Membaca variabel environment pertama yang terisi (lokal .env maupun Railway)
func getEnvFallback(keys ...string) string {
	for _, key := range keys {
		if val := os.Getenv(key); val != "" {
			return val
		}
	}
	return ""
}

func ConnectDatabase() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Info: File .env tidak ditemukan, menggunakan environment variable sistem/cloud.")
	}

	dbUser := getEnvFallback("DB_USER", "MYSQLUSER")
	dbPass := getEnvFallback("DB_PASS", "MYSQLPASSWORD")
	dbHost := getEnvFallback("DB_HOST", "MYSQLHOST")
	dbPort := getEnvFallback("DB_PORT", "MYSQLPORT")
	dbName := getEnvFallback("DB_NAME", "MYSQLDATABASE")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal terhubung ke database MySQL: " + err.Error())
	}

	// Migrasi otomatis seluruh 9 tabel aplikasi
	database.AutoMigrate(
		&models.Departemen{},
		&models.Pegawai{},
		&models.User{},
		&models.QuizResult{},
		&models.DiskusiPost{},
		&models.DiskusiComment{},
		&models.DiskusiLike{},
		&models.LearningModule{},
		&models.LearningProgress{},
	)
	DB = database

	// Seeder Departemen Awal
	var deptCount int64
	DB.Model(&models.Departemen{}).Count(&deptCount)
	if deptCount == 0 {
		defaultDepts := []models.Departemen{
			{Nama: "IT"},
			{Nama: "HRD"},
			{Nama: "Finance"},
			{Nama: "Marketing"},
		}
		DB.Create(&defaultDepts)
	}

	// Seeder Akun Admin
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		DB.Create(&models.User{
			Nama:     "Admin HR & Tech Lead",
			Email:    "admin@gmail.com",
			Password: string(hashedPassword),
			Role:     "admin",
			Track:    "ALL",
		})
	} else {
		DB.Model(&models.User{}).Where("email = ?", "admin@gmail.com").Updates(map[string]any{
			"role":  "admin",
			"track": "ALL",
		})
	}

	// Migrasi otomatis seluruh tabel termasuk forum diskusi
	database.AutoMigrate(
		&models.Departemen{},
		&models.Pegawai{},
		&models.User{},
		&models.QuizResult{},
		&models.DiskusiPost{},
		&models.DiskusiComment{},
		&models.DiskusiLike{},
	)
	DB = database

	// 3. Seeder otomatis postingan pembuka di Forum Diskusi
	var postCount int64
	DB.Model(&models.DiskusiPost{}).Count(&postCount)
	if postCount == 0 {
		var adminUser models.User
		if err := DB.Where("role = ?", "admin").First(&adminUser).Error; err == nil {
			DB.Create(&models.DiskusiPost{
				UserID:   adminUser.ID,
				Kategori: "GENERAL",
				Konten:   "Selamat datang di Forum Diskusi Internal TechCorp! Silakan bagikan progres belajar, diskusikan kendala teknis FE/BE/ML/DATA, atau saling bertukar tips persiapan quiz di sini.",
			})
		}
	}

	// Migrasi otomatis seluruh tabel termasuk modul pembelajaran
	database.AutoMigrate(
		&models.Departemen{},
		&models.Pegawai{},
		&models.User{},
		&models.QuizResult{},
		&models.DiskusiPost{},
		&models.DiskusiComment{},
		&models.DiskusiLike{},
		&models.LearningModule{},
		&models.LearningProgress{},
	)
	DB = database

	// 4. Seeder otomatis Materi Pembelajaran untuk setiap Role (FE, BE, ML, DATA)
	var moduleCount int64
	DB.Model(&models.LearningModule{}).Count(&moduleCount)
	if moduleCount == 0 {
		modules := []models.LearningModule{
			// === ROLE FRONTEND (FE) ===
			{
				Track: "FE", Urutan: 1,
				Judul:      "Modern Layouting: CSS Flexbox & CSS Grid",
				Ringkasan:  "Memahami perbedaan tata letak satu dimensi (Flexbox) dan dua dimensi (Grid) untuk antarmuka responsif.",
				DurasiBaca: "5 Menit", DurasiVideo: "12 Menit",
				MateriBaca: "Dalam pengembangan antarmuka modern, CSS Flexbox digunakan untuk mengatur elemen dalam satu sumbu (baris atau kolom), seperti navbar atau grup tombol.\n\nSementara itu, CSS Grid dirancang untuk tata letak dua dimensi (baris dan kolom secara bersamaan), sangat ideal untuk menyusun struktur halaman dashboard, kartu produk, maupun galeri.\n\nKombinasi Grid untuk kerangka utama halaman dan Flexbox untuk perataan komponen di dalam kartu menghasilkan UI yang bersih tanpa bergantung pada float.",
				ContohKode: ".grid-container {\n  display: grid;\n  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));\n  gap: 16px;\n}",
				YoutubeURL: "",
			},
			{
				Track: "FE", Urutan: 2,
				Judul:      "JavaScript Asynchronous: Promise & Async/Await",
				Ringkasan:  "Mengambil data dari REST API backend tanpa memblokir tampilan browser menggunakan Fetch API.",
				DurasiBaca: "6 Menit", DurasiVideo: "15 Menit",
				MateriBaca: "Operasi jaringan seperti mengambil data JSON dari server membutuhkan waktu. JavaScript menggunakan mekanisme asynchronous agar antarmuka tetap responsif saat menunggu respons server.\n\nDengan sintaks async/await, kode asynchronous dapat ditulis menyerupai alur sinkron yang mudah dibaca, lengkap dengan blok try/catch untuk menangani kegagalan jaringan atau status HTTP error.",
				ContohKode: "async function loadPegawai() {\n  const res = await fetch('/pegawai');\n  if (!res.ok) throw new Error('Gagal memuat data');\n  const json = await res.json();\n  console.log(json.data);\n}",
				YoutubeURL: "",
			},
			{
				Track: "FE", Urutan: 3,
				Judul:      "Arsitektur Komponen & Virtual DOM",
				Ringkasan:  "Konsep pembaruan UI berbasis state dan efisiensi rendering pada framework frontend modern.",
				DurasiBaca: "5 Menit", DurasiVideo: "10 Menit",
				MateriBaca: "Manipulasi langsung pada DOM browser secara berulang dapat memperlambat performa aplikasi web skala besar.\n\nFramework modern memanfaatkan Virtual DOM—representasi ringan dari struktur HTML di memori. Ketika state berubah, sistem membandingkan (diffing) Virtual DOM lama dan baru, lalu hanya memperbarui bagian elemen yang benar-benar berubah di layar.",
				ContohKode: "// Pola deklaratif berbasis state\nconst [score, setScore] = useState(0);\n// UI otomatis menyesuaikan saat setScore(score + 10) dipanggil",
				YoutubeURL: "",
			},

			// === ROLE BACKEND (BE) ===
			{
				Track: "BE", Urutan: 1,
				Judul:      "Fondasi Go & Struktur Arsitektur MVC",
				Ringkasan:  "Memahami aturan export huruf kapital di Go serta pemisahan tanggung jawab Models, Controllers, dan Routes.",
				DurasiBaca: "6 Menit", DurasiVideo: "14 Menit",
				MateriBaca: "Go mengompilasi seluruh kode menjadi satu file biner mandiri tanpa memerlukan web server eksternal seperti Apache atau PHP-FPM.\n\nDalam arsitektur modular di Go, visibilitas simbol ditentukan oleh huruf pertama: nama fungsi, struct, atau variabel yang diawali huruf kapital bersifat public (dapat di-import package lain), sedangkan huruf kecil bersifat private di dalam package tersebut.",
				ContohKode: "// Dapat diakses dari package lain karena diawali huruf kapital\nfunc GetAllPegawai(c *gin.Context) {\n    c.JSON(200, gin.H{\"status\": \"ok\"})\n}",
				YoutubeURL: "",
			},
			{
				Track: "BE", Urutan: 2,
				Judul:      "Relasi Database & Eager Loading dengan GORM Preload",
				Ringkasan:  "Menghindari masalah N+1 Query saat mengambil data tabel yang memiliki relasi Foreign Key.",
				DurasiBaca: "7 Menit", DurasiVideo: "16 Menit",
				MateriBaca: "Ketika tabel pegawais memiliki relasi ke tabel departemens, query standar hanya akan mengisi kolom departemen_id tanpa memuat nama departemennya.\n\nDengan menggunakan method .Preload(\"Departemen\"), GORM melakukan eager loading secara efisien dalam satu query tambahan sehingga objek relasi langsung tersedia di struct maupun respons JSON.",
				ContohKode: "var daftarPegawai []models.Pegawai\nconfig.DB.Preload(\"Departemen\").Order(\"id asc\").Find(&daftarPegawai)",
				YoutubeURL: "",
			},
			{
				Track: "BE", Urutan: 3,
				Judul:      "Keamanan API: Bcrypt Hashing & Middleware Guard",
				Ringkasan:  "Mengamankan kredensial pengguna dan membatasi hak akses endpoint dengan Gin Middleware.",
				DurasiBaca: "6 Menit", DurasiVideo: "13 Menit",
				MateriBaca: "Password pengguna tidak boleh disimpan dalam bentuk teks biasa di database. Algoritma Bcrypt menghasilkan hash satu arah yang dilengkapi salt acak sehingga tahan terhadap serangan rainbow table.\n\nUntuk otorisasi, Gin Middleware bertindak sebagai penjaga sebelum request masuk ke controller: panggil c.Next() jika diizinkan, atau c.Abort() dengan status 401/403 jika ditolak.",
				ContohKode: "if c.GetString(\"user_role\") != \"admin\" {\n    c.JSON(http.StatusForbidden, gin.H{\"error\": \"Khusus Admin\"})\n    c.Abort()\n    return\n}\nc.Next()",
				YoutubeURL: "",
			},

			// === ROLE MACHINE LEARNING (ML) ===
			{
				Track: "ML", Urutan: 1,
				Judul:      "Object Detection & Evaluasi Metrik mAP",
				Ringkasan:  "Memahami cara kerja deteksi objek real-time (YOLO) serta pengukuran IoU, Precision, Recall, dan mAP.",
				DurasiBaca: "7 Menit", DurasiVideo: "18 Menit",
				MateriBaca: "Berbeda dengan klasifikasi citra biasa, Object Detection memprediksi kelas objek sekaligus koordinat bounding box lokasi objek tersebut.\n\nKualitas prediksi kotak diukur menggunakan Intersection over Union (IoU), sedangkan performa keseluruhan model diukur menggunakan mean Average Precision (mAP) yang merangkum keseimbangan antara Precision dan Recall di seluruh kelas.",
				ContohKode: "# Evaluasi model YOLOv8 / YOLOv9 pada dataset validasi\nmetrics = model.val(data='dataset.yaml', imgsz=640)\nprint('mAP50:', metrics.box.map50)",
				YoutubeURL: "",
			},
			{
				Track: "ML", Urutan: 2,
				Judul:      "Transfer Learning & Mekanisme Atensi CBAM",
				Ringkasan:  "Memanfaatkan bobot pretrained CNN (ResNet/MobileNet) dan modul atensi Channel-Spatial untuk akurasi tinggi.",
				DurasiBaca: "6 Menit", DurasiVideo: "15 Menit",
				MateriBaca: "Transfer Learning mempercepat pelatihan model pada dataset terbatas dengan memanfaatkan fitur visual dasar (tepi, tekstur, bentuk) yang sudah dipelajari dari dataset skala besar seperti ImageNet.\n\nPenambahan Convolutional Block Attention Module (CBAM) membantu jaringan menyoroti fitur penting melalui dua tahap berurutan: Channel Attention (apa yang penting) dan Spatial Attention (di mana lokasinya).",
				ContohKode: "# Membekukan layer awal backbone sebelum fine-tuning\nfor param in model.features.parameters():\n    param.requires_grad = False",
				YoutubeURL: "",
			},
			{
				Track: "ML", Urutan: 3,
				Judul:      "Mencegah Overfitting & Augmentasi Data",
				Ringkasan:  "Strategi menjaga generalisasi model agar performa data validasi seimbang dengan data latih.",
				DurasiBaca: "5 Menit", DurasiVideo: "11 Menit",
				MateriBaca: "Overfitting terjadi ketika model terlalu menghafal detail maupun noise pada data latih sehingga akurasi training tinggi namun akurasi validation menurun.\n\nTeknik mitigasi yang efektif meliputi augmentasi data (horizontal flip, rotasi ringan, penyesuaian kecerahan), penggunaan Dropout, Weight Decay, serta Early Stopping saat validation loss berhenti membaik.",
				ContohKode: "transform_train = transforms.Compose([\n    transforms.RandomHorizontalFlip(p=0.5),\n    transforms.Resize((224, 224)),\n    transforms.ToTensor()\n])",
				YoutubeURL: "",
			},

			// === ROLE DATA ANALYST & SCIENCE (DATA) ===
			{
				Track: "DATA", Urutan: 1,
				Judul:      "SQL Aggregation: GROUP BY, HAVING, & LEFT JOIN",
				Ringkasan:  "Menggabungkan tabel relasional dan menyaring hasil perhitungan agregasi statistik di SQL.",
				DurasiBaca: "6 Menit", DurasiVideo: "14 Menit",
				MateriBaca: "Dalam analisis data relasional, LEFT JOIN memastikan seluruh baris dari tabel utama tetap tampil meskipun belum memiliki pasangan di tabel referensi.\n\nUntuk menyaring data sebelum pengelompokan digunakan klausa WHERE, sedangkan untuk menyaring hasil fungsi agregasi seperti COUNT(), SUM(), atau AVG() setelah GROUP BY wajib menggunakan klausa HAVING.",
				ContohKode: "SELECT d.nama, COUNT(p.id) AS jumlah_pegawai, AVG(p.gaji) AS rata_gaji\nFROM departemens d\nLEFT JOIN pegawais p ON p.departemen_id = d.id\nGROUP BY d.id\nHAVING COUNT(p.id) > 0;",
				YoutubeURL: "",
			},
			{
				Track: "DATA", Urutan: 2,
				Judul:      "Statistik Deskriptif & Penanganan Outlier",
				Ringkasan:  "Memilih ukuran pemusatan data yang tepat (Mean vs Median) saat distribusi data memiliki nilai ekstrem.",
				DurasiBaca: "5 Menit", DurasiVideo: "12 Menit",
				MateriBaca: "Nilai rata-rata (Mean) sangat sensitif terhadap nilai ekstrem (outlier), misalnya satu data gaji direktur yang jauh lebih tinggi dibanding staf lainnya.\n\nOleh karena itu, pada distribusi data yang miring (skewed), Median (nilai tengah) dan Interquartile Range (IQR) memberikan gambaran kondisi mayoritas data yang jauh lebih akurat dan robust.",
				ContohKode: "Q1 = df['gaji'].quantile(0.25)\nQ3 = df['gaji'].quantile(0.75)\nIQR = Q3 - Q1\nmedian_gaji = df['gaji'].median()",
				YoutubeURL: "",
			},
			{
				Track: "DATA", Urutan: 3,
				Judul:      "Data Cleaning & Standar Export Laporan CSV",
				Ringkasan:  "Menangani missing values dan memastikan kompatibilitas karakter UTF-8 BOM untuk Microsoft Excel.",
				DurasiBaca: "5 Menit", DurasiVideo: "10 Menit",
				MateriBaca: "Tahap Data Cleaning mencakup pemeriksaan nilai kosong (null/NaN), penghapusan duplikasi, dan penyeragaman format tanggal maupun mata uang sebelum analisis dilakukan.\n\nSaat mengekspor hasil olahan data ke format CSV agar dapat dibuka langsung di Microsoft Excel tanpa karakter rusak, tambahkan 3 byte UTF-8 BOM (0xEF, 0xBB, 0xBF) di awal aliran file.",
				ContohKode: "var buf bytes.Buffer\nbuf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM untuk Excel\nwriter := csv.NewWriter(&buf)",
				YoutubeURL: "",
			},
		}
		DB.Create(&modules)
	}
}
