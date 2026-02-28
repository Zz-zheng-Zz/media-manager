package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// 初始化数据库
func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./media.db")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 创建表
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS media_files (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		size INTEGER NOT NULL,
		path TEXT NOT NULL,
		thumbnail_path TEXT,
		uploaded_at TIMESTAMP NOT NULL
	);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// 检查 sort_order 字段
	var colExists int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('media_files') WHERE name='sort_order'").Scan(&colExists)
	if colExists == 0 {
		_, err = db.Exec("ALTER TABLE media_files ADD COLUMN sort_order INTEGER DEFAULT 0")
		if err != nil {
			log.Printf("Failed to add sort_order column: %v", err)
		}
	}
    
    // Performance Optimization: Add Indexes
    _, err = db.Exec("CREATE INDEX IF NOT EXISTS idx_uploaded_at ON media_files(uploaded_at)")
    if err != nil {
        log.Printf("Failed to create index on uploaded_at: %v", err)
    }
    _, err = db.Exec("CREATE INDEX IF NOT EXISTS idx_sort_order ON media_files(sort_order)")
    if err != nil {
        log.Printf("Failed to create index on sort_order: %v", err)
    }

	// 检查是否已有数据，没有则插入示例数据
	count := 0
	err = db.QueryRow("SELECT COUNT(*) FROM media_files").Scan(&count)
	if err != nil {
		log.Printf("Failed to count media files: %v", err)
	}

	if count == 0 {
		// 插入示例照片
		_, err = db.Exec(`
			INSERT INTO media_files (id, name, type, size, path, thumbnail_path, uploaded_at)
			VALUES
				(?, ?, ?, ?, ?, ?, ?),
				(?, ?, ?, ?, ?, ?, ?),
				(?, ?, ?, ?, ?, ?, ?),
				(?, ?, ?, ?, ?, ?, ?)
		`,
			"sample1", "example-photo1.jpg", "image/jpeg", 2048000, "./storage/example-photo1.jpg", "", time.Now().Add(-24*time.Hour),
			"sample2", "example-photo2.jpg", "image/jpeg", 1536000, "./storage/example-photo2.jpg", "", time.Now().Add(-48*time.Hour),
			"sample3", "example-video1.mp4", "video/mp4", 10485760, "./storage/example-video1.mp4", "", time.Now().Add(-72*time.Hour),
			"sample4", "example-video2.mp4", "video/mp4", 8388608, "./storage/example-video2.mp4", "", time.Now().Add(-96*time.Hour),
		)

		if err != nil {
			log.Printf("Failed to insert sample data: %v", err)
		} else {
			log.Println("Sample data inserted successfully")
		}
	}
}

// 从数据库获取所有媒体文件
func getAllMediaFiles() ([]MediaFile, error) {
	rows, err := db.Query("SELECT id, name, type, size, path, thumbnail_path, uploaded_at FROM media_files ORDER BY sort_order ASC, uploaded_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mediaFiles []MediaFile
	for rows.Next() {
		var mf MediaFile
		var thumbnailPath sql.NullString

		if err := rows.Scan(&mf.ID, &mf.Name, &mf.Type, &mf.Size, &mf.Path, &thumbnailPath, &mf.UploadedAt); err != nil {
			return nil, err
		}

		if thumbnailPath.Valid {
			mf.ThumbnailPath = thumbnailPath.String
		}

		mediaFiles = append(mediaFiles, mf)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return mediaFiles, nil
}
