package migrations

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Migration 구조체는 Django 스타일의 마이그레이션을 나타냅니다
type Migration struct {
	Name         string
	Dependencies []string
	Operations   []Operation
	Applied      bool
	AppliedAt    *time.Time
}

// Operation 인터페이스는 마이그레이션 작업을 정의합니다
type Operation interface {
	Apply(db *sql.DB) error
	Reverse(db *sql.DB) error
	String() string
}

// CreateTable 작업
type CreateTable struct {
	Name   string
	Fields map[string]string
}

func (ct *CreateTable) Apply(db *sql.DB) error {
	var fields []string
	for name, definition := range ct.Fields {
		fields = append(fields, fmt.Sprintf("%s %s", name, definition))
	}
	
	query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", ct.Name, strings.Join(fields, ", "))
	_, err := db.Exec(query)
	return err
}

func (ct *CreateTable) Reverse(db *sql.DB) error {
	query := fmt.Sprintf("DROP TABLE IF EXISTS %s", ct.Name)
	_, err := db.Exec(query)
	return err
}

func (ct *CreateTable) String() string {
	return fmt.Sprintf("CreateTable: %s", ct.Name)
}

// AddField 작업
type AddField struct {
	Table string
	Field string
	Definition string
}

func (af *AddField) Apply(db *sql.DB) error {
	query := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", af.Table, af.Field, af.Definition)
	_, err := db.Exec(query)
	return err
}

func (af *AddField) Reverse(db *sql.DB) error {
	query := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", af.Table, af.Field)
	_, err := db.Exec(query)
	return err
}

func (af *AddField) String() string {
	return fmt.Sprintf("AddField: %s.%s", af.Table, af.Field)
}

// DropField 작업
type DropField struct {
	Table string
	Field string
}

func (df *DropField) Apply(db *sql.DB) error {
	query := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", df.Table, df.Field)
	_, err := db.Exec(query)
	return err
}

func (df *DropField) Reverse(db *sql.DB) error {
	// 역방향은 복잡하므로 기본 구현만 제공
	return fmt.Errorf("cannot reverse DropField operation for %s.%s", df.Table, df.Field)
}

func (df *DropField) String() string {
	return fmt.Sprintf("DropField: %s.%s", df.Table, df.Field)
}

// RawSQL 작업
type RawSQL struct {
	SQL string
	ReverseSQL string
}

func (rs *RawSQL) Apply(db *sql.DB) error {
	_, err := db.Exec(rs.SQL)
	return err
}

func (rs *RawSQL) Reverse(db *sql.DB) error {
	if rs.ReverseSQL == "" {
		return fmt.Errorf("no reverse SQL provided")
	}
	_, err := db.Exec(rs.ReverseSQL)
	return err
}

func (rs *RawSQL) String() string {
	return fmt.Sprintf("RawSQL: %s", rs.SQL)
}

// MigrationManager는 Django 스타일의 마이그레이션 관리자입니다
type MigrationManager struct {
	DB            *sql.DB
	MigrationsDir string
}

// NewMigrationManager는 새로운 마이그레이션 매니저를 생성합니다
func NewMigrationManager(db *sql.DB, migrationsDir string) *MigrationManager {
	return &MigrationManager{
		DB:            db,
		MigrationsDir: migrationsDir,
	}
}

// InitMigrationTable은 마이그레이션 히스토리 테이블을 생성합니다
func (mm *MigrationManager) InitMigrationTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS django_migrations (
		id SERIAL PRIMARY KEY,
		app VARCHAR(255) NOT NULL,
		name VARCHAR(255) NOT NULL,
		applied TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(app, name)
	)`
	
	_, err := mm.DB.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create migration table: %v", err)
	}
	
	log.Println("✅ Migration table initialized")
	return nil
}

// MakeMigrations는 Django의 makemigrations와 같은 기능입니다
func (mm *MigrationManager) MakeMigrations(appName string) error {
	// 기존 마이그레이션 파일들을 확인
	migrationFiles, err := mm.getMigrationFiles()
	if err != nil {
		return err
	}
	
	// 다음 마이그레이션 번호 계산
	nextNumber := mm.getNextMigrationNumber(migrationFiles)
	
	// 마이그레이션 파일명 생성
	timestamp := time.Now().Format("20060102_1504")
	fileName := fmt.Sprintf("%04d_%s_auto.py", nextNumber, timestamp)
	filePath := filepath.Join(mm.MigrationsDir, fileName)
	
	// 마이그레이션 파일 내용 생성
	content := mm.generateMigrationContent(nextNumber, migrationFiles)
	
	// 파일 작성
	err = ioutil.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write migration file: %v", err)
	}
	
	log.Printf("✅ Created migration: %s", fileName)
	return nil
}

// Migrate는 Django의 migrate 명령어와 같은 기능입니다
func (mm *MigrationManager) Migrate() error {
	// 마이그레이션 테이블 초기화
	if err := mm.InitMigrationTable(); err != nil {
		return err
	}
	
	// 적용되지 않은 마이그레이션 찾기
	unappliedMigrations, err := mm.getUnappliedMigrations()
	if err != nil {
		return err
	}
	
	if len(unappliedMigrations) == 0 {
		log.Println("✅ No migrations to apply")
		return nil
	}
	
	// 마이그레이션 적용
	for _, migration := range unappliedMigrations {
		if err := mm.applyMigration(migration); err != nil {
			return fmt.Errorf("failed to apply migration %s: %v", migration, err)
		}
		
		// 적용 기록 저장
		if err := mm.recordMigration("default", migration); err != nil {
			return fmt.Errorf("failed to record migration %s: %v", migration, err)
		}
		
		log.Printf("✅ Applied migration: %s", migration)
	}
	
	return nil
}

// ShowMigrations는 Django의 showmigrations와 같은 기능입니다
func (mm *MigrationManager) ShowMigrations() error {
	migrationFiles, err := mm.getMigrationFiles()
	if err != nil {
		return err
	}
	
	appliedMigrations, err := mm.getAppliedMigrations()
	if err != nil {
		return err
	}
	
	appliedMap := make(map[string]bool)
	for _, applied := range appliedMigrations {
		appliedMap[applied] = true
	}
	
	fmt.Println("default")
	for _, migration := range migrationFiles {
		status := "[ ]"
		if appliedMap[migration] {
			status = "[X]"
		}
		fmt.Printf(" %s %s\n", status, migration)
	}
	
	return nil
}

// 내부 메서드들

// GetMigrationFiles는 마이그레이션 파일 목록을 반환합니다 (public 메서드)
func (mm *MigrationManager) GetMigrationFiles() ([]string, error) {
	return mm.getMigrationFiles()
}

func (mm *MigrationManager) getMigrationFiles() ([]string, error) {
	files, err := ioutil.ReadDir(mm.MigrationsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %v", err)
	}
	
	var migrationFiles []string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".py") && !strings.HasPrefix(file.Name(), "__") {
			migrationFiles = append(migrationFiles, strings.TrimSuffix(file.Name(), ".py"))
		}
	}
	
	sort.Strings(migrationFiles)
	return migrationFiles, nil
}

func (mm *MigrationManager) getNextMigrationNumber(migrationFiles []string) int {
	if len(migrationFiles) == 0 {
		return 1
	}
	
	// 마지막 마이그레이션 파일에서 번호 추출
	lastFile := migrationFiles[len(migrationFiles)-1]
	parts := strings.Split(lastFile, "_")
	if len(parts) > 0 {
		if num, err := strconv.Atoi(parts[0]); err == nil {
			return num + 1
		}
	}
	
	return len(migrationFiles) + 1
}

func (mm *MigrationManager) generateMigrationContent(migrationNumber int, existingMigrations []string) string {
	dependencies := "[]"
	if len(existingMigrations) > 0 {
		lastMigration := existingMigrations[len(existingMigrations)-1]
		dependencies = fmt.Sprintf("[\n        ('default', '%s'),\n    ]", lastMigration)
	}
	
	return fmt.Sprintf(`# Generated by DjanGo on %s

from django.db import migrations, models


class Migration(migrations.Migration):

    dependencies = %s

    operations = [
        # Add your operations here
        # migrations.CreateModel(
        #     name='ExampleModel',
        #     fields=[
        #         ('id', models.AutoField(primary_key=True)),
        #         ('name', models.CharField(max_length=100)),
        #         ('created_at', models.DateTimeField(auto_now_add=True)),
        #     ],
        # ),
        migrations.RunSQL(
            "SELECT 1;",  # Forward SQL
            "SELECT 1;",  # Reverse SQL (optional)
        ),
    ]
`, time.Now().Format("2006-01-02 15:04:05"), dependencies)
}

// GetUnappliedMigrations는 적용되지 않은 마이그레이션을 반환합니다 (public 메서드)
func (mm *MigrationManager) GetUnappliedMigrations() ([]string, error) {
	return mm.getUnappliedMigrations()
}

func (mm *MigrationManager) getUnappliedMigrations() ([]string, error) {
	allMigrations, err := mm.getMigrationFiles()
	if err != nil {
		return nil, err
	}
	
	appliedMigrations, err := mm.getAppliedMigrations()
	if err != nil {
		return nil, err
	}
	
	appliedMap := make(map[string]bool)
	for _, applied := range appliedMigrations {
		appliedMap[applied] = true
	}
	
	var unapplied []string
	for _, migration := range allMigrations {
		if !appliedMap[migration] {
			unapplied = append(unapplied, migration)
		}
	}
	
	return unapplied, nil
}

// GetAppliedMigrations는 적용된 마이그레이션을 반환합니다 (public 메서드)  
func (mm *MigrationManager) GetAppliedMigrations() ([]string, error) {
	return mm.getAppliedMigrations()
}

func (mm *MigrationManager) getAppliedMigrations() ([]string, error) {
	query := "SELECT name FROM django_migrations WHERE app = 'default' ORDER BY id"
	rows, err := mm.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var migrations []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		migrations = append(migrations, name)
	}
	
	return migrations, nil
}

func (mm *MigrationManager) applyMigration(migrationName string) error {
	// 실제 마이그레이션 파일을 파싱하고 적용하는 로직
	// 여기서는 간단한 예제로 구현
	
	filePath := filepath.Join(mm.MigrationsDir, migrationName+".py")
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return err
	}
	
	// Python 마이그레이션 파일에서 SQL 추출 (간단한 파싱)
	contentStr := string(content)
	if strings.Contains(contentStr, "RunSQL") {
		// RunSQL 구문 찾기
		sqlStart := strings.Index(contentStr, `"`) + 1
		sqlEnd := strings.Index(contentStr[sqlStart:], `"`) + sqlStart
		
		if sqlStart > 0 && sqlEnd > sqlStart {
			sql := contentStr[sqlStart:sqlEnd]
			if sql != "SELECT 1;" { // 기본 템플릿이 아닌 경우만 실행
				_, err := mm.DB.Exec(sql)
				if err != nil {
					return fmt.Errorf("failed to execute SQL: %v", err)
				}
			}
		}
	}
	
	return nil
}

func (mm *MigrationManager) recordMigration(app, migrationName string) error {
	query := "INSERT INTO django_migrations (app, name) VALUES ($1, $2)"
	_, err := mm.DB.Exec(query, app, migrationName)
	return err
}

// CreateMigrationFile은 특정 마이그레이션 파일을 생성합니다
func (mm *MigrationManager) CreateMigrationFile(name string, operations []Operation) error {
	migrationFiles, err := mm.getMigrationFiles()
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	
	nextNumber := mm.getNextMigrationNumber(migrationFiles)
	timestamp := time.Now().Format("20060102_1504")
	fileName := fmt.Sprintf("%04d_%s_%s.py", nextNumber, timestamp, name)
	filePath := filepath.Join(mm.MigrationsDir, fileName)
	
	dependencies := "[]"
	if len(migrationFiles) > 0 {
		lastMigration := migrationFiles[len(migrationFiles)-1]
		dependencies = fmt.Sprintf("[\n        ('default', '%s'),\n    ]", lastMigration)
	}
	
	// 작업들을 Python 코드로 변환
	var operationsCode []string
	for _, op := range operations {
		operationsCode = append(operationsCode, mm.operationToPython(op))
	}
	
	content := fmt.Sprintf(`# Generated by DjanGo on %s

from django.db import migrations, models


class Migration(migrations.Migration):

    dependencies = %s

    operations = [
%s
    ]
`, time.Now().Format("2006-01-02 15:04:05"), dependencies, strings.Join(operationsCode, ",\n"))
	
	err = ioutil.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write migration file: %v", err)
	}
	
	log.Printf("✅ Created migration: %s", fileName)
	return nil
}

func (mm *MigrationManager) operationToPython(op Operation) string {
	switch o := op.(type) {
	case *CreateTable:
		var fields []string
		for name, def := range o.Fields {
			fields = append(fields, fmt.Sprintf("            ('%s', '%s')", name, def))
		}
		return fmt.Sprintf(`        migrations.RunSQL(
            "CREATE TABLE IF NOT EXISTS %s (%s);",
            "DROP TABLE IF EXISTS %s;"
        )`, o.Name, strings.Join(fields, ", "), o.Name)
	case *AddField:
		return fmt.Sprintf(`        migrations.RunSQL(
            "ALTER TABLE %s ADD COLUMN %s %s;",
            "ALTER TABLE %s DROP COLUMN %s;"
        )`, o.Table, o.Field, o.Definition, o.Table, o.Field)
	case *RawSQL:
		return fmt.Sprintf(`        migrations.RunSQL(
            "%s",
            "%s"
        )`, o.SQL, o.ReverseSQL)
	default:
		return fmt.Sprintf(`        migrations.RunSQL("SELECT 1;", "SELECT 1;")`)
	}
}