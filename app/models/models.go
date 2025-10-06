package models

import (
	"database/sql"
	"djanGo/orm"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	_ "github.com/lib/pq"              // PostgreSQL driver
	"github.com/joho/godotenv"
)

var DB *sql.DB

// User는 Django 스타일의 사용자 모델입니다
type User struct {
	orm.BaseModel
	Username    string     `json:"username" db:"username" orm:"unique"`
	Email       string     `json:"email" db:"email" orm:"unique"`
	Password    string     `json:"-" db:"password"`
	IsActive    bool       `json:"is_active" db:"is_active" orm:"default:true"`
	IsStaff     bool       `json:"is_staff" db:"is_staff" orm:"default:false"`
	IsSuperuser bool       `json:"is_superuser" db:"is_superuser" orm:"default:false"`
	LastLogin   *time.Time `json:"last_login" db:"last_login"`
}

// TableName은 테이블 이름을 반환합니다
func (u User) TableName() string {
	return "users"
}

// String은 모델의 문자열 표현을 반환합니다
func (u User) String() string {
	return fmt.Sprintf("<User: %s>", u.Username)
}

// GetFullName은 전체 이름을 반환합니다 (username 사용)
func (u User) GetFullName() string {
	return u.Username
}

// Post는 블로그 포스트 모델입니다
type Post struct {
	orm.BaseModel
	Title       string    `json:"title" db:"title"`
	Content     string    `json:"content" db:"content"`
	Slug        string    `json:"slug" db:"slug" orm:"unique"`
	AuthorID    string    `json:"author_id" db:"author_id"`
	IsPublished bool      `json:"is_published" db:"is_published" orm:"default:false"`
	PublishedAt time.Time `json:"published_at" db:"published_at"`
}

// TableName은 테이블 이름을 반환합니다
func (p Post) TableName() string {
	return "posts"
}

// String은 모델의 문자열 표현을 반환합니다
func (p Post) String() string {
	return fmt.Sprintf("<Post: %s>", p.Title)
}

// Category는 카테고리 모델입니다
type Category struct {
	orm.BaseModel
	Name        string `json:"name" db:"name" orm:"unique"`
	Description string `json:"description" db:"description"`
	Slug        string `json:"slug" db:"slug" orm:"unique"`
}

// TableName은 테이블 이름을 반환합니다
func (c Category) TableName() string {
	return "categories"
}

// String은 모델의 문자열 표현을 반환합니다
func (c Category) String() string {
	return fmt.Sprintf("<Category: %s>", c.Name)
}

// 매니저들 - Django의 objects와 같은 역할
var (
	UserManager     *orm.Manager
	PostManager     *orm.Manager
	CategoryManager *orm.Manager
)

// InitDB는 데이터베이스 연결을 초기화하고 매니저들을 설정합니다
func InitDB() (*sql.DB, error) {
	// .env 파일 로드
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbType := getEnv("DB_TYPE", "postgres")
	var dsn string

	switch dbType {
	case "postgres":
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "5432"),
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASSWORD", "password"),
			getEnv("DB_NAME", "django_go"),
			getEnv("DB_SSL_MODE", "disable"),
		)
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			getEnv("DB_USER", "root"),
			getEnv("DB_PASSWORD", "password"),
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "3306"),
			getEnv("DB_NAME", "django_go"),
		)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}

	db, err := sql.Open(dbType, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// 연결 테스트
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	DB = db

	// 매니저들 초기화
	UserManager = orm.NewManager(db, &User{})
	PostManager = orm.NewManager(db, &Post{})
	CategoryManager = orm.NewManager(db, &Category{})

	// 테이블 생성
	if err := createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %v", err)
	}

	log.Println("✅ Database connected successfully")
	return db, nil
}

// createTables는 필요한 테이블들을 생성합니다
func createTables() error {
	queries := []string{
		// Users 테이블
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			username VARCHAR(150) UNIQUE NOT NULL,
			email VARCHAR(254) UNIQUE NOT NULL,
			password VARCHAR(128) NOT NULL,
			first_name VARCHAR(50),
			last_name VARCHAR(50),
			is_active BOOLEAN DEFAULT TRUE,
			is_staff BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			last_login TIMESTAMP WITH TIME ZONE
		)`,

		// Posts 테이블 (기존 구조와 호환)
		`CREATE TABLE IF NOT EXISTS posts (
			id SERIAL PRIMARY KEY,
			title VARCHAR(200) NOT NULL,
			content TEXT NOT NULL,
			slug VARCHAR(200) UNIQUE NOT NULL,
			author_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			is_published BOOLEAN DEFAULT FALSE,
			published_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)`,

		// Categories 테이블
		`CREATE TABLE IF NOT EXISTS categories (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(100) UNIQUE NOT NULL,
			description TEXT,
			slug VARCHAR(100) UNIQUE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)`,

		// 인덱스들
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_author ON posts(author_id)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_published ON posts(is_published)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_slug ON posts(slug)`,
		`CREATE INDEX IF NOT EXISTS idx_categories_slug ON categories(slug)`,
	}

	for _, query := range queries {
		if _, err := DB.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query: %v", err)
		}
	}

	return nil
}

// 편의 함수들 - Django 스타일

// GetAllUsers는 모든 활성 사용자를 반환합니다 (레거시 지원)
func GetAllUsers() ([]interface{}, error) {
	return UserManager.Filter("is_active", true).Execute()
}

// GetUserByID는 ID로 사용자를 조회합니다 (레거시 지원)
func GetUserByID(id string) (interface{}, error) {
	return UserManager.Get("id", id)
}

// GetUserByUsername은 사용자명으로 사용자를 조회합니다 (레거시 지원)
func GetUserByUsername(username string) (interface{}, error) {
	return UserManager.Get("username", username)
}

// DeleteUser는 사용자를 삭제합니다 (레거시 지원)
func DeleteUser(id string) error {
	// Soft delete
	_, err := DB.Exec("UPDATE users SET is_active = FALSE WHERE id = $1", id)
	return err
}

// ValidateUser는 사용자 인증을 검증합니다 (레거시 지원)
func ValidateUser(username, password string) (interface{}, error) {
	user, err := UserManager.Get("username", username, "password", password)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// 마지막 로그인 시간 업데이트
	now := time.Now()
	_, err = DB.Exec("UPDATE users SET last_login = $1 WHERE username = $2", now, username)
	if err != nil {
		log.Printf("Failed to update last login: %v", err)
	}

	return user, nil
}

// getEnv는 환경 변수를 가져오거나 기본값을 반환합니다
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}