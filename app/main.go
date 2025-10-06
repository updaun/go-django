package main

import (
	"djanGo/core"
	"djanGo/docs"
	"djanGo/handlers"
	"djanGo/middleware"
	"djanGo/migrations"
	"djanGo/models"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// 프레임워크 초기화
	app := core.NewDjanGo()

	// 문서 생성기 초기화
	docGen := docs.NewDocGenerator()
	docGen.SetInfo(docs.SwaggerInfo{
		Title:       "DjanGo Framework API",
		Description: "Django의 강력함과 Go 언어의 성능을 결합한 웹 프레임워크 API",
		Version:     "1.0.0",
		Host:        "localhost:8000",
		BasePath:    "/api/v1",
		Schemes:     []string{"http", "https"},
		Contact: &docs.ContactInfo{
			Name:  "DjanGo Team",
			Email: "team@django-go.dev",
			URL:   "https://github.com/yourusername/django-go",
		},
		License: &docs.LicenseInfo{
			Name: "MIT",
			URL:  "https://opensource.org/licenses/MIT",
		},
		Tags: []docs.TagInfo{
			{
				Name:        "users",
				Description: "사용자 관리 API",
			},
			{
				Name:        "auth",
				Description: "인증 관련 API",
			},
		},
	})

	// 미들웨어 등록
	app.Use(middleware.Logger())
	app.Use(middleware.CORS())
	app.Use(middleware.Recovery())

	// 데이터베이스 연결
	db, err := models.InitDB()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()
	
	// 마이그레이션 테이블 초기화
	migrationsDir := filepath.Join("migrations")
	migrationManager := migrations.NewMigrationManager(db, migrationsDir)
	if err := migrationManager.InitMigrationTable(); err != nil {
		log.Printf("Warning: Failed to initialize migration table: %v", err)
	}

	// 라우트 설정 (문서화 포함)
	setupDocumentedRoutes(app, docGen)

	// 문서 라우트 설정
	docs.SetupDocsRoutes(app, docGen)

	// 정적 파일 서빙
	app.Static("/static/", "./static/")

	// 서버 시작
	log.Println("🚀 DjanGo server starting on :8000")
	log.Println("📚 API Documentation: http://localhost:8000/docs")
	log.Println("🔗 Swagger JSON: http://localhost:8000/docs/swagger.json")
	log.Fatal(http.ListenAndServe(":8000", app))
}

// setupDocumentedRoutes 는 문서화된 라우트들을 설정합니다
func setupDocumentedRoutes(app *core.DjanGo, docGen *docs.DocGenerator) {
	// 문서화된 라우터 생성
	router := docs.NewDocumentedRouter(docGen)
	
	// 모델 등록 (API 문서에서 사용)
	docGen.AddModel("User", models.User{})
	docGen.AddModel("ErrorResponse", map[string]string{"error": "error message"})
	docGen.AddModel("SuccessResponse", map[string]string{"status": "success", "message": "success message"})
	
	// 사용자 관련 API 문서화
	usersGroup := docs.NewAPIGroup(router, "/api/v1", "users")
	
	// Django 스타일 ORM 사용 라우트들
	
	// GET /api/v1/users/simple - 간단한 사용자 조회 테스트
	usersGroup.GET("/users/simple", docs.NewHandlerWithDoc(
		handlers.SimpleUserListHandler,
		docs.Doc("간단한 사용자 조회", "SQL 직접 실행으로 Django ORM 스타일 시뮬레이션").
			WithTags("users", "test").
			WithResponse(200, "성공", map[string]interface{}{}).
			StandardResponses(),
	))

	// GET /api/v1/users - 모든 사용자 조회 (Django 스타일)
	usersGroup.GET("/users", docs.NewHandlerWithDoc(
		handlers.UserListHandler,
		docs.Doc("모든 사용자 조회", "Django 스타일 ORM을 사용한 모든 사용자 목록 조회").
			WithTags("users", "django-orm").
			WithResponse(200, "성공", []models.User{}).
			WithResponseExample(200, "성공", map[string]interface{}{
				"users": []map[string]interface{}{
					{
						"id":         "550e8400-e29b-41d4-a716-446655440000",
						"username":   "john_doe",
						"email":      "john@example.com",
						"is_active":  true,
						"created_at": "2024-01-15T10:30:00Z",
						"updated_at": "2024-01-15T10:30:00Z",
					},
				},
				"count": 1,
			}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/active - 활성 사용자만 조회
	usersGroup.GET("/users/active", docs.NewHandlerWithDoc(
		handlers.ActiveUsersHandler,
		docs.Doc("활성 사용자 조회", "User.objects.filter(is_active=True) 스타일").
			WithTags("users", "django-orm").
			WithResponse(200, "성공", []models.User{}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/staff - 스태프 사용자 조회
	usersGroup.GET("/users/staff", docs.NewHandlerWithDoc(
		handlers.StaffUsersHandler,
		docs.Doc("스태프 사용자 조회", "User.objects.filter(is_staff=True, is_active=True).order_by('-created_at') 스타일").
			WithTags("users", "django-orm").
			WithResponse(200, "성공", []models.User{}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/recent - 최근 사용자 조회
	usersGroup.GET("/users/recent", docs.NewHandlerWithDoc(
		handlers.RecentUsersHandler,
		docs.Doc("최근 사용자 조회", "User.objects.filter(is_active=True).order_by('-created_at')[:limit] 스타일").
			WithTags("users", "django-orm").
			WithQueryParam("limit", "제한 수", "10", false).
			WithResponse(200, "성공", []models.User{}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/search - 사용자 검색
	usersGroup.GET("/users/search", docs.NewHandlerWithDoc(
		handlers.UserSearchHandler,
		docs.Doc("사용자 검색", "User.objects.filter(username__icontains=query) 스타일").
			WithTags("users", "django-orm").
			WithQueryParam("q", "검색어", "john", true).
			WithResponse(200, "성공", []models.User{}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/stats - 사용자 통계
	usersGroup.GET("/users/stats", docs.NewHandlerWithDoc(
		handlers.UserCountHandler,
		docs.Doc("사용자 통계", "User.objects.count() 등의 집계 함수 사용 예제").
			WithTags("users", "django-orm", "stats").
			WithResponse(200, "성공", map[string]interface{}{
				"total_users":  0,
				"active_users": 0,
				"staff_users":  0,
			}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/exists - 사용자 존재 확인
	usersGroup.GET("/users/exists", docs.NewHandlerWithDoc(
		handlers.UserExistsHandler,
		docs.Doc("사용자 존재 확인", "User.objects.filter(username=username).exists() 스타일").
			WithTags("users", "django-orm").
			WithQueryParam("username", "사용자명", "john_doe", true).
			WithResponse(200, "성공", map[string]interface{}{
				"exists":   true,
				"username": "john_doe",
			}).
			StandardResponses(),
	))
	
	// POST /api/v1/users - 새 사용자 생성 (Django 스타일)
	usersGroup.POST("/users", docs.NewHandlerWithDoc(
		handlers.UserListHandler, // 임시로 목록 핸들러 사용
		docs.Doc("새 사용자 생성", "Django 스타일 ORM을 사용한 사용자 생성 (User.objects.create())").
			WithTags("users", "django-orm").
			WithBodyParam("user", "사용자 정보", map[string]interface{}{
				"username":   "new_user",
				"email":      "new@example.com",
				"password":   "secure_password",
				"first_name": "John",
				"last_name":  "Doe",
			}).
			WithResponse(201, "생성됨", models.User{}).
			WithResponseExample(201, "생성됨", map[string]interface{}{
				"id":         "550e8400-e29b-41d4-a716-446655440001",
				"username":   "new_user",
				"email":      "new@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"is_active":  true,
				"created_at": "2024-01-15T11:30:00Z",
				"updated_at": "2024-01-15T11:30:00Z",
			}).
			StandardResponses(),
	))
	
	// GET /api/v1/users/:id - 특정 사용자 조회 (Django 스타일)
	usersGroup.GET("/users/:id", docs.NewHandlerWithDoc(
		handlers.UserDetailHandler,
		docs.Doc("사용자 상세 조회", "User.objects.get(id=id) 스타일로 특정 사용자 조회").
			WithTags("users", "django-orm").
			WithPathParam("id", "사용자 ID").
			WithResponse(200, "성공", models.User{}).
			WithResponseExample(200, "성공", map[string]interface{}{
				"id":         "550e8400-e29b-41d4-a716-446655440000",
				"username":   "john_doe",
				"email":      "john@example.com",
				"first_name": "John",
				"last_name":  "Doe",
				"is_active":  true,
				"created_at": "2024-01-15T10:30:00Z",
				"updated_at": "2024-01-15T10:30:00Z",
			}).
			StandardResponses(),
	))
	
	// PUT /api/v1/users/:id - 사용자 정보 수정
	usersGroup.PUT("/users/:id", docs.NewHandlerWithDoc(
		updateUserHandler,
		docs.Doc("사용자 정보 수정", "특정 사용자의 정보를 수정합니다").
			WithTags("users").
			WithPathParam("id", "사용자 ID").
			WithBodyParam("user", "수정할 사용자 정보", models.User{}).
			WithResponse(200, "성공", models.User{}).
			StandardResponses(),
	))
	
	// DELETE /api/v1/users/:id - 사용자 삭제
	usersGroup.DELETE("/users/:id", docs.NewHandlerWithDoc(
		deleteUserHandler,
		docs.Doc("사용자 삭제", "특정 사용자를 삭제합니다").
			WithTags("users").
			WithPathParam("id", "사용자 ID").
			WithResponseExample(200, "성공", map[string]string{
				"status": "User deleted successfully",
			}).
			StandardResponses(),
	))
	
	// Post 관련 Django 스타일 라우트들
	postsGroup := docs.NewAPIGroup(router, "/api/v1", "posts")
	
	// GET /api/v1/posts - 게시물 목록 조회
	postsGroup.GET("/posts", docs.NewHandlerWithDoc(
		handlers.PostListHandler,
		docs.Doc("게시물 목록 조회", "Post.objects.filter(published=True).order_by('-created_at') 스타일").
			WithTags("posts", "django-orm").
			WithResponse(200, "성공", []models.Post{}).
			StandardResponses(),
	))
	
	// GET /api/v1/posts/popular - 인기 게시물 조회
	postsGroup.GET("/posts/popular", docs.NewHandlerWithDoc(
		handlers.PopularPostsHandler,
		docs.Doc("인기 게시물 조회", "Post.objects.filter(published=True).order_by('-view_count')[:limit] 스타일").
			WithTags("posts", "django-orm").
			WithQueryParam("limit", "제한 수", "10", false).
			WithResponse(200, "성공", []models.Post{}).
			StandardResponses(),
	))
	
	// GET /api/v1/posts/values - 특정 필드만 조회
	postsGroup.GET("/posts/values", docs.NewHandlerWithDoc(
		handlers.PostValuesHandler,
		docs.Doc("게시물 필드 조회", "Post.objects.values('title', 'slug', 'created_at') 스타일").
			WithTags("posts", "django-orm").
			WithResponse(200, "성공", []map[string]interface{}{}).
			StandardResponses(),
	))
	
	// GET /api/v1/posts/author/:author_id - 작성자별 게시물 조회
	postsGroup.GET("/posts/author/:author_id", docs.NewHandlerWithDoc(
		handlers.PostsByAuthorHandler,
		docs.Doc("작성자별 게시물 조회", "Post.objects.filter(author_id=author_id, published=True) 스타일").
			WithTags("posts", "django-orm").
			WithPathParam("author_id", "작성자 ID").
			WithResponse(200, "성공", []models.Post{}).
			StandardResponses(),
	))
	
	// === 마이그레이션 관리 API ===
	
	// POST /api/v1/migrations/makemigrations - 마이그레이션 생성
	router.POST("/api/v1/migrations/makemigrations", docs.NewHandlerWithDoc(
		makeMigrationsHandler,
		docs.Doc("마이그레이션 생성", "Django의 makemigrations 명령어와 동일한 기능").
			WithTags("migrations", "django-admin").
			WithBodyParam("migration", "마이그레이션 정보", map[string]interface{}{
				"name": "add_user_profile",
				"app":  "default",
			}).
			WithResponse(200, "성공", map[string]interface{}{
				"message":   "Migration created successfully",
				"file_name": "0003_20250926_add_user_profile.py",
			}).
			StandardResponses(),
	))
	
	// POST /api/v1/migrations/migrate - 마이그레이션 적용
	router.POST("/api/v1/migrations/migrate", docs.NewHandlerWithDoc(
		migrateHandler,
		docs.Doc("마이그레이션 적용", "Django의 migrate 명령어와 동일한 기능").
			WithTags("migrations", "django-admin").
			WithResponse(200, "성공", map[string]interface{}{
				"message":          "Migrations applied successfully",
				"applied_count":    2,
				"applied_migrations": []string{"0001_initial", "0002_add_fields"},
			}).
			StandardResponses(),
	))
	
	// GET /api/v1/migrations/showmigrations - 마이그레이션 상태 조회
	router.GET("/api/v1/migrations/showmigrations", docs.NewHandlerWithDoc(
		showMigrationsHandler,
		docs.Doc("마이그레이션 상태 조회", "Django의 showmigrations 명령어와 동일한 기능").
			WithTags("migrations", "django-admin").
			WithResponse(200, "성공", map[string]interface{}{
				"migrations": []map[string]interface{}{
					{"name": "0001_initial", "applied": true, "applied_at": "2025-09-26T02:30:00Z"},
					{"name": "0002_add_fields", "applied": false, "applied_at": nil},
				},
			}).
			StandardResponses(),
	))

	// 문서화된 라우트들을 앱에 적용
	router.ApplyToApp(app)
	
	// 헬스체크 엔드포인트
	app.GET("/health", healthCheckHandler)
	
	// 기존 웹 라우트들 (문서화 없이)
	app.GET("/", homeHandler)
	app.GET("/about", aboutHandler)
	app.POST("/contact", contactHandler)
}

// 핸들러 함수들
func homeHandler(ctx *core.Context) {
	data := map[string]interface{}{
		"title":   "Welcome to DjanGo",
		"message": "A powerful Go web framework inspired by Django",
		"users":   []string{"Alice", "Bob", "Charlie"},
	}
	ctx.HTML(200, "home.html", data)
}

func aboutHandler(ctx *core.Context) {
	ctx.HTML(200, "about.html", map[string]interface{}{
		"title": "About DjanGo",
	})
}

func contactHandler(ctx *core.Context) {
	var contact struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Message string `json:"message"`
	}

	if err := ctx.BindJSON(&contact); err != nil {
		ctx.JSON(400, map[string]string{"error": "Invalid JSON"})
		return
	}

	// 여기서 실제로는 데이터베이스에 저장하거나 이메일을 보낼 수 있습니다
	log.Printf("Contact form submitted: %+v", contact)

	ctx.JSON(200, map[string]string{
		"status": "success",
		"message": "Contact form submitted successfully",
	})
}

// 사용자 관련 핸들러들
func getUsersHandler(ctx *core.Context) {
	users, err := models.GetAllUsers()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch users"})
		return
	}
	ctx.JSON(200, users)
}

func createUserHandler(ctx *core.Context) {
	var user models.User
	if err := ctx.BindJSON(&user); err != nil {
		ctx.JSON(400, map[string]string{"error": "Invalid JSON"})
		return
	}

	if err := models.UserManager.Create(&user); err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to create user"})
		return
	}

	ctx.JSON(201, user)
}

func getUserHandler(ctx *core.Context) {
	id := ctx.Param("id")
	user, err := models.GetUserByID(id)
	if err != nil {
		ctx.JSON(404, map[string]string{"error": "User not found"})
		return
	}
	ctx.JSON(200, user)
}

func updateUserHandler(ctx *core.Context) {
	id := ctx.Param("id")
	var user models.User
	if err := ctx.BindJSON(&user); err != nil {
		ctx.JSON(400, map[string]string{"error": "Invalid JSON"})
		return
	}

	user.ID = id
	// TODO: Django 스타일 업데이트 구현 필요
	// 임시로 간단한 업데이트 처리
	_, err := models.DB.Exec("UPDATE users SET username = $1, email = $2 WHERE id = $3", 
		user.Username, user.Email, id)
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to update user"})
		return
	}

	ctx.JSON(200, user)
}

func deleteUserHandler(ctx *core.Context) {
	id := ctx.Param("id")
	if err := models.DeleteUser(id); err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to delete user"})
		return
	}
	ctx.JSON(200, map[string]string{"status": "User deleted successfully"})
}

// healthCheckHandler 는 헬스체크를 처리합니다
func healthCheckHandler(ctx *core.Context) {
	status := map[string]interface{}{
		"status":    "OK",
		"timestamp": time.Now().UTC(),
		"service":   "DjanGo Framework",
		"version":   "1.0.0",
	}
	
	// 데이터베이스 연결 확인
	if models.DB != nil {
		if err := models.DB.Ping(); err != nil {
			status["database"] = "ERROR: " + err.Error()
			ctx.JSON(503, status)
			return
		}
		status["database"] = "OK"
	}
	
	ctx.JSON(200, status)
}

// === 마이그레이션 핸들러들 ===

// makeMigrationsHandler는 Django의 makemigrations 명령어를 처리합니다
func makeMigrationsHandler(ctx *core.Context) {
	var request struct {
		Name string `json:"name"`
		App  string `json:"app"`
	}
	
	// 기본값 설정
	request.App = "default"
	
	// JSON 바인딩 (선택사항)
	ctx.BindJSON(&request)
	
	// 마이그레이션 매니저 생성
	migrationsDir := filepath.Join("migrations")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to create migrations directory"})
		return
	}
	
	manager := migrations.NewMigrationManager(models.DB, migrationsDir)
	
	// 마이그레이션 생성
	var err error
	var fileName string
	
	if request.Name != "" {
		// 커스텀 마이그레이션 생성
		operations := []migrations.Operation{
			&migrations.RawSQL{
				SQL:        "SELECT 1; -- Add your SQL here",
				ReverseSQL: "SELECT 1; -- Add reverse SQL here",
			},
		}
		err = manager.CreateMigrationFile(request.Name, operations)
		if err == nil {
			// 생성된 파일명 추정
			migrationFiles, _ := manager.GetMigrationFiles()
			if len(migrationFiles) > 0 {
				fileName = migrationFiles[len(migrationFiles)-1] + ".py"
			}
		}
	} else {
		// 자동 마이그레이션 생성
		err = manager.MakeMigrations(request.App)
		if err == nil {
			// 생성된 파일명 추정
			migrationFiles, _ := manager.GetMigrationFiles()
			if len(migrationFiles) > 0 {
				fileName = migrationFiles[len(migrationFiles)-1] + ".py"
			}
		}
	}
	
	if err != nil {
		ctx.JSON(500, map[string]string{"error": err.Error()})
		return
	}
	
	ctx.JSON(200, map[string]interface{}{
		"message":   "Migration created successfully",
		"file_name": fileName,
		"app":       request.App,
	})
}

// migrateHandler는 Django의 migrate 명령어를 처리합니다
func migrateHandler(ctx *core.Context) {
	migrationsDir := filepath.Join("migrations")
	manager := migrations.NewMigrationManager(models.DB, migrationsDir)
	
	// 적용 전 미적용 마이그레이션 조회
	unappliedBefore, err := manager.GetUnappliedMigrations()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to get migration status: " + err.Error()})
		return
	}
	
	// 마이그레이션 적용
	err = manager.Migrate()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": err.Error()})
		return
	}
	
	// 적용 후 미적용 마이그레이션 조회
	unappliedAfter, err := manager.GetUnappliedMigrations()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to get final migration status: " + err.Error()})
		return
	}
	
	appliedCount := len(unappliedBefore) - len(unappliedAfter)
	appliedMigrations := make([]string, appliedCount)
	for i := 0; i < appliedCount; i++ {
		appliedMigrations[i] = unappliedBefore[i]
	}
	
	ctx.JSON(200, map[string]interface{}{
		"message":            "Migrations applied successfully",
		"applied_count":      appliedCount,
		"applied_migrations": appliedMigrations,
	})
}

// showMigrationsHandler는 Django의 showmigrations 명령어를 처리합니다
func showMigrationsHandler(ctx *core.Context) {
	migrationsDir := filepath.Join("migrations")
	manager := migrations.NewMigrationManager(models.DB, migrationsDir)
	
	// 모든 마이그레이션 파일 조회
	migrationFiles, err := manager.GetMigrationFiles()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to get migration files: " + err.Error()})
		return
	}
	
	// 적용된 마이그레이션 조회
	appliedMigrations, err := manager.GetAppliedMigrations()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to get applied migrations: " + err.Error()})
		return
	}
	
	// 적용된 마이그레이션을 맵으로 변환
	appliedMap := make(map[string]bool)
	for _, applied := range appliedMigrations {
		appliedMap[applied] = true
	}
	
	// 마이그레이션 상태 정보 생성
	var migrations []map[string]interface{}
	for _, migration := range migrationFiles {
		migrationInfo := map[string]interface{}{
			"name":    migration,
			"applied": appliedMap[migration],
		}
		
		if appliedMap[migration] {
			// 적용 시점 조회 (실제로는 DB에서 조회해야 함)
			migrationInfo["applied_at"] = time.Now().Format(time.RFC3339)
		} else {
			migrationInfo["applied_at"] = nil
		}
		
		migrations = append(migrations, migrationInfo)
	}
	
	ctx.JSON(200, map[string]interface{}{
		"app":        "default",
		"migrations": migrations,
		"total":      len(migrationFiles),
		"applied":    len(appliedMigrations),
		"pending":    len(migrationFiles) - len(appliedMigrations),
	})
}