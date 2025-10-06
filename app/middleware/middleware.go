package middleware

import (
	"djanGo/core"
	"fmt"
	"log"
	"runtime/debug"
	"time"
)

// Logger는 로깅 미들웨어를 반환합니다
func Logger() core.MiddlewareFunc {
	return func(ctx *core.Context) bool {
		start := time.Now()
		
		// 요청 처리 후 로그 출력을 위해 defer 사용
		defer func() {
			duration := time.Since(start)
			log.Printf("[%s] %s %s - %v",
				ctx.Request.Method,
				ctx.Request.URL.Path,
				ctx.Request.RemoteAddr,
				duration,
			)
		}()
		
		return true // 다음 미들웨어/핸들러로 진행
	}
}

// CORS는 CORS 헤더를 설정하는 미들웨어를 반환합니다
func CORS() core.MiddlewareFunc {
	return func(ctx *core.Context) bool {
		ctx.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		ctx.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		// OPTIONS 요청에 대해서는 즉시 200 응답
		if ctx.Request.Method == "OPTIONS" {
			ctx.Writer.WriteHeader(200)
			return false // 처리 중단
		}
		
		return true
	}
}

// Recovery는 패닉 복구 미들웨어를 반환합니다
func Recovery() core.MiddlewareFunc {
	return func(ctx *core.Context) bool {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v\n%s", err, debug.Stack())
				ctx.JSON(500, map[string]string{
					"error": "Internal Server Error",
				})
			}
		}()
		
		return true
	}
}

// Auth는 JWT 인증 미들웨어를 반환합니다
func Auth(secretKey string) core.MiddlewareFunc {
	return func(ctx *core.Context) bool {
		authHeader := ctx.Request.Header.Get("Authorization")
		if authHeader == "" {
			ctx.JSON(401, map[string]string{
				"error": "Authorization header required",
			})
			return false
		}
		
		// Bearer 토큰 추출
		token := ""
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		}
		
		if token == "" {
			ctx.JSON(401, map[string]string{
				"error": "Bearer token required",
			})
			return false
		}
		
		// 여기서 실제 JWT 토큰 검증을 수행합니다
		// 간단한 예시로 "valid-token"만 허용
		if token != "valid-token" {
			ctx.JSON(401, map[string]string{
				"error": "Invalid token",
			})
			return false
		}
		
		// 사용자 정보를 컨텍스트에 저장
		ctx.Set("user", map[string]interface{}{
			"id":   "123",
			"name": "John Doe",
		})
		
		return true
	}
}

// RateLimit는 속도 제한 미들웨어를 반환합니다 (간단한 구현)
func RateLimit(requestsPerMinute int) core.MiddlewareFunc {
	// 실제로는 Redis나 메모리 저장소를 사용해야 합니다
	requestCounts := make(map[string]int)
	
	return func(ctx *core.Context) bool {
		clientIP := ctx.Request.RemoteAddr
		
		// 현재 분 기준으로 요청 수 확인
		currentMinute := time.Now().Minute()
		key := fmt.Sprintf("%s:%d", clientIP, currentMinute)
		
		if count, exists := requestCounts[key]; exists {
			if count >= requestsPerMinute {
				ctx.JSON(429, map[string]string{
					"error": "Rate limit exceeded",
				})
				return false
			}
			requestCounts[key] = count + 1
		} else {
			requestCounts[key] = 1
		}
		
		return true
	}
}

// RequestID는 요청에 고유 ID를 부여하는 미들웨어를 반환합니다
func RequestID() core.MiddlewareFunc {
	return func(ctx *core.Context) bool {
		requestID := fmt.Sprintf("%d", time.Now().UnixNano())
		ctx.Set("request_id", requestID)
		ctx.Writer.Header().Set("X-Request-ID", requestID)
		return true
	}
}