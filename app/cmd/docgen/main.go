package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"djanGo/docs"
	"djanGo/models"
)

func main() {
	var (
		outputFile = flag.String("output", "docs/swagger.json", "Output file for generated documentation")
		format     = flag.String("format", "json", "Output format (json, yaml)")
		serve      = flag.Bool("serve", false, "Serve documentation on localhost:3000")
		port       = flag.String("port", "3000", "Port to serve documentation")
	)
	flag.Parse()

	// 문서 생성기 초기화
	docGen := docs.NewDocGenerator()
	docGen.SetInfo(docs.SwaggerInfo{
		Title:       "DjanGo Framework API",
		Description: "Django의 강력함과 Go 언어의 성능을 결합한 웹 프레임워크 API\n\n## 특징\n\n- 고성능 Go 백엔드\n- Django 스타일 ORM\n- 자동 API 문서 생성\n- JWT 인증\n- 미들웨어 시스템\n- RESTful API 지원",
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
				Description: "사용자 관리 API - 사용자 생성, 조회, 수정, 삭제 기능을 제공합니다",
			},
			{
				Name:        "auth",
				Description: "인증 관련 API - JWT 토큰 기반 인증 시스템",
			},
			{
				Name:        "health",
				Description: "시스템 헬스체크 API - 서비스 상태 모니터링",
			},
		},
	})

	// 모델 등록
	registerModels(docGen)

	// API 엔드포인트 등록
	registerAPIEndpoints(docGen)

	if *serve {
		serveDocumentation(docGen, *port)
		return
	}

	// 문서 생성 및 저장
	generateDocumentation(docGen, *outputFile, *format)
}

func registerModels(docGen *docs.DocGenerator) {
	// 사용자 모델
	docGen.AddModel("User", models.User{})
	
	// 요청/응답 모델들
	docGen.AddModel("CreateUserRequest", struct {
		Username string `json:"username" example:"john_doe"`
		Email    string `json:"email" example:"john@example.com"`
		Password string `json:"password" example:"secure_password"`
	}{})
	
	docGen.AddModel("UpdateUserRequest", struct {
		Username string `json:"username,omitempty" example:"john_updated"`
		Email    string `json:"email,omitempty" example:"john.new@example.com"`
		IsActive *bool  `json:"is_active,omitempty" example:"true"`
	}{})
	
	docGen.AddModel("ErrorResponse", struct {
		Error   string `json:"error" example:"Invalid request"`
		Code    int    `json:"code,omitempty" example:"400"`
		Details string `json:"details,omitempty" example:"Validation failed"`
	}{})
	
	docGen.AddModel("SuccessResponse", struct {
		Status  string `json:"status" example:"success"`
		Message string `json:"message" example:"Operation completed successfully"`
	}{})
	
	docGen.AddModel("HealthResponse", struct {
		Status    string      `json:"status" example:"OK"`
		Timestamp string      `json:"timestamp" example:"2024-01-15T10:30:00Z"`
		Service   string      `json:"service" example:"DjanGo Framework"`
		Version   string      `json:"version" example:"1.0.0"`
		Database  string      `json:"database,omitempty" example:"OK"`
	}{})

	docGen.AddModel("ContactRequest", struct {
		Name    string `json:"name" example:"John Doe"`
		Email   string `json:"email" example:"john@example.com"`
		Message string `json:"message" example:"Hello, I have a question..."`
	}{})
}

func registerAPIEndpoints(docGen *docs.DocGenerator) {
	// 사용자 관리 API
	registerUserEndpoints(docGen)
	
	// 헬스체크 API
	registerHealthEndpoints(docGen)
	
	// 기타 API
	registerMiscEndpoints(docGen)
}

func registerUserEndpoints(docGen *docs.DocGenerator) {
	// GET /api/v1/users
	route := docGen.AddRoute("GET", "/api/v1/users", "모든 사용자 조회", "등록된 모든 사용자의 목록을 반환합니다. 페이지네이션을 지원합니다.", []string{"users"})
	route.Parameters = []docs.Parameter{
		{
			Name:        "page",
			In:          "query",
			Type:        "integer",
			Description: "페이지 번호 (기본값: 1)",
			Required:    false,
			Example:     1,
		},
		{
			Name:        "limit",
			In:          "query",
			Type:        "integer",
			Description: "페이지당 항목 수 (기본값: 10, 최대: 100)",
			Required:    false,
			Example:     10,
		},
	}
	route.Responses = map[string]*docs.Response{
		"200": {
			Description: "성공적으로 사용자 목록을 반환",
			Schema: &docs.Schema{
				Type: "array",
				Items: &docs.Schema{
					Ref: "#/definitions/User",
				},
			},
		},
		"400": {Description: "잘못된 요청"},
		"500": {Description: "서버 내부 오류"},
	}

	// POST /api/v1/users
	route = docGen.AddRoute("POST", "/api/v1/users", "새 사용자 생성", "새로운 사용자를 생성합니다. 사용자명과 이메일은 고유해야 합니다.", []string{"users"})
	route.Parameters = []docs.Parameter{
		{
			Name:        "user",
			In:          "body",
			Description: "생성할 사용자 정보",
			Required:    true,
			Schema: &docs.Schema{
				Ref: "#/definitions/CreateUserRequest",
			},
		},
	}
	route.Responses = map[string]*docs.Response{
		"201": {
			Description: "사용자가 성공적으로 생성됨",
			Schema:      &docs.Schema{Ref: "#/definitions/User"},
		},
		"400": {Description: "잘못된 요청 또는 유효성 검사 실패"},
		"409": {Description: "사용자명 또는 이메일이 이미 존재"},
		"500": {Description: "서버 내부 오류"},
	}

	// GET /api/v1/users/{id}
	route = docGen.AddRoute("GET", "/api/v1/users/{id}", "사용자 조회", "ID로 특정 사용자의 상세 정보를 조회합니다.", []string{"users"})
	route.Parameters = []docs.Parameter{
		{
			Name:        "id",
			In:          "path",
			Type:        "string",
			Description: "사용자 ID (UUID 형식)",
			Required:    true,
			Example:     "550e8400-e29b-41d4-a716-446655440000",
		},
	}
	route.Responses = map[string]*docs.Response{
		"200": {
			Description: "사용자 정보 반환",
			Schema:      &docs.Schema{Ref: "#/definitions/User"},
		},
		"404": {Description: "사용자를 찾을 수 없음"},
		"500": {Description: "서버 내부 오류"},
	}

	// PUT /api/v1/users/{id}
	route = docGen.AddRoute("PUT", "/api/v1/users/{id}", "사용자 정보 수정", "특정 사용자의 정보를 수정합니다. 부분 업데이트를 지원합니다.", []string{"users"})
	route.Parameters = []docs.Parameter{
		{
			Name:        "id",
			In:          "path",
			Type:        "string",
			Description: "사용자 ID (UUID 형식)",
			Required:    true,
			Example:     "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			Name:        "user",
			In:          "body",
			Description: "수정할 사용자 정보",
			Required:    true,
			Schema: &docs.Schema{
				Ref: "#/definitions/UpdateUserRequest",
			},
		},
	}
	route.Responses = map[string]*docs.Response{
		"200": {
			Description: "사용자 정보가 성공적으로 수정됨",
			Schema:      &docs.Schema{Ref: "#/definitions/User"},
		},
		"400": {Description: "잘못된 요청"},
		"404": {Description: "사용자를 찾을 수 없음"},
		"409": {Description: "사용자명 또는 이메일이 이미 존재"},
		"500": {Description: "서버 내부 오류"},
	}

	// DELETE /api/v1/users/{id}
	route = docGen.AddRoute("DELETE", "/api/v1/users/{id}", "사용자 삭제", "특정 사용자를 시스템에서 완전히 삭제합니다.", []string{"users"})
	route.Parameters = []docs.Parameter{
		{
			Name:        "id",
			In:          "path",
			Type:        "string",
			Description: "삭제할 사용자 ID (UUID 형식)",
			Required:    true,
			Example:     "550e8400-e29b-41d4-a716-446655440000",
		},
	}
	route.Responses = map[string]*docs.Response{
		"200": {
			Description: "사용자가 성공적으로 삭제됨",
			Schema:      &docs.Schema{Ref: "#/definitions/SuccessResponse"},
		},
		"404": {Description: "사용자를 찾을 수 없음"},
		"500": {Description: "서버 내부 오류"},
	}
}

func registerHealthEndpoints(docGen *docs.DocGenerator) {
	// GET /health
	route := docGen.AddRoute("GET", "/health", "헬스체크", "서비스의 상태를 확인합니다. 데이터베이스 연결 상태도 포함됩니다.", []string{"health"})
	route.Responses = map[string]*docs.Response{
		"200": {
			Description: "서비스가 정상 상태",
			Schema:      &docs.Schema{Ref: "#/definitions/HealthResponse"},
		},
		"503": {
			Description: "서비스에 문제가 있음 (예: 데이터베이스 연결 실패)",
			Schema:      &docs.Schema{Ref: "#/definitions/HealthResponse"},
		},
	}
}

func registerMiscEndpoints(docGen *docs.DocGenerator) {
	// POST /contact
	route := docGen.AddRoute("POST", "/contact", "연락처 양식 제출", "웹사이트 연락처 양식을 통해 메시지를 보냅니다.", []string{"contact"})
	route.Parameters = []docs.Parameter{
		{
			Name:        "contact",
			In:          "body",
			Description: "연락처 정보",
			Required:    true,
			Schema: &docs.Schema{
				Ref: "#/definitions/ContactRequest",
			},
		},
	}
	route.Responses = map[string]*docs.Response{
		"200": {
			Description: "메시지가 성공적으로 전송됨",
			Schema:      &docs.Schema{Ref: "#/definitions/SuccessResponse"},
		},
		"400": {Description: "잘못된 요청"},
		"500": {Description: "서버 내부 오류"},
	}
}

func generateDocumentation(docGen *docs.DocGenerator, outputFile, format string) {
	// 출력 디렉토리 생성
	dir := filepath.Dir(outputFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// JSON 생성
	jsonData, err := docGen.GenerateJSON()
	if err != nil {
		log.Fatalf("Failed to generate documentation: %v", err)
	}

	switch format {
	case "json":
		if err := ioutil.WriteFile(outputFile, jsonData, 0644); err != nil {
			log.Fatalf("Failed to write documentation file: %v", err)
		}
		fmt.Printf("✅ API documentation generated: %s\n", outputFile)

	case "yaml":
		// JSON을 YAML로 변환 (간단한 구현)
		yamlFile := strings.Replace(outputFile, ".json", ".yaml", 1)
		if err := ioutil.WriteFile(yamlFile, jsonData, 0644); err != nil {
			log.Fatalf("Failed to write YAML documentation file: %v", err)
		}
		fmt.Printf("✅ API documentation generated: %s\n", yamlFile)

	default:
		log.Fatalf("Unsupported format: %s", format)
	}

	// HTML 문서도 생성
	htmlFile := strings.Replace(outputFile, filepath.Ext(outputFile), ".html", 1)
	generateHTMLDoc(jsonData, htmlFile)
	fmt.Printf("✅ HTML documentation generated: %s\n", htmlFile)
}

func generateHTMLDoc(jsonData []byte, htmlFile string) {
	// 간단한 Swagger UI HTML 생성
	var spec map[string]interface{}
	if err := json.Unmarshal(jsonData, &spec); err != nil {
		log.Printf("Failed to parse JSON for HTML generation: %v", err)
		return
	}

	html := `<!DOCTYPE html>
<html lang="ko">
<head>
    <meta charset="UTF-8">
    <title>DjanGo API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui.css" />
    <style>
        html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
        *, *:before, *:after { box-sizing: inherit; }
        body { margin:0; background: #fafafa; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-bundle.js"></script>
    <script>
        const spec = ` + string(jsonData) + `;
        SwaggerUIBundle({
            spec: spec,
            dom_id: '#swagger-ui',
            deepLinking: true,
            presets: [
                SwaggerUIBundle.presets.apis,
                SwaggerUIBundle.presets.standalone
            ],
            layout: "StandaloneLayout"
        });
    </script>
</body>
</html>`

	if err := ioutil.WriteFile(htmlFile, []byte(html), 0644); err != nil {
		log.Printf("Failed to write HTML documentation: %v", err)
	}
}

func serveDocumentation(docGen *docs.DocGenerator, port string) {
	fmt.Printf("🚀 Serving API documentation on http://localhost:%s\n", port)
	
	http.HandleFunc("/", docGen.ServeSwaggerUI())
	http.HandleFunc("/swagger.json", docGen.ServeSwaggerJSON())
	
	log.Fatal(http.ListenAndServe(":"+port, nil))
}