package controllers

import (
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"

	"github.com/gin-gonic/gin"
)

// Fungsi helper untuk menyaring data berdasarkan query parameter nama & jabatan
func filterPegawai(nama string, jabatan string) []models.Pegawai {
	var daftarPegawai []models.Pegawai
	query := config.DB.Model(&models.Pegawai{})

	if nama != "" {
		query = query.Where("nama LIKE ?", "%"+nama+"%")
	}
	if jabatan != "" {
		query = query.Where("jabatan LIKE ?", "%"+jabatan+"%")
	}

	query.Order("id asc").Find(&daftarPegawai)
	return daftarPegawai
}

// GET / (Menampilkan Desain UI Tabel HTML & CSS)
// GET / (Menampilkan Desain UI Tabel HTML & CSS)
// GET / (Menampilkan Desain UI Tabel HTML & CSS)
func ShowDashboardUI(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")
	role := c.GetString("user_role")

	daftarPegawai := filterPegawai(nama, jabatan)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"pegawai":  daftarPegawai,
		"total":    len(daftarPegawai),
		"nama":     nama,
		"jabatan":  jabatan,
		"userName": c.GetString("user_name"),
		"userRole": role,
		"isAdmin":  role == "admin",
	})
}
// GET /pegawai?nama=...&jabatan=... (API JSON)
func GetAllPegawai(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")

	daftarPegawai := filterPegawai(nama, jabatan)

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

	pegawaiBaru := models.Pegawai{
		Nama:    input.Nama,
		Jabatan: input.Jabatan,
		Gaji:    input.Gaji,
	}

	if err := config.DB.Create(&pegawaiBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Pegawai berhasil ditambahkan",
		"data":  pegawaiBaru,
	})
}

// GET /pegawai/:id
func GetPegawaiByID(c *gin.Context) {
	var pegawai models.Pegawai
	id := c.Param("id")

	if err := config.DB.First(&pegawai, id).Error; err != nil {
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

	config.DB.Model(&pegawai).Updates(models.Pegawai{
		Nama:    input.Nama,
		Jabatan: input.Jabatan,
		Gaji:    input.Gaji,
	})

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