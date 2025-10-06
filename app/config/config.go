package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config는 애플리케이션 설정을 담는 구조체입니다
type Config struct {
	// 서버 설정
	ServerHost string
	ServerPort string
	
	// 데이터베이스 설정
	DBType     string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	
	// JWT 설정
	JWTSecret string
	JWTExpiry time.Duration
	
	// 정적 파일 및 템플릿
	StaticDir   string
	TemplateDir string
	
	// 로깅
	LogLevel string
	
	// CORS 설정
	CORSAllowedOrigins []string
	CORSAllowedMethods []string
	CORSAllowedHeaders []string
	
	// 기타
	Debug bool
}

// LoadConfig는 설정을 로드합니다
func LoadConfig() *Config {
	// .env 파일 로드
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	config := &Config{
		// 기본값 설정
		ServerHost:  getEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort:  getEnv("SERVER_PORT", "8000"),
		
		DBType:     getEnv("DB_TYPE", "postgres"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "django_go"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),
		
		JWTSecret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-here"),
		JWTExpiry: parseTimeDuration(getEnv("JWT_EXPIRY", "24h")),
		
		StaticDir:   getEnv("STATIC_DIR", "./static"),
		TemplateDir: getEnv("TEMPLATE_DIR", "./templates"),
		
		LogLevel: getEnv("LOG_LEVEL", "info"),
		
		CORSAllowedOrigins: parseStringSlice(getEnv("CORS_ALLOWED_ORIGINS", "*")),
		CORSAllowedMethods: parseStringSlice(getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,OPTIONS")),
		CORSAllowedHeaders: parseStringSlice(getEnv("CORS_ALLOWED_HEADERS", "Content-Type,Authorization")),
		
		Debug: parseBool(getEnv("DEBUG", "false")),
	}

	return config
}

// getEnv는 환경 변수를 가져오거나 기본값을 반환합니다
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// parseBool는 문자열을 불린으로 변환합니다
func parseBool(value string) bool {
	result, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return result
}

// parseTimeDuration은 문자열을 time.Duration으로 변환합니다
func parseTimeDuration(value string) time.Duration {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 24 * time.Hour // 기본값: 24시간
	}
	return duration
}

// parseStringSlice는 쉼표로 구분된 문자열을 슬라이스로 변환합니다
func parseStringSlice(value string) []string {
	if value == "" {
		return []string{}
	}
	
	var result []string
	for _, item := range strings.Split(value, ",") {
		result = append(result, strings.TrimSpace(item))
	}
	return result
}