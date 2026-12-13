package controllers

import (
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"strings"

	"github.com/gin-gonic/gin"
)

// Helper query dengan Preload("Departemen") dan filter pencarian
func filterPegawai(nama string, jabatan string, departemenID string) []models.Pegawai {
	var daftarPegawai []models.Pegawai

	// Preload("Departemen") memuat data relasi tabel departemens secara otomatis
	query := config.DB.Preload("Departemen").Model(&models.Pegawai{})

	if nama != "" {
		query = query.Where("nama LIKE ?", "%"+nama+"%")
	}
	if jabatan != "" {
		query = query.Where("jabatan LIKE ?", "%"+jabatan+"%")
	}
	if departemenID != "" {
		query = query.Where("departemen_id = ?", departemenID)
	}

	query.Order("id asc").Find(&daftarPegawai)
	return daftarPegawai
}

// GET / (Menampilkan Dashboard UI)
func ShowDashboardUI(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")
	departemenID := c.Query("departemen_id")
	role := c.GetString("user_role")

	daftarPegawai := filterPegawai(nama, jabatan, departemenID)

	// Ambil seluruh daftar departemen untuk pilihan dropdown di UI
	var daftarDepartemen []models.Departemen
	config.DB.Order("id asc").Find(&daftarDepartemen)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"pegawai":      daftarPegawai,
		"departemens":  daftarDepartemen,
		"total":        len(daftarPegawai),
		"nama":         nama,
		"jabatan":      jabatan,
		"departemenID": departemenID,
		"userName":     c.GetString("user_name"),
		"userRole":     role,
		"isAdmin":      role == "admin",
	})
}

// GET /pegawai?nama=...&jabatan=...&departemen_id=...
func GetAllPegawai(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")
	departemenID := c.Query("departemen_id")

	daftarPegawai := filterPegawai(nama, jabatan, departemenID)

	c.JSON(http.StatusOK, gin.H{
		"total": len(daftarPegawai),
		"data":  daftarPegawai,
	})
}

// POST /pegawai
func CreatePegawai(c *gin.Context) {
	var input models.PegawaiInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak lengkap: " + err.Error()})
		return
	}

	deptID := input.DepartemenID
	pegawaiBaru := models.Pegawai{
		Nama:         input.Nama,
		Jabatan:      input.Jabatan,
		Gaji:         input.Gaji,
		DepartemenID: &deptID,
	}

	if err := config.DB.Create(&pegawaiBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data"})
		return
	}

	// Muat relasi departemen pada data yang baru dibuat
	config.DB.Preload("Departemen").First(&pegawaiBaru, pegawaiBaru.ID)

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Pegawai berhasil ditambahkan",
		"data":  pegawaiBaru,
	})
}

// GET /pegawai/:id
func GetPegawaiByID(c *gin.Context) {
	var pegawai models.Pegawai
	id := c.Param("id")

	if err := config.DB.Preload("Departemen").First(&pegawai, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pegawai tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": pegawai})
}

// PUT /pegawai/:id
func UpdatePegawai(c *gin.Context) {
	var pegawai models.Pegawai
	id := c.Param("id")

	if err := config.DB.First(&pegawai, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pegawai tidak ditemukan"})
		return
	}

	var input models.PegawaiInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
		return
	}

	deptID := input.DepartemenID
	config.DB.Model(&pegawai).Updates(models.Pegawai{
		Nama:         input.Nama,
		Jabatan:      input.Jabatan,
		Gaji:         input.Gaji,
		DepartemenID: &deptID,
	})

	config.DB.Preload("Departemen").First(&pegawai, pegawai.ID)

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Data pegawai berhasil diperbarui",
		"data":  pegawai,
	})
}

// DELETE /pegawai/:id
func DeletePegawai(c *gin.Context) {
	var pegawai models.Pegawai
	id := c.Param("id")

	if err := config.DB.First(&pegawai, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pegawai tidak ditemukan"})
		return
	}

	config.DB.Delete(&pegawai)
	c.JSON(http.StatusOK, gin.H{"pesan": "Data pegawai berhasil dihapus"})
}

// POST /departemen (Khusus Admin menambah pilihan departemen baru)
func CreateDepartemen(c *gin.Context) {
	var input struct {
		Nama string `json:"nama" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama departemen wajib diisi"})
		return
	}

	dept := models.Departemen{Nama: strings.TrimSpace(input.Nama)}
	if err := config.DB.Create(&dept).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Departemen sudah ada atau gagal disimpan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Departemen berhasil ditambahkan",
		"data":  dept,
	})
}
