package docs

import (
	"fmt"
	"reflect"
	"strings"

	"djanGo/core"
)

// APIDoc 는 API 문서화를 위한 어노테이션 구조체입니다
type APIDoc struct {
	Summary     string
	Description string
	Tags        []string
	Parameters  []ParamDoc
	Responses   map[int]ResponseDoc
	Security    []string
	Deprecated  bool
}

// ParamDoc 는 파라미터 문서화 정보입니다
type ParamDoc struct {
	Name        string
	In          string // "query", "path", "body", "header"
	Type        string
	Description string
	Required    bool
	Example     interface{}
}

// ResponseDoc 는 응답 문서화 정보입니다
type ResponseDoc struct {
	Description string
	Model       interface{}
	Example     interface{}
}

// HandlerWithDoc 는 문서화된 핸들러를 나타냅니다
type HandlerWithDoc struct {
	Handler core.HandlerFunc
	Doc     APIDoc
}

// NewHandlerWithDoc 는 문서화된 핸들러를 생성합니다
func NewHandlerWithDoc(handler core.HandlerFunc, doc APIDoc) HandlerWithDoc {
	return HandlerWithDoc{
		Handler: handler,
		Doc:     doc,
	}
}

// DocumentedRouter 는 문서화를 지원하는 라우터입니다
type DocumentedRouter struct {
	docGen *DocGenerator
	routes map[string]map[string]HandlerWithDoc // path -> method -> handler
}

// NewDocumentedRouter 는 새로운 문서화된 라우터를 생성합니다
func NewDocumentedRouter(docGen *DocGenerator) *DocumentedRouter {
	return &DocumentedRouter{
		docGen: docGen,
		routes: make(map[string]map[string]HandlerWithDoc),
	}
}

// RegisterRoute 는 문서화된 라우트를 등록합니다
func (dr *DocumentedRouter) RegisterRoute(method, path string, handlerDoc HandlerWithDoc) {
	if dr.routes[path] == nil {
		dr.routes[path] = make(map[string]HandlerWithDoc)
	}
	
	dr.routes[path][strings.ToUpper(method)] = handlerDoc
	
	// DocGenerator에 라우트 정보 추가
	route := dr.docGen.AddRoute(method, path, handlerDoc.Doc.Summary, handlerDoc.Doc.Description, handlerDoc.Doc.Tags)
	
	// 파라미터 추가
	for _, param := range handlerDoc.Doc.Parameters {
		parameter := Parameter{
			Name:        param.Name,
			In:          param.In,
			Description: param.Description,
			Required:    param.Required,
			Type:        param.Type,
			Example:     param.Example,
		}
		route.Parameters = append(route.Parameters, parameter)
	}
	
	// 응답 추가
	for code, resp := range handlerDoc.Doc.Responses {
		response := &Response{
			Description: resp.Description,
		}
		
		if resp.Model != nil {
			// 모델 스키마 생성
			modelName := reflect.TypeOf(resp.Model).Name()
			dr.docGen.AddModel(modelName, resp.Model)
			response.Schema = &Schema{
				Ref: fmt.Sprintf("#/definitions/%s", modelName),
			}
		}
		
		if resp.Example != nil {
			response.Examples = map[string]interface{}{
				"application/json": resp.Example,
			}
		}
		
		route.Responses[fmt.Sprintf("%d", code)] = response
	}
}

// GET 는 GET 메서드로 문서화된 라우트를 등록합니다
func (dr *DocumentedRouter) GET(path string, handlerDoc HandlerWithDoc) {
	dr.RegisterRoute("GET", path, handlerDoc)
}

// POST 는 POST 메서드로 문서화된 라우트를 등록합니다
func (dr *DocumentedRouter) POST(path string, handlerDoc HandlerWithDoc) {
	dr.RegisterRoute("POST", path, handlerDoc)
}

// PUT 는 PUT 메서드로 문서화된 라우트를 등록합니다
func (dr *DocumentedRouter) PUT(path string, handlerDoc HandlerWithDoc) {
	dr.RegisterRoute("PUT", path, handlerDoc)
}

// DELETE 는 DELETE 메서드로 문서화된 라우트를 등록합니다
func (dr *DocumentedRouter) DELETE(path string, handlerDoc HandlerWithDoc) {
	dr.RegisterRoute("DELETE", path, handlerDoc)
}

// ApplyToApp 는 등록된 라우트들을 DjanGo 앱에 적용합니다
func (dr *DocumentedRouter) ApplyToApp(app *core.DjanGo) {
	for path, methods := range dr.routes {
		for method, handlerDoc := range methods {
			switch strings.ToUpper(method) {
			case "GET":
				app.GET(path, handlerDoc.Handler)
			case "POST":
				app.POST(path, handlerDoc.Handler)
			case "PUT":
				app.PUT(path, handlerDoc.Handler)
			case "DELETE":
				app.DELETE(path, handlerDoc.Handler)
			}
		}
	}
}

// 편의 함수들

// Doc 는 문서화 정보를 생성하는 편의 함수입니다
func Doc(summary, description string) APIDoc {
	return APIDoc{
		Summary:     summary,
		Description: description,
		Tags:        make([]string, 0),
		Parameters:  make([]ParamDoc, 0),
		Responses:   make(map[int]ResponseDoc),
		Security:    make([]string, 0),
	}
}

// WithTags 는 태그를 추가합니다
func (doc APIDoc) WithTags(tags ...string) APIDoc {
	doc.Tags = append(doc.Tags, tags...)
	return doc
}

// WithParam 은 파라미터를 추가합니다
func (doc APIDoc) WithParam(name, in, paramType, description string, required bool) APIDoc {
	doc.Parameters = append(doc.Parameters, ParamDoc{
		Name:        name,
		In:          in,
		Type:        paramType,
		Description: description,
		Required:    required,
	})
	return doc
}

// WithPathParam 은 경로 파라미터를 추가합니다
func (doc APIDoc) WithPathParam(name, description string) APIDoc {
	return doc.WithParam(name, "path", "string", description, true)
}

// WithQueryParam 은 쿼리 파라미터를 추가합니다
func (doc APIDoc) WithQueryParam(name, paramType, description string, required bool) APIDoc {
	return doc.WithParam(name, "query", paramType, description, required)
}

// WithBodyParam 은 바디 파라미터를 추가합니다
func (doc APIDoc) WithBodyParam(name, description string, model interface{}) APIDoc {
	doc.Parameters = append(doc.Parameters, ParamDoc{
		Name:        name,
		In:          "body",
		Type:        "object",
		Description: description,
		Required:    true,
	})
	return doc
}

// WithResponse 는 응답을 추가합니다
func (doc APIDoc) WithResponse(code int, description string, model interface{}) APIDoc {
	doc.Responses[code] = ResponseDoc{
		Description: description,
		Model:       model,
	}
	return doc
}

// WithResponseExample 는 응답 예시를 추가합니다
func (doc APIDoc) WithResponseExample(code int, description string, example interface{}) APIDoc {
	doc.Responses[code] = ResponseDoc{
		Description: description,
		Example:     example,
	}
	return doc
}

// WithSecurity 는 보안 요구사항을 추가합니다
func (doc APIDoc) WithSecurity(security ...string) APIDoc {
	doc.Security = append(doc.Security, security...)
	return doc
}

// AsDeprecated 는 API를 deprecated로 표시합니다
func (doc APIDoc) AsDeprecated() APIDoc {
	doc.Deprecated = true
	return doc
}

// StandardResponses 는 표준 응답들을 추가합니다
func (doc APIDoc) StandardResponses() APIDoc {
	return doc.
		WithResponseExample(400, "Bad Request", map[string]string{"error": "Invalid request"}).
		WithResponseExample(401, "Unauthorized", map[string]string{"error": "Authentication required"}).
		WithResponseExample(403, "Forbidden", map[string]string{"error": "Access denied"}).
		WithResponseExample(404, "Not Found", map[string]string{"error": "Resource not found"}).
		WithResponseExample(500, "Internal Server Error", map[string]string{"error": "Internal server error"})
}

// APIGroup 는 API 그룹을 나타냅니다
type APIGroup struct {
	router *DocumentedRouter
	prefix string
	tags   []string
}

// NewAPIGroup 는 새로운 API 그룹을 생성합니다
func NewAPIGroup(router *DocumentedRouter, prefix string, tags ...string) *APIGroup {
	return &APIGroup{
		router: router,
		prefix: prefix,
		tags:   tags,
	}
}

// GET 는 그룹 내 GET 라우트를 등록합니다
func (g *APIGroup) GET(path string, handlerDoc HandlerWithDoc) {
	fullPath := g.prefix + path
	if len(g.tags) > 0 {
		handlerDoc.Doc.Tags = append(g.tags, handlerDoc.Doc.Tags...)
	}
	g.router.GET(fullPath, handlerDoc)
}

// POST 는 그룹 내 POST 라우트를 등록합니다
func (g *APIGroup) POST(path string, handlerDoc HandlerWithDoc) {
	fullPath := g.prefix + path
	if len(g.tags) > 0 {
		handlerDoc.Doc.Tags = append(g.tags, handlerDoc.Doc.Tags...)
	}
	g.router.POST(fullPath, handlerDoc)
}

// PUT 는 그룹 내 PUT 라우트를 등록합니다
func (g *APIGroup) PUT(path string, handlerDoc HandlerWithDoc) {
	fullPath := g.prefix + path
	if len(g.tags) > 0 {
		handlerDoc.Doc.Tags = append(g.tags, handlerDoc.Doc.Tags...)
	}
	g.router.PUT(fullPath, handlerDoc)
}

// DELETE 는 그룹 내 DELETE 라우트를 등록합니다
func (g *APIGroup) DELETE(path string, handlerDoc HandlerWithDoc) {
	fullPath := g.prefix + path
	if len(g.tags) > 0 {
		handlerDoc.Doc.Tags = append(g.tags, handlerDoc.Doc.Tags...)
	}
	g.router.DELETE(fullPath, handlerDoc)
}