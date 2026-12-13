package controllers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Helper untuk menyusun query filter yang dipakai bersama oleh UI, API, dan Export CSV
func buildFilteredQuery(nama string, jabatan string, departemenID string) *gorm.DB {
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

	return query
}

// GET / (Menampilkan Dashboard UI dengan Pagination)
func ShowDashboardUI(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")
	departemenID := c.Query("departemen_id")
	role := c.GetString("user_role")

	limit := 5
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	query := buildFilteredQuery(nama, jabatan, departemenID)
	var totalData int64
	query.Count(&totalData)

	totalPages := int(math.Ceil(float64(totalData) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	offset := (page - 1) * limit
	var daftarPegawai []models.Pegawai
	query.Order("id asc").Limit(limit).Offset(offset).Find(&daftarPegawai)

	var daftarDepartemen []models.Departemen
	config.DB.Order("id asc").Find(&daftarDepartemen)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"activePage":   "pegawai",
		"pegawai":      daftarPegawai,
		"departemens":  daftarDepartemen,
		"total":        totalData,
		"nama":         nama,
		"jabatan":      jabatan,
		"departemenID": departemenID,
		"userName":     c.GetString("user_name"),
		"userRole":     role,
		"userTrack":    c.GetString("user_track"),
		"totalPoin":    0,
		"isAdmin":      role == "admin",
		"currentPage":  page,
		"totalPages":   totalPages,
		"hasPrev":      page > 1,
		"hasNext":      page < totalPages,
		"prevPage":     page - 1,
		"nextPage":     page + 1,
	})
}

// GET /pegawai/export/csv (Unduh laporan CSV sesuai filter aktif)
func ExportPegawaiCSV(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")
	departemenID := c.Query("departemen_id")

	// Ambil seluruh data hasil filter (tanpa Limit/Offset pagination)
	var daftarPegawai []models.Pegawai
	buildFilteredQuery(nama, jabatan, departemenID).Order("id asc").Find(&daftarPegawai)

	var buf bytes.Buffer
	// Tambahkan UTF-8 BOM agar Excel langsung membaca karakter & kolom dengan rapi
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(&buf)

	// Tulis baris header CSV
	writer.Write([]string{"ID", "Nama Pegawai", "Departemen", "Jabatan", "Gaji (Rp)", "Tanggal Dibuat"})

	// Tulis setiap baris data pegawai
	for _, p := range daftarPegawai {
		namaDept := "-"
		if p.Departemen != nil {
			namaDept = p.Departemen.Nama
		}

		writer.Write([]string{
			strconv.Itoa(int(p.ID)),
			p.Nama,
			namaDept,
			p.Jabatan,
			strconv.Itoa(p.Gaji),
			p.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	writer.Flush()

	namaFile := fmt.Sprintf("laporan_pegawai_%s.csv", time.Now().Format("2006-01-02"))
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+namaFile)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

// GET /pegawai?nama=...&jabatan=...&departemen_id=...&page=... (REST API JSON dengan Pagination)
func GetAllPegawai(c *gin.Context) {
	nama := c.Query("nama")
	jabatan := c.Query("jabatan")
	departemenID := c.Query("departemen_id")

	limit := 5
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	query := buildFilteredQuery(nama, jabatan, departemenID)
	var totalData int64
	query.Count(&totalData)

	totalPages := int(math.Ceil(float64(totalData) / float64(limit)))
	offset := (page - 1) * limit

	var daftarPegawai []models.Pegawai
	query.Order("id asc").Limit(limit).Offset(offset).Find(&daftarPegawai)

	c.JSON(http.StatusOK, gin.H{
		"total_data":   totalData,
		"current_page": page,
		"total_pages":  totalPages,
		"per_page":     limit,
		"data":         daftarPegawai,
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

// POST /departemen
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
