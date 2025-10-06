package docs

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"time"

	"djanGo/core"
)

// SwaggerInfo 는 Swagger 문서의 기본 정보를 담습니다
type SwaggerInfo struct {
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	Version        string            `json:"version"`
	Host           string            `json:"host"`
	BasePath       string            `json:"basePath"`
	Schemes        []string          `json:"schemes"`
	Contact        *ContactInfo      `json:"contact,omitempty"`
	License        *LicenseInfo      `json:"license,omitempty"`
	TermsOfService string            `json:"termsOfService,omitempty"`
	Tags           []TagInfo         `json:"tags,omitempty"`
	ExternalDocs   *ExternalDocsInfo `json:"externalDocs,omitempty"`
}

// ContactInfo 는 연락처 정보를 담습니다
type ContactInfo struct {
	Name  string `json:"name,omitempty"`
	URL   string `json:"url,omitempty"`
	Email string `json:"email,omitempty"`
}

// LicenseInfo 는 라이선스 정보를 담습니다
type LicenseInfo struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

// TagInfo 는 태그 정보를 담습니다
type TagInfo struct {
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	ExternalDocs *ExternalDocsInfo `json:"externalDocs,omitempty"`
}

// ExternalDocsInfo 는 외부 문서 정보를 담습니다
type ExternalDocsInfo struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

// SwaggerSpec 는 전체 Swagger 스펙을 담습니다
type SwaggerSpec struct {
	Swagger             string                       `json:"swagger"`
	Info                SwaggerInfo                  `json:"info"`
	Host                string                       `json:"host,omitempty"`
	BasePath            string                       `json:"basePath,omitempty"`
	Schemes             []string                     `json:"schemes,omitempty"`
	Consumes            []string                     `json:"consumes,omitempty"`
	Produces            []string                     `json:"produces,omitempty"`
	Paths               map[string]map[string]*Path  `json:"paths"`
	Definitions         map[string]*Definition       `json:"definitions,omitempty"`
	SecurityDefinitions map[string]*SecurityDefType  `json:"securityDefinitions,omitempty"`
	Security            []map[string][]string        `json:"security,omitempty"`
	Tags                []TagInfo                    `json:"tags,omitempty"`
	ExternalDocs        *ExternalDocsInfo            `json:"externalDocs,omitempty"`
}

// Path 는 API 경로 정보를 담습니다
type Path struct {
	Tags        []string              `json:"tags,omitempty"`
	Summary     string                `json:"summary,omitempty"`
	Description string                `json:"description,omitempty"`
	OperationID string                `json:"operationId,omitempty"`
	Consumes    []string              `json:"consumes,omitempty"`
	Produces    []string              `json:"produces,omitempty"`
	Parameters  []Parameter           `json:"parameters,omitempty"`
	Responses   map[string]*Response  `json:"responses"`
	Security    []map[string][]string `json:"security,omitempty"`
	Deprecated  bool                  `json:"deprecated,omitempty"`
}

// Parameter 는 API 파라미터 정보를 담습니다
type Parameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required,omitempty"`
	Type        string      `json:"type,omitempty"`
	Format      string      `json:"format,omitempty"`
	Items       *Items      `json:"items,omitempty"`
	Schema      *Schema     `json:"schema,omitempty"`
	Default     interface{} `json:"default,omitempty"`
	Example     interface{} `json:"example,omitempty"`
}

// Response 는 API 응답 정보를 담습니다
type Response struct {
	Description string             `json:"description"`
	Schema      *Schema            `json:"schema,omitempty"`
	Headers     map[string]*Header `json:"headers,omitempty"`
	Examples    map[string]interface{} `json:"examples,omitempty"`
}

// Schema 는 데이터 스키마를 담습니다
type Schema struct {
	Type                 string               `json:"type,omitempty"`
	Format               string               `json:"format,omitempty"`
	Title                string               `json:"title,omitempty"`
	Description          string               `json:"description,omitempty"`
	Default              interface{}          `json:"default,omitempty"`
	Example              interface{}          `json:"example,omitempty"`
	Required             []string             `json:"required,omitempty"`
	Properties           map[string]*Schema   `json:"properties,omitempty"`
	Items                *Schema              `json:"items,omitempty"`
	AdditionalProperties interface{}          `json:"additionalProperties,omitempty"`
	Ref                  string               `json:"$ref,omitempty"`
	AllOf                []Schema             `json:"allOf,omitempty"`
	OneOf                []Schema             `json:"oneOf,omitempty"`
	AnyOf                []Schema             `json:"anyOf,omitempty"`
	Enum                 []interface{}        `json:"enum,omitempty"`
}

// Items 는 배열 아이템 정보를 담습니다
type Items struct {
	Type   string `json:"type,omitempty"`
	Format string `json:"format,omitempty"`
	Items  *Items `json:"items,omitempty"`
	Ref    string `json:"$ref,omitempty"`
}

// Header 는 응답 헤더 정보를 담습니다
type Header struct {
	Type        string `json:"type,omitempty"`
	Format      string `json:"format,omitempty"`
	Description string `json:"description,omitempty"`
}

// Definition 는 모델 정의를 담습니다
type Definition struct {
	Type                 string             `json:"type,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	Description          string             `json:"description,omitempty"`
	Example              interface{}        `json:"example,omitempty"`
	AdditionalProperties interface{}        `json:"additionalProperties,omitempty"`
}

// SecurityDefType 는 보안 정의 타입을 담습니다
type SecurityDefType struct {
	Type             string            `json:"type"`
	Description      string            `json:"description,omitempty"`
	Name             string            `json:"name,omitempty"`
	In               string            `json:"in,omitempty"`
	Flow             string            `json:"flow,omitempty"`
	AuthorizationURL string            `json:"authorizationUrl,omitempty"`
	TokenURL         string            `json:"tokenUrl,omitempty"`
	Scopes           map[string]string `json:"scopes,omitempty"`
}

// DocGenerator 는 문서 생성기입니다
type DocGenerator struct {
	spec    *SwaggerSpec
	routes  []RouteInfo
	models  map[string]*Definition
}

// RouteInfo 는 라우트 정보를 담습니다
type RouteInfo struct {
	Method      string
	Path        string
	Handler     string
	Summary     string
	Description string
	Tags        []string
	Parameters  []Parameter
	Responses   map[string]*Response
}

// NewDocGenerator 는 새로운 문서 생성기를 생성합니다
func NewDocGenerator() *DocGenerator {
	return &DocGenerator{
		spec: &SwaggerSpec{
			Swagger:  "2.0",
			Paths:    make(map[string]map[string]*Path),
			Definitions: make(map[string]*Definition),
			SecurityDefinitions: map[string]*SecurityDefType{
				"Bearer": {
					Type:        "apiKey",
					Name:        "Authorization",
					In:          "header",
					Description: "JWT Authorization header using the Bearer scheme. Example: \"Authorization: Bearer {token}\"",
				},
			},
			Security: []map[string][]string{
				{"Bearer": {}},
			},
		},
		routes: make([]RouteInfo, 0),
		models: make(map[string]*Definition),
	}
}

// SetInfo 는 기본 정보를 설정합니다
func (dg *DocGenerator) SetInfo(info SwaggerInfo) {
	dg.spec.Info = info
	dg.spec.Host = info.Host
	dg.spec.BasePath = info.BasePath
	dg.spec.Schemes = info.Schemes
}

// AddRoute 는 라우트를 추가합니다
func (dg *DocGenerator) AddRoute(method, path, summary, description string, tags []string) *RouteInfo {
	route := RouteInfo{
		Method:      strings.ToUpper(method),
		Path:        path,
		Summary:     summary,
		Description: description,
		Tags:        tags,
		Parameters:  make([]Parameter, 0),
		Responses:   make(map[string]*Response),
	}
	
	dg.routes = append(dg.routes, route)
	return &dg.routes[len(dg.routes)-1]
}

// AddModel 은 모델 정의를 추가합니다
func (dg *DocGenerator) AddModel(name string, model interface{}) {
	definition := dg.reflectToDefinition(model)
	dg.models[name] = definition
	dg.spec.Definitions[name] = definition
}

// reflectToDefinition 은 리플렉션을 사용해서 구조체를 Definition으로 변환합니다
func (dg *DocGenerator) reflectToDefinition(model interface{}) *Definition {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	
	if t.Kind() != reflect.Struct {
		return &Definition{Type: "object"}
	}
	
	definition := &Definition{
		Type:       "object",
		Properties: make(map[string]*Schema),
		Required:   make([]string, 0),
	}
	
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		
		// JSON 태그 확인
		jsonTag := field.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}
		
		fieldName := field.Name
		if jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
		}
		
		schema := dg.fieldToSchema(field)
		definition.Properties[fieldName] = schema
		
		// required 체크
		if !strings.Contains(jsonTag, "omitempty") {
			definition.Required = append(definition.Required, fieldName)
		}
	}
	
	return definition
}

// fieldToSchema 는 필드를 스키마로 변환합니다
func (dg *DocGenerator) fieldToSchema(field reflect.StructField) *Schema {
	schema := &Schema{}
	
	switch field.Type.Kind() {
	case reflect.String:
		schema.Type = "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		schema.Type = "integer"
		if field.Type.Kind() == reflect.Int64 {
			schema.Format = "int64"
		} else {
			schema.Format = "int32"
		}
	case reflect.Float32, reflect.Float64:
		schema.Type = "number"
		if field.Type.Kind() == reflect.Float32 {
			schema.Format = "float"
		} else {
			schema.Format = "double"
		}
	case reflect.Bool:
		schema.Type = "boolean"
	case reflect.Slice, reflect.Array:
		schema.Type = "array"
		schema.Items = &Schema{Type: "string"} // 기본값
	case reflect.Struct:
		if field.Type == reflect.TypeOf(time.Time{}) {
			schema.Type = "string"
			schema.Format = "date-time"
		} else {
			schema.Type = "object"
		}
	case reflect.Ptr:
		return dg.fieldToSchema(reflect.StructField{
			Type: field.Type.Elem(),
			Tag:  field.Tag,
		})
	default:
		schema.Type = "object"
	}
	
	return schema
}

// Generate 는 최종 Swagger 스펙을 생성합니다
func (dg *DocGenerator) Generate() *SwaggerSpec {
	// 라우트들을 paths에 추가
	for _, route := range dg.routes {
		if dg.spec.Paths[route.Path] == nil {
			dg.spec.Paths[route.Path] = make(map[string]*Path)
		}
		
		path := &Path{
			Tags:        route.Tags,
			Summary:     route.Summary,
			Description: route.Description,
			Parameters:  route.Parameters,
			Responses:   route.Responses,
			Produces:    []string{"application/json"},
		}
		
		// 기본 응답 추가
		if len(path.Responses) == 0 {
			path.Responses = map[string]*Response{
				"200": {
					Description: "Success",
				},
				"400": {
					Description: "Bad Request",
				},
				"500": {
					Description: "Internal Server Error",
				},
			}
		}
		
		dg.spec.Paths[route.Path][strings.ToLower(route.Method)] = path
	}
	
	return dg.spec
}

// GenerateJSON 은 JSON 형태의 Swagger 스펙을 생성합니다
func (dg *DocGenerator) GenerateJSON() ([]byte, error) {
	spec := dg.Generate()
	return json.MarshalIndent(spec, "", "  ")
}

// ParseSourceCode 는 소스 코드를 파싱해서 주석으로부터 API 정보를 추출합니다
func (dg *DocGenerator) ParseSourceCode(filename string) error {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	
	// AST를 순회하면서 주석 분석
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Doc != nil {
				dg.parseHandlerComments(x.Name.Name, x.Doc.Text())
			}
		}
		return true
	})
	
	return nil
}

// parseHandlerComments 는 핸들러 함수의 주석을 파싱합니다
func (dg *DocGenerator) parseHandlerComments(funcName, comments string) {
	lines := strings.Split(comments, "\n")
	
	var (
		summary     string
		description string
		method      string
		path        string
		tags        []string
	)
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "@Summary") {
			summary = strings.TrimSpace(strings.TrimPrefix(line, "@Summary"))
		} else if strings.HasPrefix(line, "@Description") {
			description = strings.TrimSpace(strings.TrimPrefix(line, "@Description"))
		} else if strings.HasPrefix(line, "@Router") {
			// @Router /api/v1/users/{id} [get]
			re := regexp.MustCompile(`@Router\s+(.+?)\s+\[(.+?)\]`)
			matches := re.FindStringSubmatch(line)
			if len(matches) == 3 {
				path = matches[1]
				method = matches[2]
			}
		} else if strings.HasPrefix(line, "@Tags") {
			tagsStr := strings.TrimSpace(strings.TrimPrefix(line, "@Tags"))
			tags = strings.Split(tagsStr, ",")
			for i, tag := range tags {
				tags[i] = strings.TrimSpace(tag)
			}
		}
	}
	
	if method != "" && path != "" {
		dg.AddRoute(method, path, summary, description, tags)
	}
}

// ServeSwaggerUI 는 Swagger UI를 서빙합니다
func (dg *DocGenerator) ServeSwaggerUI() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>DjanGo API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui.css" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '/docs/swagger.json',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`
		
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}

// ServeSwaggerJSON 은 Swagger JSON을 서빙합니다
func (dg *DocGenerator) ServeSwaggerJSON() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		spec, err := dg.GenerateJSON()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Write(spec)
	}
}

// SetupDocsRoutes 는 문서 관련 라우트를 설정합니다
func SetupDocsRoutes(app *core.DjanGo, docGen *DocGenerator) {
	app.GET("/docs", func(ctx *core.Context) {
		handler := docGen.ServeSwaggerUI()
		handler(ctx.Writer, ctx.Request)
	})
	
	app.GET("/docs/swagger.json", func(ctx *core.Context) {
		handler := docGen.ServeSwaggerJSON()
		handler(ctx.Writer, ctx.Request)
	})
}