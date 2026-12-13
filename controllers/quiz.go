package controllers

import (
	"fmt"
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Bank soal teknis berdasarkan Role Track (FE, BE, ML, DATA)
func getBankSoalByTrack(track string) []models.SoalQuiz {
	bank := map[string][]models.SoalQuiz{
		"FE": {
			{
				ID:         1,
				Pertanyaan: "Properti CSS mana yang digunakan untuk membuat tata letak dua dimensi (baris dan kolom secara bersamaan)?",
				OpsiA:      "display: flex",
				OpsiB:      "display: grid",
				OpsiC:      "position: sticky",
				OpsiD:      "float: left",
				Jawaban:    "B",
			},
			{
				ID:         2,
				Pertanyaan: "Di JavaScript modern, keyword apa yang digunakan untuk menunggu hasil Promise di dalam fungsi asynchronous?",
				OpsiA:      "defer",
				OpsiB:      "yield",
				OpsiC:      "await",
				OpsiD:      "sync",
				Jawaban:    "C",
			},
			{
				ID:         3,
				Pertanyaan: "Apa fungsi utama Virtual DOM pada framework frontend modern seperti React?",
				OpsiA:      "Menyimpan password user di browser",
				OpsiB:      "Meminimalkan manipulasi DOM asli dengan membandingkan perubahan state terlebih dahulu",
				OpsiC:      "Menggantikan server database MySQL",
				OpsiD:      "Menghapus kebutuhan file HTML",
				Jawaban:    "B",
			},
			{
				ID:         4,
				Pertanyaan: "Tag HTML5 semantik mana yang paling tepat untuk membungkus menu navigasi utama di sidebar?",
				OpsiA:      "<section>",
				OpsiB:      "<article>",
				OpsiC:      "<nav>",
				OpsiD:      "<span>",
				Jawaban:    "C",
			},
			{
				ID:         5,
				Pertanyaan: "Status HTTP apa yang menandakan permintaan Fetch API berhasil membuat resource baru di server?",
				OpsiA:      "200 OK",
				OpsiB:      "201 Created",
				OpsiC:      "302 Found",
				OpsiD:      "403 Forbidden",
				Jawaban:    "B",
			},
		},
		"BE": {
			{
				ID:         1,
				Pertanyaan: "Di bahasa Go (Golang), bagaimana cara membuat fungsi atau struct dapat diakses oleh package lain?",
				OpsiA:      "Menambahkan keyword public di depan nama",
				OpsiB:      "Mengawali nama fungsi/struct dengan huruf kapital",
				OpsiC:      "Menaruhnya di dalam file index.go",
				OpsiD:      "Menggunakan tanda bintang (*) di depan nama",
				Jawaban:    "B",
			},
			{
				ID:         2,
				Pertanyaan: "Method GORM apa yang digunakan untuk memuat data relasi tabel induk secara efisien tanpa masalah N+1 query?",
				OpsiA:      "db.AutoMigrate()",
				OpsiB:      "db.Preload()",
				OpsiC:      "db.Raw()",
				OpsiD:      "db.Offset()",
				Jawaban:    "B",
			},
			{
				ID:         3,
				Pertanyaan: "Algoritma hashing mana yang standar digunakan untuk mengamankan password user sebelum disimpan ke database?",
				OpsiA:      "MD5",
				OpsiB:      "Base64",
				OpsiC:      "Bcrypt",
				OpsiD:      "SHA-1",
				Jawaban:    "C",
			},
			{
				ID:         4,
				Pertanyaan: "Dalam arsitektur middleware Gin, fungsi apa yang dipanggil untuk menghentikan eksekusi request jika user tidak memiliki hak akses?",
				OpsiA:      "c.Next()",
				OpsiB:      "c.Abort()",
				OpsiC:      "c.Bind()",
				OpsiD:      "c.Flush()",
				Jawaban:    "B",
			},
			{
				ID:         5,
				Pertanyaan: "Kode status HTTP mana yang paling tepat dikembalikan ketika user biasa mencoba mengakses endpoint khusus Admin?",
				OpsiA:      "400 Bad Request",
				OpsiB:      "401 Unauthorized",
				OpsiC:      "403 Forbidden",
				OpsiD:      "404 Not Found",
				Jawaban:    "C",
			},
		},
		"ML": {
			{
				ID:         1,
				Pertanyaan: "Metrik evaluasi mana yang paling umum digunakan untuk mengukur akurasi deteksi objek (Object Detection) seperti arsitektur YOLO?",
				OpsiA:      "RMSE (Root Mean Squared Error)",
				OpsiB:      "mAP (mean Average Precision)",
				OpsiC:      "Silhouette Score",
				OpsiD:      "R-Squared",
				Jawaban:    "B",
			},
			{
				ID:         2,
				Pertanyaan: "Apa tujuan utama teknik Transfer Learning menggunakan backbone seperti ResNet atau MobileNet?",
				OpsiA:      "Menghapus seluruh bobot layer konvolusi",
				OpsiB:      "Memanfaatkan fitur visual yang sudah dipelajari dari dataset besar agar pelatihan lebih cepat dan akurat",
				OpsiC:      "Mengubah gambar menjadi file CSV",
				OpsiD:      "Mengurangi ukuran resolusi monitor",
				Jawaban:    "B",
			},
			{
				ID:         3,
				Pertanyaan: "Kondisi ketika model memiliki akurasi sangat tinggi pada data latih (training) namun buruk pada data uji (validation) disebut?",
				OpsiA:      "Underfitting",
				OpsiB:      "Overfitting",
				OpsiC:      "Normalisasi",
				OpsiD:      "Quantization",
				Jawaban:    "B",
			},
			{
				ID:         4,
				Pertanyaan: "Komponen modul atensi seperti CBAM (Convolutional Block Attention Module) berfokus pada dua dimensi utama, yaitu?",
				OpsiA:      "Batch dan Epoch",
				OpsiB:      "Channel dan Spatial",
				OpsiC:      "Learning Rate dan Momentum",
				OpsiD:      "Precision dan Recall",
				Jawaban:    "B",
			},
			{
				ID:         5,
				Pertanyaan: "Fungsi aktivasi mana yang paling sering digunakan pada layer output untuk klasifikasi multi-class yang saling eksklusif?",
				OpsiA:      "ReLU",
				OpsiB:      "Softmax",
				OpsiC:      "Linear",
				OpsiD:      "Step Function",
				Jawaban:    "B",
			},
		},
		"DATA": {
			{
				ID:         1,
				Pertanyaan: "Klausa SQL mana yang digunakan untuk menyaring hasil agregasi seperti COUNT() atau AVG() setelah pengelompokan data?",
				OpsiA:      "WHERE",
				OpsiB:      "ORDER BY",
				OpsiC:      "HAVING",
				OpsiD:      "LIMIT",
				Jawaban:    "C",
			},
			{
				ID:         2,
				Pertanyaan: "Dalam analisis statistik, ukuran pemusatan data mana yang paling tahan terhadap nilai ekstrem (outlier)?",
				OpsiA:      "Mean (Rata-rata)",
				OpsiB:      "Median (Nilai Tengah)",
				OpsiC:      "Range (Jangkauan)",
				OpsiD:      "Variance (Varians)",
				Jawaban:    "B",
			},
			{
				ID:         3,
				Pertanyaan: "Apa tujuan penambahan UTF-8 BOM (0xEF, 0xBB, 0xBF) saat mengekspor laporan ke file CSV?",
				OpsiA:      "Mengenkripsi isi file dengan password",
				OpsiB:      "Memastikan Microsoft Excel membaca karakter UTF-8 dengan benar tanpa rusak",
				OpsiC:      "Memperkecil ukuran file hingga 90%",
				OpsiD:      "Mengubah CSV menjadi file gambar",
				Jawaban:    "B",
			},
			{
				ID:         4,
				Pertanyaan: "Jenis JOIN SQL mana yang mengembalikan seluruh baris dari tabel kiri meskipun tidak ada pasangan yang cocok di tabel kanan?",
				OpsiA:      "INNER JOIN",
				OpsiB:      "LEFT JOIN",
				OpsiC:      "CROSS JOIN",
				OpsiD:      "SELF JOIN",
				Jawaban:    "B",
			},
			{
				ID:         5,
				Pertanyaan: "Tahapan dalam pipeline data science yang bertugas menangani missing values, duplikasi, dan format tipe data disebut?",
				OpsiA:      "Data Cleaning / Preprocessing",
				OpsiB:      "Model Deployment",
				OpsiC:      "Hyperparameter Tuning",
				OpsiD:      "A/B Testing",
				Jawaban:    "A",
			},
		},
	}

	if soal, ok := bank[track]; ok {
		return soal
	}
	return bank["FE"]
}

func getTrackFullName(track string) string {
	names := map[string]string{
		"FE":   "Frontend Engineer (FE)",
		"BE":   "Backend Engineer (BE)",
		"ML":   "Machine Learning Engineer (ML)",
		"DATA": "Data Analyst & Scientist (DATA)",
		"ALL":  "HR & Tech Lead Administrator",
	}
	if n, ok := names[track]; ok {
		return n
	}
	return "Frontend Engineer (FE)"
}

func hitungLevelPlayer(totalPoin int) (int, string) {
	level := (totalPoin / 500) + 1
	switch {
	case totalPoin >= 2000:
		return level, "Principal Architect"
	case totalPoin >= 1000:
		return level, "Senior Specialist"
	case totalPoin >= 500:
		return level, "Mid-Level Engineer"
	default:
		return level, "Junior Explorer"
	}
}

// =========================================================================
// HALAMAN 1: PERKENALAN PERUSAHAAN ("Selamat Datang di Perusahaan Kita")
// =========================================================================
func ShowWelcomePage(c *gin.Context) {
	userID := c.MustGet("user_id")
	var user models.User
	config.DB.First(&user, userID)

	var totalPercobaan int64
	config.DB.Model(&models.QuizResult{}).Where("user_id = ?", user.ID).Count(&totalPercobaan)

	var skorTertinggi int
	config.DB.Model(&models.QuizResult{}).
		Where("user_id = ?", user.ID).
		Select("COALESCE(MAX(skor), 0)").
		Scan(&skorTertinggi)

	level, gelar := hitungLevelPlayer(user.TotalPoin)

	c.HTML(http.StatusOK, "welcome.html", gin.H{
		"activePage":     "welcome",
		"userName":       user.Nama,
		"userEmail":      user.Email,
		"userRole":       user.Role,
		"userTrack":      user.Track,
		"trackFullName":  getTrackFullName(user.Track),
		"isAdmin":        user.Role == "admin",
		"totalPoin":      user.TotalPoin,
		"level":          level,
		"gelar":          gelar,
		"totalPercobaan": totalPercobaan,
		"skorTertinggi":  skorTertinggi,
	})
}

// =========================================================================
// HALAMAN 2 (KHUSUS USER): PILIH ROLE & QUIZ PENILAIAN
// =========================================================================
func ShowQuizPage(c *gin.Context) {
	userID := c.MustGet("user_id")
	var user models.User
	config.DB.First(&user, userID)

	selectedTrack := strings.ToUpper(strings.TrimSpace(c.Query("track")))
	if selectedTrack == "" {
		selectedTrack = user.Track
	}
	validTracks := map[string]bool{"FE": true, "BE": true, "ML": true, "DATA": true}
	if !validTracks[selectedTrack] {
		selectedTrack = "FE"
	}

	mulaiQuiz := c.Query("start") == "1"

	var riwayat []models.QuizResult
	config.DB.Where("user_id = ?", user.ID).Order("id desc").Limit(5).Find(&riwayat)

	var daftarSoal []models.SoalQuiz
	if mulaiQuiz {
		daftarSoal = getBankSoalByTrack(selectedTrack)
	}

	c.HTML(http.StatusOK, "quiz.html", gin.H{
		"activePage":    "quiz",
		"userName":      user.Nama,
		"userRole":      user.Role,
		"userTrack":     user.Track,
		"isAdmin":       false,
		"totalPoin":     user.TotalPoin,
		"selectedTrack": selectedTrack,
		"trackFullName": getTrackFullName(selectedTrack),
		"mulaiQuiz":     mulaiQuiz,
		"soalList":      daftarSoal,
		"riwayat":       riwayat,
		"hasilBaru":     nil,
	})
}

// POST /quiz/submit (Memproses Jawaban Quiz & Menambah Total Poin User)
func SubmitQuiz(c *gin.Context) {
	userID := c.MustGet("user_id")
	var user models.User
	config.DB.First(&user, userID)

	track := strings.ToUpper(strings.TrimSpace(c.PostForm("track")))
	validTracks := map[string]bool{"FE": true, "BE": true, "ML": true, "DATA": true}
	if !validTracks[track] {
		track = user.Track
	}

	daftarSoal := getBankSoalByTrack(track)
	jumlahBenar := 0
	for _, s := range daftarSoal {
		jawabanUser := strings.ToUpper(strings.TrimSpace(c.PostForm("q_" + strconv.Itoa(s.ID))))
		if jawabanUser == s.Jawaban {
			jumlahBenar++
		}
	}

	totalSoal := len(daftarSoal)
	skor := (jumlahBenar * 100) / totalSoal
	poinDidapat := skor * 10 // Skor 100 = +1000 XP

	predikat := "C-Rank (Perlu Latihan)"
	switch {
	case skor == 100:
		predikat = "S-Rank (Master)"
	case skor >= 80:
		predikat = "A-Rank (Proficient)"
	case skor >= 60:
		predikat = "B-Rank (Competent)"
	}

	// 1. Simpan riwayat quiz ke tabel quiz_results
	hasil := models.QuizResult{
		UserID:      user.ID,
		Track:       track,
		Skor:        skor,
		PoinDidapat: poinDidapat,
		Benar:       jumlahBenar,
		TotalSoal:   totalSoal,
		Predikat:    predikat,
	}
	config.DB.Create(&hasil)

	// 2. Perbarui Track aktif dan akumulasi TotalPoin pada akun User
	user.Track = track
	user.TotalPoin += poinDidapat
	config.DB.Save(&user)

	// Perbarui session track user
	session := sessions.Default(c)
	session.Set("user_track", user.Track)
	session.Save()

	// 3. Sinkronkan otomatis ke tabel 'pegawais' agar tercatat sebagai pegawai aktif perusahaan
	var deptIT models.Departemen
	config.DB.Where("nama = ?", "IT").First(&deptIT)
	if deptIT.ID != 0 {
		gajiBySkor := 8000000 + (skor * 100000) // Rp 8jt - Rp 18jt sesuai skor
		var existingPegawai models.Pegawai
		if err := config.DB.Where("nama = ?", user.Nama).First(&existingPegawai).Error; err != nil {
			deptID := deptIT.ID
			config.DB.Create(&models.Pegawai{
				Nama:         user.Nama,
				Jabatan:      getTrackFullName(track),
				Gaji:         gajiBySkor,
				DepartemenID: &deptID,
			})
		} else {
			config.DB.Model(&existingPegawai).Updates(models.Pegawai{
				Jabatan: getTrackFullName(track),
				Gaji:    gajiBySkor,
			})
		}
	}

	var riwayat []models.QuizResult
	config.DB.Where("user_id = ?", user.ID).Order("id desc").Limit(5).Find(&riwayat)

	c.HTML(http.StatusOK, "quiz.html", gin.H{
		"activePage":    "quiz",
		"userName":      user.Nama,
		"userRole":      user.Role,
		"userTrack":     user.Track,
		"isAdmin":       false,
		"totalPoin":     user.TotalPoin,
		"selectedTrack": track,
		"trackFullName": getTrackFullName(track),
		"mulaiQuiz":     false,
		"soalList":      nil,
		"riwayat":       riwayat,
		"hasilBaru":     hasil,
	})
}

// =========================================================================
// HALAMAN ADMIN: REKAP NILAI & TOTAL POIN QUIZ DARI SELURUH USER
// =========================================================================
type UserScoreSummary struct {
	Rank           int
	Nama           string
	Email          string
	Track          string
	TotalPoin      int
	TotalPercobaan int
	SkorTertinggi  int
	PredikatAkhir  string
}

func ShowAdminScores(c *gin.Context) {
	filterTrack := strings.ToUpper(strings.TrimSpace(c.Query("track")))
	searchNama := strings.TrimSpace(c.Query("nama"))

	query := config.DB.Preload("QuizResults").Where("role = ?", "user")
	if filterTrack != "" {
		query = query.Where("track = ?", filterTrack)
	}
	if searchNama != "" {
		query = query.Where("nama LIKE ?", "%"+searchNama+"%")
	}

	var users []models.User
	query.Find(&users)

	// Urutkan berdasarkan TotalPoin tertinggi (Leaderboard)
	sort.Slice(users, func(i, j int) bool {
		return users[i].TotalPoin > users[j].TotalPoin
	})

	var summaries []UserScoreSummary
	totalSemuaQuiz := 0
	for idx, u := range users {
		maxSkor := 0
		predikat := "Belum Ujian"
		for _, qr := range u.QuizResults {
			if qr.Skor >= maxSkor {
				maxSkor = qr.Skor
				predikat = qr.Predikat
			}
		}
		totalSemuaQuiz += len(u.QuizResults)

		summaries = append(summaries, UserScoreSummary{
			Rank:           idx + 1,
			Nama:           u.Nama,
			Email:          u.Email,
			Track:          u.Track,
			TotalPoin:      u.TotalPoin,
			TotalPercobaan: len(u.QuizResults),
			SkorTertinggi:  maxSkor,
			PredikatAkhir:  predikat,
		})
	}

	// Ambil 10 log pengerjaan quiz terbaru dari semua user
	var logTerbaru []models.QuizResult
	config.DB.Preload("User").Order("id desc").Limit(10).Find(&logTerbaru)

	c.HTML(http.StatusOK, "admin_scores.html", gin.H{
		"activePage":     "admin_scores",
		"userName":       c.GetString("user_name"),
		"userRole":       "admin",
		"userTrack":      "ALL",
		"isAdmin":        true,
		"totalPoin":      0,
		"summaries":      summaries,
		"totalUser":      len(summaries),
		"totalSemuaQuiz": totalSemuaQuiz,
		"logTerbaru":     logTerbaru,
		"filterTrack":    filterTrack,
		"searchNama":     searchNama,
	})
}

// =========================================================================
// HALAMAN LEADERBOARD ALA KAGGLE (Bisa Diakses Semua Anggota & Admin)
// =========================================================================
type LeaderboardEntry struct {
	Rank          int
	UserID        uint
	IsCurrentUser bool
	Nama          string
	Inisial       string
	Track         string
	TotalPoin     int
	TierName      string
	TierClass     string
	TotalQuiz     int
	SkorTertinggi int
	LastActivity  string
}

func getKaggleTier(totalPoin int) (string, string) {
	switch {
	case totalPoin >= 2500:
		return "Grandmaster", "tier-gm"
	case totalPoin >= 1500:
		return "Master", "tier-master"
	case totalPoin >= 800:
		return "Expert", "tier-expert"
	case totalPoin >= 300:
		return "Contributor", "tier-contrib"
	default:
		return "Novice", "tier-novice"
	}
}

func getInitials(nama string) string {
	parts := strings.Fields(nama)
	if len(parts) == 0 {
		return "U"
	}
	if len(parts) == 1 {
		return strings.ToUpper(string([]rune(parts[0])[0]))
	}
	first := []rune(parts[0])[0]
	second := []rune(parts[1])[0]
	return strings.ToUpper(string(first) + string(second))
}

func ShowLeaderboardPage(c *gin.Context) {
	currentUserID := fmt.Sprintf("%v", c.MustGet("user_id"))
	role := c.GetString("user_role")
	filterTrack := strings.ToUpper(strings.TrimSpace(c.Query("track")))
	searchNama := strings.TrimSpace(c.Query("nama"))

	// Ambil data user yang sedang login untuk info sidebar & banner posisi
	var currentUser models.User
	config.DB.First(&currentUser, c.MustGet("user_id"))

	// Ambil seluruh anggota (role = 'user') beserta riwayat quiz-nya
	var allUsers []models.User
	config.DB.Preload("QuizResults").Where("role = ?", "user").Find(&allUsers)

	var allEntries []LeaderboardEntry
	for _, u := range allUsers {
		maxSkor := 0
		var latestTime time.Time

		for _, qr := range u.QuizResults {
			if qr.Skor > maxSkor {
				maxSkor = qr.Skor
			}
			if qr.CreatedAt.After(latestTime) {
				latestTime = qr.CreatedAt
			}
		}

		lastAct := "Belum mengerjakan"
		if !latestTime.IsZero() {
			lastAct = latestTime.Format("02 Jan 2006, 15:04")
		}

		tierName, tierClass := getKaggleTier(u.TotalPoin)

		allEntries = append(allEntries, LeaderboardEntry{
			UserID:        u.ID,
			IsCurrentUser: fmt.Sprintf("%v", u.ID) == currentUserID,
			Nama:          u.Nama,
			Inisial:       getInitials(u.Nama),
			Track:         u.Track,
			TotalPoin:     u.TotalPoin,
			TierName:      tierName,
			TierClass:     tierClass,
			TotalQuiz:     len(u.QuizResults),
			SkorTertinggi: maxSkor,
			LastActivity:  lastAct,
		})
	}

	// Urutkan peringkat global ala Kaggle:
	// 1. TotalPoin tertinggi -> 2. SkorTertinggi -> 3. Percobaan lebih sedikit -> 4. ID lebih awal
	sort.Slice(allEntries, func(i, j int) bool {
		if allEntries[i].TotalPoin != allEntries[j].TotalPoin {
			return allEntries[i].TotalPoin > allEntries[j].TotalPoin
		}
		if allEntries[i].SkorTertinggi != allEntries[j].SkorTertinggi {
			return allEntries[i].SkorTertinggi > allEntries[j].SkorTertinggi
		}
		if allEntries[i].TotalQuiz != allEntries[j].TotalQuiz {
			return allEntries[i].TotalQuiz < allEntries[j].TotalQuiz
		}
		return allEntries[i].UserID < allEntries[j].UserID
	})

	// Tetapkan nomor Rank global & cari posisi user yang sedang login
	myRank := 0
	for idx := range allEntries {
		allEntries[idx].Rank = idx + 1
		if allEntries[idx].IsCurrentUser {
			myRank = idx + 1
		}
	}

	// Ambil Top 3 untuk Podium Utama
	var topThree []LeaderboardEntry
	for i := 0; i < len(allEntries) && i < 3; i++ {
		topThree = append(topThree, allEntries[i])
	}

	// Terapkan filter track & pencarian nama untuk tabel klasemen
	var filteredEntries []LeaderboardEntry
	for _, entry := range allEntries {
		if filterTrack != "" && entry.Track != filterTrack {
			continue
		}
		if searchNama != "" && !strings.Contains(strings.ToLower(entry.Nama), strings.ToLower(searchNama)) {
			continue
		}
		filteredEntries = append(filteredEntries, entry)
	}

	myTier, _ := getKaggleTier(currentUser.TotalPoin)

	c.HTML(http.StatusOK, "leaderboard.html", gin.H{
		"activePage":   "leaderboard",
		"userName":     currentUser.Nama,
		"userRole":     role,
		"userTrack":    currentUser.Track,
		"isAdmin":      role == "admin",
		"totalPoin":    currentUser.TotalPoin,
		"myRank":       myRank,
		"myTier":       myTier,
		"totalAnggota": len(allEntries),
		"topThree":     topThree,
		"entries":      filteredEntries,
		"filterTrack":  filterTrack,
		"searchNama":   searchNama,
	})
}
