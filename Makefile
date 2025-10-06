# DjanGo Framework Makefile

# 변수 설정
APP_NAME = django-go
DOCKER_IMAGE = $(APP_NAME):latest
DOCKER_COMPOSE_FILE = docker-compose.yml

# 기본 목표
.PHONY: help
help: ## 도움말 표시
	@echo "DjanGo Framework - 사용 가능한 명령어:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'
	@echo ""

# 개발 환경
.PHONY: dev
dev: ## 개발 모드로 애플리케이션 실행
	cd app && go run main.go

.PHONY: build
build: ## Go 애플리케이션 빌드
	cd app && go build -o ../bin/$(APP_NAME) .

.PHONY: test
test: ## 테스트 실행
	cd app && go test -v ./...

.PHONY: test-coverage
test-coverage: ## 테스트 커버리지 확인
	cd app && go test -v -coverprofile=coverage.out ./...
	cd app && go tool cover -html=coverage.out -o coverage.html

.PHONY: fmt
fmt: ## Go 코드 포맷팅
	cd app && go fmt ./...

.PHONY: vet
vet: ## Go vet 실행
	cd app && go vet ./...

.PHONY: mod-tidy
mod-tidy: ## Go 모듈 정리
	cd app && go mod tidy

.PHONY: deps
deps: ## 의존성 설치
	cd app && go mod download

# 문서 생성
.PHONY: docs
docs: ## API 문서 생성 (JSON, HTML)
	cd app && go run cmd/docgen/main.go -output=../docs/swagger.json
	@echo ""
	@echo "📚 생성된 문서:"
	@echo "   JSON: docs/swagger.json"
	@echo "   HTML: docs/swagger.html"
	@echo ""

.PHONY: docs-serve
docs-serve: ## API 문서 서버 실행 (포트 3000)
	cd app && go run cmd/docgen/main.go -serve -port=3000

.PHONY: docs-yaml
docs-yaml: ## API 문서를 YAML 형식으로 생성
	cd app && go run cmd/docgen/main.go -output=../docs/swagger.yaml -format=yaml

.PHONY: docs-clean
docs-clean: ## 생성된 문서 파일 삭제
	rm -rf docs/swagger.*
	@echo "📚 문서 파일이 삭제되었습니다."

# Docker 관련
.PHONY: docker-build
docker-build: ## Docker 이미지 빌드
	docker build -t $(DOCKER_IMAGE) .

.PHONY: docker-run
docker-run: ## Docker 컨테이너 실행
	docker run -p 8000:8000 --env-file app/.env $(DOCKER_IMAGE)

.PHONY: docker-push
docker-push: docker-build ## Docker 이미지를 레지스트리에 푸시
	docker push $(DOCKER_IMAGE)

# Docker Compose 관련
.PHONY: up
up: ## Docker Compose로 모든 서비스 시작
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

.PHONY: up-build
up-build: ## Docker Compose로 빌드 후 모든 서비스 시작
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d --build

.PHONY: down
down: ## Docker Compose 서비스 중지 및 제거
	docker-compose -f $(DOCKER_COMPOSE_FILE) down

.PHONY: down-volumes
down-volumes: ## Docker Compose 서비스 중지 및 볼륨까지 제거
	docker-compose -f $(DOCKER_COMPOSE_FILE) down -v

.PHONY: logs
logs: ## Docker Compose 로그 확인
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

.PHONY: ps
ps: ## Docker Compose 서비스 상태 확인
	docker-compose -f $(DOCKER_COMPOSE_FILE) ps

.PHONY: restart
restart: ## Docker Compose 서비스 재시작
	docker-compose -f $(DOCKER_COMPOSE_FILE) restart

# 데이터베이스 관련
.PHONY: db-up
db-up: ## 데이터베이스만 시작
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d postgres redis

.PHONY: db-migrate
db-migrate: ## 데이터베이스 마이그레이션 실행
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec django-go ./main migrate

.PHONY: db-seed
db-seed: ## 테스트 데이터 삽입
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U django_user -d django_go -f /docker-entrypoint-initdb.d/init.sql

.PHONY: db-shell
db-shell: ## 데이터베이스 쉘 접속
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres psql -U django_user -d django_go

.PHONY: db-backup
db-backup: ## 데이터베이스 백업
	docker-compose -f $(DOCKER_COMPOSE_FILE) exec postgres pg_dump -U django_user django_go > backup_$(shell date +%Y%m%d_%H%M%S).sql

# 개발 도구
.PHONY: install-tools
install-tools: ## 개발 도구 설치
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest

.PHONY: lint
lint: ## 코드 린팅
	cd app && golangci-lint run

.PHONY: swagger
swagger: ## Swagger 문서 생성
	cd app && swag init

# 정리
.PHONY: clean
clean: ## 빌드 아티팩트 정리
	rm -rf bin/
	rm -rf app/coverage.out
	rm -rf app/coverage.html
	docker system prune -f

.PHONY: clean-all
clean-all: clean ## 모든 Docker 리소스 정리
	docker-compose -f $(DOCKER_COMPOSE_FILE) down -v --rmi all
	docker system prune -a -f

# 배포
.PHONY: deploy-prod
deploy-prod: ## 프로덕션 배포
	@echo "프로덕션 배포를 시작합니다..."
	docker-compose -f docker-compose.prod.yml up -d --build
	@echo "배포가 완료되었습니다!"

.PHONY: deploy-staging
deploy-staging: ## 스테이징 배포
	@echo "스테이징 배포를 시작합니다..."
	docker-compose -f docker-compose.staging.yml up -d --build
	@echo "스테이징 배포가 완료되었습니다!"

# 모니터링
.PHONY: health-check
health-check: ## 헬스체크
	@echo "헬스체크를 수행합니다..."
	@curl -f http://localhost:8000/health || echo "서비스가 응답하지 않습니다!"

.PHONY: benchmark
benchmark: ## 성능 벤치마크
	cd app && go test -bench=. -benchmem ./...

# 보안
.PHONY: security-scan
security-scan: ## 보안 스캔
	docker run --rm -v $(PWD):/src securecodewarrior/docker-security-scanning /src

# 빠른 시작 명령어
.PHONY: quick-start
quick-start: deps build up ## 빠른 시작 (의존성 설치 + 빌드 + 실행)
	@echo ""
	@echo "🚀 DjanGo Framework가 성공적으로 시작되었습니다!"
	@echo ""
	@echo "📱 웹 브라우저에서 http://localhost:8000 을 방문하세요"
	@echo "🔗 API 문서: http://localhost:8000/api/v1"
	@echo "📊 데이터베이스: PostgreSQL (localhost:5432)"
	@echo "💾 캐시: Redis (localhost:6379)"
	@echo ""
	@echo "🛠  유용한 명령어:"
	@echo "   make logs     - 로그 확인"
	@echo "   make ps       - 서비스 상태 확인"
	@echo "   make down     - 서비스 중지"
	@echo ""

# 개발 환경 설정
.PHONY: setup-dev
setup-dev: install-tools deps ## 개발 환경 설정
	@echo "개발 환경 설정이 완료되었습니다!"
	@echo "다음 명령어로 개발을 시작하세요: make dev"