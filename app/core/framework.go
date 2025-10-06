package core

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strings"
)

// DjanGo는 메인 프레임워크 구조체입니다
type DjanGo struct {
	router      *Router
	middlewares []MiddlewareFunc
	templates   *template.Template
}

// Context는 HTTP 요청/응답 컨텍스트를 담습니다
type Context struct {
	Request  *http.Request
	Writer   http.ResponseWriter
	Params   map[string]string
	data     map[string]interface{}
}

// MiddlewareFunc는 미들웨어 함수 타입입니다
type MiddlewareFunc func(*Context) bool

// HandlerFunc는 핸들러 함수 타입입니다
type HandlerFunc func(*Context)

// Route는 라우트 정보를 담습니다
type Route struct {
	Method  string
	Pattern string
	Handler HandlerFunc
	Regex   *regexp.Regexp
	Params  []string
}

// Router는 라우팅 관리자입니다
type Router struct {
	routes []Route
	groups map[string]*RouterGroup
}

// RouterGroup은 라우트 그룹입니다
type RouterGroup struct {
	prefix string
	router *Router
}

// NewDjanGo는 새로운 DjanGo 인스턴스를 생성합니다
func NewDjanGo() *DjanGo {
	return &DjanGo{
		router:      NewRouter(),
		middlewares: make([]MiddlewareFunc, 0),
	}
}

// NewRouter는 새로운 라우터를 생성합니다
func NewRouter() *Router {
	return &Router{
		routes: make([]Route, 0),
		groups: make(map[string]*RouterGroup),
	}
}

// NewContext는 새로운 컨텍스트를 생성합니다
func NewContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Request: r,
		Writer:  w,
		Params:  make(map[string]string),
		data:    make(map[string]interface{}),
	}
}

// Use는 미들웨어를 등록합니다
func (d *DjanGo) Use(middleware MiddlewareFunc) {
	d.middlewares = append(d.middlewares, middleware)
}

// GET은 GET 메서드 라우트를 등록합니다
func (d *DjanGo) GET(pattern string, handler HandlerFunc) {
	d.router.addRoute("GET", pattern, handler)
}

// POST는 POST 메서드 라우트를 등록합니다
func (d *DjanGo) POST(pattern string, handler HandlerFunc) {
	d.router.addRoute("POST", pattern, handler)
}

// PUT은 PUT 메서드 라우트를 등록합니다
func (d *DjanGo) PUT(pattern string, handler HandlerFunc) {
	d.router.addRoute("PUT", pattern, handler)
}

// DELETE는 DELETE 메서드 라우트를 등록합니다
func (d *DjanGo) DELETE(pattern string, handler HandlerFunc) {
	d.router.addRoute("DELETE", pattern, handler)
}

// Group은 라우트 그룹을 생성합니다
func (d *DjanGo) Group(prefix string) *RouterGroup {
	group := &RouterGroup{
		prefix: prefix,
		router: d.router,
	}
	d.router.groups[prefix] = group
	return group
}

// Static은 정적 파일을 서빙합니다
func (d *DjanGo) Static(prefix, root string) {
	fileServer := http.StripPrefix(prefix, http.FileServer(http.Dir(root)))
	d.GET(prefix+"*filepath", func(ctx *Context) {
		fileServer.ServeHTTP(ctx.Writer, ctx.Request)
	})
}

// LoadTemplates는 템플릿을 로드합니다
func (d *DjanGo) LoadTemplates(pattern string) error {
	tmpl, err := template.ParseGlob(pattern)
	if err != nil {
		return err
	}
	d.templates = tmpl
	return nil
}

// ServeHTTP는 http.Handler 인터페이스를 구현합니다
func (d *DjanGo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := NewContext(w, r)

	// 미들웨어 실행
	for _, middleware := range d.middlewares {
		if !middleware(ctx) {
			return // 미들웨어에서 false를 반환하면 처리 중단
		}
	}

	// 라우트 매칭 및 핸들러 실행
	d.router.handle(ctx)
}

// RouterGroup 메서드들
func (rg *RouterGroup) GET(pattern string, handler HandlerFunc) {
	rg.router.addRoute("GET", rg.prefix+pattern, handler)
}

func (rg *RouterGroup) POST(pattern string, handler HandlerFunc) {
	rg.router.addRoute("POST", rg.prefix+pattern, handler)
}

func (rg *RouterGroup) PUT(pattern string, handler HandlerFunc) {
	rg.router.addRoute("PUT", rg.prefix+pattern, handler)
}

func (rg *RouterGroup) DELETE(pattern string, handler HandlerFunc) {
	rg.router.addRoute("DELETE", rg.prefix+pattern, handler)
}

// addRoute는 라우트를 추가합니다
func (r *Router) addRoute(method, pattern string, handler HandlerFunc) {
	// 패턴을 정규표현식으로 변환
	regex, params := patternToRegex(pattern)
	
	route := Route{
		Method:  method,
		Pattern: pattern,
		Handler: handler,
		Regex:   regex,
		Params:  params,
	}
	
	r.routes = append(r.routes, route)
}

// handle은 요청을 처리합니다
func (r *Router) handle(ctx *Context) {
	for _, route := range r.routes {
		if route.Method == ctx.Request.Method {
			if matches := route.Regex.FindStringSubmatch(ctx.Request.URL.Path); matches != nil {
				// 파라미터 추출
				for i, param := range route.Params {
					if i+1 < len(matches) {
						ctx.Params[param] = matches[i+1]
					}
				}
				
				route.Handler(ctx)
				return
			}
		}
	}
	
	// 404 Not Found
	ctx.JSON(404, map[string]string{"error": "Not Found"})
}

// patternToRegex는 패턴을 정규표현식으로 변환합니다
func patternToRegex(pattern string) (*regexp.Regexp, []string) {
	var params []string
	
	// :param 형태의 파라미터를 정규표현식으로 변환
	paramRegex := regexp.MustCompile(`:(\w+)`)
	regexPattern := paramRegex.ReplaceAllStringFunc(pattern, func(match string) string {
		param := strings.TrimPrefix(match, ":")
		params = append(params, param)
		return `([^/]+)`
	})
	
	// *filepath 형태의 파라미터 처리
	regexPattern = strings.ReplaceAll(regexPattern, "*filepath", "(.*)")
	
	// 시작과 끝 앵커 추가
	regexPattern = "^" + regexPattern + "$"
	
	regex := regexp.MustCompile(regexPattern)
	return regex, params
}

// Context 메서드들

// JSON은 JSON 응답을 보냅니다
func (c *Context) JSON(status int, data interface{}) {
	c.Writer.Header().Set("Content-Type", "application/json")
	c.Writer.WriteHeader(status)
	json.NewEncoder(c.Writer).Encode(data)
}

// HTML은 HTML 템플릿을 렌더링합니다
func (c *Context) HTML(status int, templateName string, data interface{}) {
	c.Writer.Header().Set("Content-Type", "text/html")
	c.Writer.WriteHeader(status)
	
	// 간단한 HTML 응답 생성
	html := `<!DOCTYPE html>
<html lang="ko">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>DjanGo Framework</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; }
        .container { background: rgba(255,255,255,0.1); padding: 20px; border-radius: 10px; backdrop-filter: blur(10px); }
        h1 { color: #fff; margin-bottom: 20px; }
        .feature { background: rgba(255,255,255,0.1); padding: 10px; margin: 10px 0; border-radius: 5px; }
        pre { background: rgba(0,0,0,0.3); padding: 15px; border-radius: 5px; overflow-x: auto; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 DjanGo Framework</h1>
        <p>Django의 강력함과 Go 언어의 성능을 결합한 현대적인 웹 프레임워크입니다!</p>
        
        <div class="feature">
            <h3>⚡ 주요 특징</h3>
            <ul>
                <li>고성능 Go 언어 기반</li>
                <li>유연한 라우팅 시스템</li>
                <li>강력한 미들웨어 지원</li>
                <li>PostgreSQL/MySQL ORM</li>
                <li>RESTful API 지원</li>
            </ul>
        </div>
        
        <div class="feature">
            <h3>🔗 API 엔드포인트</h3>
            <ul>
                <li>GET /api/v1/users - 모든 사용자 조회</li>
                <li>POST /api/v1/users - 새 사용자 생성</li>
                <li>GET /api/v1/users/:id - 특정 사용자 조회</li>
            </ul>
        </div>`

	if data != nil {
		html += fmt.Sprintf(`
        <div class="feature">
            <h3>📊 데이터</h3>
            <pre>%+v</pre>
        </div>`, data)
	}

	html += `
    </div>
</body>
</html>`

	fmt.Fprint(c.Writer, html)
}

// String은 문자열 응답을 보냅니다
func (c *Context) String(status int, text string) {
	c.Writer.Header().Set("Content-Type", "text/plain")
	c.Writer.WriteHeader(status)
	fmt.Fprint(c.Writer, text)
}

// BindJSON은 요청 본문을 JSON으로 파싱합니다
func (c *Context) BindJSON(obj interface{}) error {
	return json.NewDecoder(c.Request.Body).Decode(obj)
}

// Param은 URL 파라미터를 가져옵니다
func (c *Context) Param(key string) string {
	return c.Params[key]
}

// Query는 쿼리 파라미터를 가져옵니다
func (c *Context) Query(key string) string {
	return c.Request.URL.Query().Get(key)
}

// Set은 컨텍스트 데이터를 설정합니다
func (c *Context) Set(key string, value interface{}) {
	c.data[key] = value
}

// Get은 컨텍스트 데이터를 가져옵니다
func (c *Context) Get(key string) (interface{}, bool) {
	value, exists := c.data[key]
	return value, exists
}