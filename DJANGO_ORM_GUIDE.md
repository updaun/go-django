# Django 스타일 ORM 사용법

DjanGo 프레임워크는 Django의 강력한 ORM을 Go 언어로 구현했습니다. Django 개발자들에게 친숙한 문법으로 데이터베이스 작업을 수행할 수 있습니다.

## 📋 목차

- [기본 사용법](#기본-사용법)
- [QuerySet API](#queryset-api)
- [필터링](#필터링)
- [정렬과 제한](#정렬과-제한)
- [집계 함수](#집계-함수)
- [실사용 예제](#실사용-예제)

## 🎯 기본 사용법

### 모델 정의

```go
type User struct {
    orm.BaseModel
    Username  string     `json:"username" db:"username" orm:"unique"`
    Email     string     `json:"email" db:"email" orm:"unique"`
    Password  string     `json:"-" db:"password"`
    FirstName string     `json:"first_name" db:"first_name"`
    LastName  string     `json:"last_name" db:"last_name"`
    IsActive  bool       `json:"is_active" db:"is_active" orm:"default:true"`
}

func (u User) TableName() string {
    return "users"
}
```

### 매니저 초기화

```go
// Django의 User.objects와 같은 역할
UserManager = orm.NewManager(db, &User{})
```

## 🔍 QuerySet API

### 모든 레코드 조회

```go
// Django: User.objects.all()
users, err := UserManager.All().Execute()
```

### 조건부 필터링

```go
// Django: User.objects.filter(is_active=True)
activeUsers, err := UserManager.Filter("is_active", true).Execute()

// Django: User.objects.filter(is_active=True, is_staff=True)
staffUsers, err := UserManager.
    Filter("is_active", true, "is_staff", true).
    Execute()
```

### 단일 레코드 조회

```go
// Django: User.objects.get(id=user_id)
user, err := UserManager.Get("id", userID)

// Django: User.objects.get(username="john_doe")
user, err := UserManager.Get("username", "john_doe")
```

## 🔎 필터링

### 기본 필터링

```go
// Django: User.objects.filter(username="john")
users, err := UserManager.Filter("username", "john").Execute()
```

### 룩업 타입

```go
// Django: User.objects.filter(username__icontains="john")
users, err := UserManager.Filter("username__icontains", "john").Execute()

// Django: User.objects.filter(username__startswith="j")
users, err := UserManager.Filter("username__startswith", "j").Execute()

// Django: User.objects.filter(created_at__gte=date)
users, err := UserManager.Filter("created_at__gte", someDate).Execute()

// Django: User.objects.filter(id__in=[1, 2, 3])
users, err := UserManager.Filter("id__in", []interface{}{id1, id2, id3}).Execute()
```

### 지원되는 룩업 타입

- `exact`: 정확히 일치 (기본값)
- `iexact`: 대소문자 무시하고 일치
- `contains`: 포함
- `icontains`: 대소문자 무시하고 포함
- `startswith`: ~로 시작
- `endswith`: ~로 끝남
- `gt`: 보다 큰
- `gte`: 보다 크거나 같은
- `lt`: 보다 작은
- `lte`: 보다 작거나 같은
- `in`: 리스트에 포함
- `isnull`: NULL 여부

### 제외 필터링

```go
// Django: User.objects.exclude(is_active=False)
users, err := UserManager.Exclude("is_active", false).Execute()
```

## 📊 정렬과 제한

### 정렬

```go
// Django: User.objects.order_by('created_at')
users, err := UserManager.All().OrderBy("created_at").Execute()

// Django: User.objects.order_by('-created_at')
users, err := UserManager.All().OrderBy("-created_at").Execute()

// Django: User.objects.order_by('username', '-created_at')
users, err := UserManager.All().OrderBy("username", "-created_at").Execute()
```

### 제한과 오프셋

```go
// Django: User.objects.all()[:10]
users, err := UserManager.All().Limit(10).Execute()

// Django: User.objects.all()[10:20]
users, err := UserManager.All().Offset(10).Limit(10).Execute()
```

### 특정 필드만 선택

```go
// Django: User.objects.values('username', 'email')
userValues, err := UserManager.All().Values("username", "email")

// Django: User.objects.only('username', 'email')  
users, err := UserManager.All().Select("username", "email").Execute()
```

## 🧮 집계 함수

### 카운트

```go
// Django: User.objects.count()
count, err := UserManager.All().Count()

// Django: User.objects.filter(is_active=True).count()
activeCount, err := UserManager.Filter("is_active", true).Count()
```

### 존재 확인

```go
// Django: User.objects.filter(username="john").exists()
exists, err := UserManager.Filter("username", "john").Exists()
```

### 첫 번째/마지막 레코드

```go
// Django: User.objects.first()
user, err := UserManager.All().First()

// Django: User.objects.last()
user, err := UserManager.All().Last()
```

## 🎯 실사용 예제

### 사용자 검색 핸들러

```go
func UserSearchHandler(ctx *core.Context) {
    query := ctx.Query("q")
    
    // Django: User.objects.filter(username__icontains=query)
    users, err := models.UserManager.
        Filter("username__icontains", query).
        Execute()
    
    if err != nil {
        ctx.JSON(500, map[string]string{"error": "Search failed"})
        return
    }
    
    ctx.JSON(200, users)
}
```

### 페이지네이션

```go
func UserListHandler(ctx *core.Context) {
    page, _ := strconv.Atoi(ctx.Query("page"))
    if page < 1 {
        page = 1
    }
    
    limit := 20
    offset := (page - 1) * limit
    
    // Django: User.objects.filter(is_active=True)[offset:offset+limit]
    users, err := models.UserManager.
        Filter("is_active", true).
        OrderBy("-created_at").
        Offset(offset).
        Limit(limit).
        Execute()
    
    // Django: User.objects.filter(is_active=True).count()
    totalCount, _ := models.UserManager.
        Filter("is_active", true).
        Count()
    
    ctx.JSON(200, map[string]interface{}{
        "users":       users,
        "page":        page,
        "total_count": totalCount,
        "has_next":    offset+limit < totalCount,
    })
}
```

### 복잡한 쿼리

```go
func PopularActiveUsersHandler(ctx *core.Context) {
    // Django: User.objects.filter(
    //     is_active=True,
    //     last_login__isnull=False
    // ).exclude(
    //     username__startswith="test"
    // ).order_by('-created_at')[:10]
    
    users, err := models.UserManager.
        Filter("is_active", true, "last_login__isnull", false).
        Exclude("username__startswith", "test").
        OrderBy("-created_at").
        Limit(10).
        Execute()
    
    ctx.JSON(200, users)
}
```

### 새 레코드 생성

```go
func CreateUserHandler(ctx *core.Context) {
    var userData struct {
        Username  string `json:"username"`
        Email     string `json:"email"`
        Password  string `json:"password"`
        FirstName string `json:"first_name"`
        LastName  string `json:"last_name"`
    }
    
    if err := ctx.BindJSON(&userData); err != nil {
        ctx.JSON(400, map[string]string{"error": "Invalid JSON"})
        return
    }
    
    // Django: User.objects.create()
    user := &models.User{
        Username:  userData.Username,
        Email:     userData.Email,
        Password:  userData.Password,
        FirstName: userData.FirstName,
        LastName:  userData.LastName,
        IsActive:  true,
    }
    
    if err := models.UserManager.Create(user); err != nil {
        ctx.JSON(500, map[string]string{"error": "Failed to create user"})
        return
    }
    
    ctx.JSON(201, user)
}
```

## 🔄 메서드 체이닝

Django의 QuerySet처럼 메서드 체이닝이 가능합니다:

```go
// Django: User.objects.filter(is_active=True).exclude(is_staff=True).order_by('-created_at')[:5]
users, err := models.UserManager.
    Filter("is_active", true).
    Exclude("is_staff", true).
    OrderBy("-created_at").
    Limit(5).
    Execute()
```

## 🛠️ 고급 사용법

### 값만 추출

```go
// Django: User.objects.values_list('username', flat=True)
usernames, err := models.UserManager.All().Values("username")

// 결과: []map[string]interface{}{{"username": "john"}, {"username": "jane"}}
```

### 통계 정보

```go
func UserStatsHandler(ctx *core.Context) {
    totalUsers, _ := models.UserManager.All().Count()
    activeUsers, _ := models.UserManager.Filter("is_active", true).Count()
    staffUsers, _ := models.UserManager.Filter("is_staff", true).Count()
    
    ctx.JSON(200, map[string]interface{}{
        "total_users":  totalUsers,
        "active_users": activeUsers,
        "staff_users":  staffUsers,
    })
}
```

이제 Django 개발자들이 익숙한 방식으로 Go에서 데이터베이스 작업을 수행할 수 있습니다! 🚀