package database

import (
	"log"

	"github.com/qmit-pro/go-example/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB 데이터베이스 초기화
func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("데이터베이스 연결 실패:", err)
	}

	// 테이블 생성
	createTable()
}

// createTable 사용자 테이블 생성
func createTable() {
	// GORM을 사용하여 테이블 자동 생성
	err := DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("테이블 생성 실패:", err)
	}

	// 샘플 데이터 삽입
	insertSampleData()
}

// insertSampleData 샘플 데이터 삽입
func insertSampleData() {
	// 기존 데이터 확인
	var count int64
	DB.Model(&models.User{}).Count(&count)

	// 데이터가 없으면 샘플 데이터 삽입
	if count == 0 {
		sampleUsers := []models.User{
			{Name: "a_person", Email: "a_person@example.com", Age: 25},
			{Name: "b_person", Email: "b_person@example.com", Age: 30},
			{Name: "c_person", Email: "c_person@example.com", Age: 28},
			{Name: "d_person", Email: "d_person@example.com", Age: 32},
		}

		result := DB.Create(&sampleUsers)
		if result.Error != nil {
			log.Fatal("샘플 데이터 삽입 실패:", result.Error)
		}
		log.Println("샘플 데이터가 삽입되었습니다.")
	}
}
