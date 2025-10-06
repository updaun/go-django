package orm

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Model은 ORM 모델의 기본 인터페이스입니다
type Model interface {
	TableName() string
	GetID() interface{}
	SetID(interface{})
}

// BaseModel은 모든 모델의 기본 구조체입니다
type BaseModel struct {
	ID        string    `json:"id" db:"id" orm:"primary_key"`
	CreatedAt time.Time `json:"created_at" db:"created_at" orm:"auto_now_add"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at" orm:"auto_now"`
}

// GetID는 모델의 ID를 반환합니다
func (m *BaseModel) GetID() interface{} {
	return m.ID
}

// SetID는 모델의 ID를 설정합니다
func (m *BaseModel) SetID(id interface{}) {
	if idStr, ok := id.(string); ok {
		m.ID = idStr
	}
}

// QuerySet은 Django 스타일의 쿼리셋입니다
type QuerySet struct {
	db         *sql.DB
	tableName  string
	modelType  reflect.Type
	conditions []string
	args       []interface{}
	orderBy    []string
	limitNum   int
	offsetNum  int
	selectCols []string
	joins      []string
}

// Manager는 Django 스타일의 매니저입니다
type Manager struct {
	db        *sql.DB
	tableName string
	modelType reflect.Type
}

// NewManager는 새로운 매니저를 생성합니다
func NewManager(db *sql.DB, model Model) *Manager {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	
	return &Manager{
		db:        db,
		tableName: model.TableName(),
		modelType: modelType,
	}
}

// All은 모든 레코드를 반환하는 QuerySet을 생성합니다
func (m *Manager) All() *QuerySet {
	return &QuerySet{
		db:        m.db,
		tableName: m.tableName,
		modelType: m.modelType,
	}
}

// Filter는 조건을 추가하는 QuerySet을 생성합니다
func (m *Manager) Filter(conditions ...interface{}) *QuerySet {
	qs := m.All()
	return qs.Filter(conditions...)
}

// Get은 단일 레코드를 가져옵니다
func (m *Manager) Get(conditions ...interface{}) (interface{}, error) {
	qs := m.Filter(conditions...)
	return qs.First()
}

// Create는 새로운 레코드를 생성합니다
func (m *Manager) Create(model Model) error {
	return m.createRecord(model)
}

// QuerySet 메서드들

// Filter는 WHERE 조건을 추가합니다
func (qs *QuerySet) Filter(conditions ...interface{}) *QuerySet {
	newQS := qs.clone()
	
	for i := 0; i < len(conditions); i += 2 {
		if i+1 < len(conditions) {
			field := conditions[i].(string)
			value := conditions[i+1]
			
			// Django 스타일 필드 룩업 처리
			parts := strings.Split(field, "__")
			fieldName := parts[0]
			lookup := "exact"
			
			if len(parts) > 1 {
				lookup = parts[1]
			}
			
			condition, arg := qs.buildCondition(fieldName, lookup, value)
			newQS.conditions = append(newQS.conditions, condition)
			newQS.args = append(newQS.args, arg)
		}
	}
	
	return newQS
}

// Exclude는 NOT 조건을 추가합니다
func (qs *QuerySet) Exclude(conditions ...interface{}) *QuerySet {
	newQS := qs.clone()
	
	for i := 0; i < len(conditions); i += 2 {
		if i+1 < len(conditions) {
			field := conditions[i].(string)
			value := conditions[i+1]
			
			parts := strings.Split(field, "__")
			fieldName := parts[0]
			lookup := "exact"
			
			if len(parts) > 1 {
				lookup = parts[1]
			}
			
			condition, arg := qs.buildCondition(fieldName, lookup, value)
			newQS.conditions = append(newQS.conditions, "NOT ("+condition+")")
			newQS.args = append(newQS.args, arg)
		}
	}
	
	return newQS
}

// OrderBy는 정렬 조건을 추가합니다
func (qs *QuerySet) OrderBy(fields ...string) *QuerySet {
	newQS := qs.clone()
	newQS.orderBy = append(newQS.orderBy, fields...)
	return newQS
}

// Limit은 결과 수를 제한합니다
func (qs *QuerySet) Limit(limit int) *QuerySet {
	newQS := qs.clone()
	newQS.limitNum = limit
	return newQS
}

// Offset은 시작 위치를 설정합니다
func (qs *QuerySet) Offset(offset int) *QuerySet {
	newQS := qs.clone()
	newQS.offsetNum = offset
	return newQS
}

// Select는 특정 컬럼만 선택합니다
func (qs *QuerySet) Select(cols ...string) *QuerySet {
	newQS := qs.clone()
	newQS.selectCols = cols
	return newQS
}

// Count는 레코드 수를 반환합니다
func (qs *QuerySet) Count() (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", qs.tableName)
	
	if len(qs.conditions) > 0 {
		query += " WHERE " + strings.Join(qs.conditions, " AND ")
	}
	
	var count int
	err := qs.db.QueryRow(query, qs.args...).Scan(&count)
	return count, err
}

// Exists는 레코드가 존재하는지 확인합니다
func (qs *QuerySet) Exists() (bool, error) {
	count, err := qs.Count()
	return count > 0, err
}

// First는 첫 번째 레코드를 반환합니다
func (qs *QuerySet) First() (interface{}, error) {
	newQS := qs.Limit(1)
	results, err := newQS.execute()
	if err != nil {
		return nil, err
	}
	
	if len(results) == 0 {
		return nil, fmt.Errorf("no records found")
	}
	
	return results[0], nil
}

// Last는 마지막 레코드를 반환합니다
func (qs *QuerySet) Last() (interface{}, error) {
	// ID 기준으로 내림차순 정렬 후 첫 번째 가져오기
	newQS := qs.OrderBy("-id").Limit(1)
	return newQS.First()
}

// Values는 딕셔너리 형태로 결과를 반환합니다
func (qs *QuerySet) Values(fields ...string) ([]map[string]interface{}, error) {
	if len(fields) > 0 {
		qs = qs.Select(fields...)
	}
	
	query := qs.buildQuery()
	rows, err := qs.db.Query(query, qs.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	
	var results []map[string]interface{}
	
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}
		
		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = values[i]
		}
		
		results = append(results, row)
	}
	
	return results, nil
}

// Execute는 쿼리를 실행하고 결과를 반환합니다
func (qs *QuerySet) Execute() ([]interface{}, error) {
	return qs.execute()
}

// 내부 메서드들

func (qs *QuerySet) clone() *QuerySet {
	newQS := &QuerySet{
		db:         qs.db,
		tableName:  qs.tableName,
		modelType:  qs.modelType,
		conditions: make([]string, len(qs.conditions)),
		args:       make([]interface{}, len(qs.args)),
		orderBy:    make([]string, len(qs.orderBy)),
		limitNum:   qs.limitNum,
		offsetNum:  qs.offsetNum,
		selectCols: make([]string, len(qs.selectCols)),
		joins:      make([]string, len(qs.joins)),
	}
	
	copy(newQS.conditions, qs.conditions)
	copy(newQS.args, qs.args)
	copy(newQS.orderBy, qs.orderBy)
	copy(newQS.selectCols, qs.selectCols)
	copy(newQS.joins, qs.joins)
	
	return newQS
}

func (qs *QuerySet) buildCondition(field, lookup string, value interface{}) (string, interface{}) {
	switch lookup {
	case "exact":
		return fmt.Sprintf("%s = ?", field), value
	case "iexact":
		return fmt.Sprintf("LOWER(%s) = LOWER(?)", field), value
	case "contains":
		return fmt.Sprintf("%s LIKE ?", field), fmt.Sprintf("%%%v%%", value)
	case "icontains":
		return fmt.Sprintf("LOWER(%s) LIKE LOWER(?)", field), fmt.Sprintf("%%%v%%", value)
	case "startswith":
		return fmt.Sprintf("%s LIKE ?", field), fmt.Sprintf("%v%%", value)
	case "endswith":
		return fmt.Sprintf("%s LIKE ?", field), fmt.Sprintf("%%%v", value)
	case "gt":
		return fmt.Sprintf("%s > ?", field), value
	case "gte":
		return fmt.Sprintf("%s >= ?", field), value
	case "lt":
		return fmt.Sprintf("%s < ?", field), value
	case "lte":
		return fmt.Sprintf("%s <= ?", field), value
	case "in":
		if slice, ok := value.([]interface{}); ok {
			placeholders := strings.Repeat("?,", len(slice))
			placeholders = placeholders[:len(placeholders)-1] // 마지막 쉼표 제거
			return fmt.Sprintf("%s IN (%s)", field, placeholders), slice
		}
		return fmt.Sprintf("%s IN (?)", field), value
	case "isnull":
		if value.(bool) {
			return fmt.Sprintf("%s IS NULL", field), nil
		}
		return fmt.Sprintf("%s IS NOT NULL", field), nil
	default:
		return fmt.Sprintf("%s = ?", field), value
	}
}

func (qs *QuerySet) buildQuery() string {
	var query strings.Builder
	
	// SELECT 절
	query.WriteString("SELECT ")
	if len(qs.selectCols) > 0 {
		query.WriteString(strings.Join(qs.selectCols, ", "))
	} else {
		query.WriteString("*")
	}
	
	// FROM 절
	query.WriteString(fmt.Sprintf(" FROM %s", qs.tableName))
	
	// JOIN 절
	if len(qs.joins) > 0 {
		query.WriteString(" " + strings.Join(qs.joins, " "))
	}
	
	// WHERE 절
	if len(qs.conditions) > 0 {
		query.WriteString(" WHERE " + strings.Join(qs.conditions, " AND "))
	}
	
	// ORDER BY 절
	if len(qs.orderBy) > 0 {
		orderClauses := make([]string, len(qs.orderBy))
		for i, field := range qs.orderBy {
			if strings.HasPrefix(field, "-") {
				orderClauses[i] = fmt.Sprintf("%s DESC", field[1:])
			} else {
				orderClauses[i] = fmt.Sprintf("%s ASC", field)
			}
		}
		query.WriteString(" ORDER BY " + strings.Join(orderClauses, ", "))
	}
	
	// LIMIT 절
	if qs.limitNum > 0 {
		query.WriteString(fmt.Sprintf(" LIMIT %d", qs.limitNum))
	}
	
	// OFFSET 절
	if qs.offsetNum > 0 {
		query.WriteString(fmt.Sprintf(" OFFSET %d", qs.offsetNum))
	}
	
	return query.String()
}

func (qs *QuerySet) execute() ([]interface{}, error) {
	query := qs.buildQuery()
	rows, err := qs.db.Query(query, qs.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var results []interface{}
	
	for rows.Next() {
		// 새 모델 인스턴스 생성
		modelPtr := reflect.New(qs.modelType)
		model := modelPtr.Interface()
		
		// 필드들을 스캔할 수 있도록 준비
		fields := qs.getStructFields(modelPtr.Elem())
		
		if err := rows.Scan(fields...); err != nil {
			return nil, err
		}
		
		results = append(results, model)
	}
	
	return results, nil
}

func (qs *QuerySet) getStructFields(v reflect.Value) []interface{} {
	var fields []interface{}
	
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.CanSet() {
			fields = append(fields, field.Addr().Interface())
		}
	}
	
	return fields
}

func (m *Manager) createRecord(model Model) error {
	v := reflect.ValueOf(model).Elem()
	t := v.Type()
	
	var columns []string
	var placeholders []string
	var values []interface{}
	
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)
		
		dbTag := fieldType.Tag.Get("db")
		ormTag := fieldType.Tag.Get("orm")
		
		if dbTag == "" || strings.Contains(ormTag, "primary_key") {
			continue // ID는 자동 생성되므로 스킵
		}
		
		if strings.Contains(ormTag, "auto_now") || strings.Contains(ormTag, "auto_now_add") {
			// 자동으로 현재 시간 설정
			if fieldType.Type == reflect.TypeOf(time.Time{}) {
				field.Set(reflect.ValueOf(time.Now()))
			}
		}
		
		columns = append(columns, dbTag)
		placeholders = append(placeholders, "?")
		values = append(values, field.Interface())
	}
	
	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		m.tableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)
	
	_, err := m.db.Exec(query, values...)
	return err
}