# 🚀 DjanGo Framework

**Django의 강력함과 Go 언어의 성능을 결합한 현대적인 웹 프레임워크**

[![Go Version](https://badgen.net/badge/Go/1.21+/blue)](https://golang.org)
[![License](https://badgen.net/badge/license/MIT/blue)](LICENSE)
[![Docker](https://badgen.net/badge/docker/supported/blue)](https://docker.com)

## 📋 목차

- [소개](#소개)
- [주요 특징](#주요-특징)
- [빠른 시작](#빠른-시작)
- [프로젝트 구조](#프로젝트-구조)
- [API 문서](#api-문서)
- [설정](#설정)
- [개발](#개발)
- [배포](#배포)
- [기여하기](#기여하기)

## 🎯 소개

DjanGo는 웹 개발자들이 사랑하는 Django 프레임워크의 철학과 Go 언어의 뛰어난 성능을 결합한 웹 프레임워크입니다. 

### 왜 DjanGo인가?

- **🔥 고성능**: Go의 네이티브 성능과 동시성 지원
- **🛡️ 타입 안정성**: 컴파일 타임 오류 검출로 안정적인 애플리케이션
- **🚀 빠른 개발**: Django에서 영감을 받은 직관적인 API
- **🔌 확장성**: 유연한 미들웨어 시스템
- **📦 배포 편의성**: 단일 바이너리 배포와 Docker 지원

## ✨ 주요 특징

### 🎛️ 강력한 라우팅 시스템
```go
app.GET("/users/:id", getUserHandler)
app.POST("/users", createUserHandler)

// 라우트 그룹
api := app.Group("/api/v1")
api.GET("/posts", getPostsHandler)
```

### 🔧 유연한 미들웨어
```go
app.Use(middleware.Logger())
app.Use(middleware.CORS())
app.Use(middleware.Auth("secret-key"))
```

### 💾 ORM과 데이터베이스 지원
```go
// PostgreSQL, MySQL 지원
user := &models.User{
    Username: "john_doe",
    Email:    "john@example.com",
}
user.Create()
```

### 🎨 템플릿 엔진
```go
ctx.HTML(200, "home.html", data)
```

### 🔒 보안 기능
- JWT 인증
- CORS 지원
- 요청 속도 제한
- 입력 검증

## 🚀 빠른 시작

### 1. 요구사항
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL (또는 MySQL)

### 2. 프로젝트 클론 및 실행
```bash
# 저장소 클론
git clone https://github.com/yourusername/django-go.git
cd django-go

# 빠른 시작 (모든 서비스 실행)
make quick-start
```

### 3. 브라우저에서 확인
- **웹사이트**: http://localhost:8000
- **API**: http://localhost:8000/api/v1/users
- **데이터베이스**: PostgreSQL (localhost:5432)

## 📁 프로젝트 구조

```
djanGo/
├── app/                    # 애플리케이션 소스 코드
│   ├── core/              # 프레임워크 핵심 코드
│   │   └── framework.go   # 라우팅, 컨텍스트, 미들웨어
│   ├── middleware/        # 미들웨어 구현
│   │   └── middleware.go  # 로깅, CORS, 인증 등
│   ├── models/           # 데이터 모델 및 ORM
│   │   └── models.go     # 사용자 모델, DB 연결
│   ├── config/           # 설정 관리
│   │   └── config.go     # 환경 변수, 설정 로더
│   ├── static/           # 정적 파일 (CSS, JS, 이미지)
│   │   ├── css/
│   │   └── js/
│   ├── templates/        # HTML 템플릿
│   │   ├── home.html
│   │   └── about.html
│   ├── main.go          # 메인 애플리케이션
│   ├── go.mod           # Go 모듈 파일
│   └── .env             # 환경 변수
├── Dockerfile           # Docker 빌드 설정
├── docker-compose.yml   # 멀티 서비스 구성
├── nginx.conf          # Nginx 설정
├── init.sql            # 데이터베이스 초기화
├── Makefile            # 빌드 및 배포 스크립트
└── README.md           # 프로젝트 문서
```

## 📚 API 문서

### 사용자 관리 API

#### 모든 사용자 조회
```http
GET /api/v1/users
```

#### 새 사용자 생성
```http
POST /api/v1/users
Content-Type: application/json

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "secure_password"
}
```

#### 사용자 상세 조회
```http
GET /api/v1/users/{id}
```

#### 사용자 정보 수정
```http
PUT /api/v1/users/{id}
Content-Type: application/json

{
  "username": "john_updated",
  "email": "john.new@example.com"
}
```

#### 사용자 삭제
```http
DELETE /api/v1/users/{id}
```

### 응답 예시
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "john_doe",
  "email": "john@example.com",
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

## ⚙️ 설정

### 환경 변수 (.env)
```bash
# 데이터베이스 설정
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=django_go

# 서버 설정
SERVER_PORT=8000
SERVER_HOST=0.0.0.0

# JWT 설정
JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRY=24h
```

### 데이터베이스 지원
- **PostgreSQL** (기본값)
- **MySQL**

### 캐싱
- **Redis** (세션, 캐싱)

## 🛠️ 개발

### 개발 환경 설정
```bash
# 개발 도구 설치
make setup-dev

# 의존성 설치
make deps

# 개발 모드 실행
make dev
```

### 테스트
```bash
# 테스트 실행
make test

# 테스트 커버리지
make test-coverage
```

### 코드 품질
```bash
# 코드 포맷팅
make fmt

# 린팅
make lint

# 코드 검사
make vet
```

### Docker 개발
```bash
# Docker 이미지 빌드
make docker-build

# 모든 서비스 시작
make up

# 로그 확인
make logs

# 서비스 중지
make down
```

## 🚢 배포

### Docker Compose를 이용한 배포
```bash
# 프로덕션 배포
make deploy-prod

# 스테이징 배포
make deploy-staging
```

### 단일 바이너리 배포
```bash
# 빌드
make build

# 바이너리 실행
./bin/django-go
```

### 쿠버네티스 배포
```yaml
# deployment.yaml 예시
apiVersion: apps/v1
kind: Deployment
metadata:
  name: django-go
spec:
  replicas: 3
  selector:
    matchLabels:
      app: django-go
  template:
    metadata:
      labels:
        app: django-go
    spec:
      containers:
      - name: django-go
        image: django-go:latest
        ports:
        - containerPort: 8000
        env:
        - name: DB_HOST
          value: "postgres-service"
```

## 🔧 사용 가능한 명령어

| 명령어 | 설명 |
|--------|------|
| `make help` | 모든 사용 가능한 명령어 표시 |
| `make quick-start` | 빠른 시작 (의존성 + 빌드 + 실행) |
| `make dev` | 개발 모드로 실행 |
| `make build` | Go 애플리케이션 빌드 |
| `make test` | 테스트 실행 |
| `make up` | Docker Compose로 모든 서비스 시작 |
| `make down` | Docker Compose 서비스 중지 |
| `make logs` | 로그 확인 |
| `make db-shell` | 데이터베이스 쉘 접속 |
| `make clean` | 빌드 아티팩트 정리 |

## 🎯 성능

DjanGo 프레임워크는 Go의 뛰어난 성능을 활용하여 높은 처리량과 낮은 지연시간을 제공합니다.

### 벤치마크 결과
```bash
# 성능 테스트 실행
make benchmark

# 예상 결과
Requests per second: 50,000+
Average response time: <1ms
Memory usage: <10MB
```

## 🤝 기여하기

1. 저장소를 포크합니다
2. 피처 브랜치를 생성합니다 (`git checkout -b feature/amazing-feature`)
3. 변경사항을 커밋합니다 (`git commit -m 'Add amazing feature'`)
4. 브랜치에 푸시합니다 (`git push origin feature/amazing-feature`)
5. Pull Request를 생성합니다

### 개발 가이드라인
- Go 표준 코딩 스타일을 따릅니다
- 테스트 코드를 작성합니다
- 문서를 업데이트합니다
- 커밋 메시지는 명확하게 작성합니다

## 📄 라이선스

이 프로젝트는 MIT 라이선스 하에 있습니다. 자세한 내용은 [LICENSE](LICENSE) 파일을 참고하세요.

## 🙏 감사인사

- [Gin](https://github.com/gin-gonic/gin) - Go 웹 프레임워크 영감
- [Django](https://djangoproject.com) - 프레임워크 설계 철학
- [Gorilla Mux](https://github.com/gorilla/mux) - HTTP 라우터

## 📞 지원

- **문서**: [Wiki](https://github.com/yourusername/django-go/wiki)
- **이슈**: [GitHub Issues](https://github.com/yourusername/django-go/issues)
- **토론**: [Discussions](https://github.com/yourusername/django-go/discussions)

---

**DjanGo Framework로 더 빠르고 안전한 웹 애플리케이션을 만들어보세요! 🚀**