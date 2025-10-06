# 멀티 스테이지 빌드를 사용한 Go 애플리케이션 Dockerfile

# Stage 1: 빌드 스테이지
FROM golang:1.21-alpine AS builder

# 필요한 패키지 설치
RUN apk add --no-cache git ca-certificates tzdata

# 작업 디렉토리 설정
WORKDIR /app

# 전체 애플리케이션 코드 복사
COPY app/ ./

# Go 모듈 정리 및 의존성 다운로드
RUN go mod tidy
RUN go mod download

# 애플리케이션 빌드
# CGO_ENABLED=0: 정적 링킹을 위해 CGO 비활성화
# GOOS=linux: Linux용 바이너리 생성
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Stage 2: 실행 스테이지
FROM alpine:latest

# 보안 업데이트 및 필요한 패키지 설치
RUN apk --no-cache add ca-certificates tzdata

# 타임존 설정
ENV TZ=Asia/Seoul

# 비root 사용자 생성
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# 애플리케이션 디렉토리 생성
WORKDIR /app

# 빌드 스테이지에서 바이너리 복사
COPY --from=builder /app/main .

# 정적 파일과 템플릿 복사
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

# 마이그레이션 파일 복사
COPY --from=builder /app/migrations ./migrations

# 환경 설정 파일 복사 (선택적)
COPY --from=builder /app/.env .env

# 애플리케이션 파일 소유권 변경
RUN chown -R appuser:appgroup /app

# 비root 사용자로 전환
USER appuser

# 포트 노출
EXPOSE 8000

# 헬스체크 추가
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8000/ || exit 1

# 애플리케이션 실행
CMD ["./main"]