package handlers

import (
	"djanGo/core"
	"djanGo/models"
	"strconv"
)

// Django 스타일 ORM 사용 예제 핸들러들

// UserListHandler는 Django 스타일로 사용자 목록을 처리합니다
func UserListHandler(ctx *core.Context) {
	// User.objects.all() 와 같은 사용법
	users, err := models.UserManager.All().Execute()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch users"})
		return
	}

	ctx.JSON(200, map[string]interface{}{
		"users": users,
		"count": len(users),
	})
}

// ActiveUsersHandler는 활성 사용자만 가져옵니다
func ActiveUsersHandler(ctx *core.Context) {
	// User.objects.filter(is_active=True)
	users, err := models.UserManager.Filter("is_active", true).Execute()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch active users"})
		return
	}

	ctx.JSON(200, users)
}

// UserSearchHandler는 사용자를 검색합니다
func UserSearchHandler(ctx *core.Context) {
	query := ctx.Query("q")
	if query == "" {
		ctx.JSON(400, map[string]string{"error": "Search query is required"})
		return
	}

	// Django 스타일의 icontains 검색 (username만)
	// User.objects.filter(username__icontains=query)
	users, err := models.UserManager.
		Filter("username__icontains", query).
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Search failed"})
		return
	}

	ctx.JSON(200, users)
}

// StaffUsersHandler는 스태프 사용자들을 가져옵니다
func StaffUsersHandler(ctx *core.Context) {
	// User.objects.filter(is_staff=True).order_by('username')
	users, err := models.UserManager.
		Filter("is_staff", true).
		OrderBy("username").
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch staff users"})
		return
	}

	ctx.JSON(200, users)
}

// UserCountHandler는 사용자 수를 반환합니다
func UserCountHandler(ctx *core.Context) {
	// User.objects.count()
	count, err := models.UserManager.All().Count()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to count users"})
		return
	}

	ctx.JSON(200, map[string]int{"count": count})
}

// UserExistsHandler는 사용자가 존재하는지 확인합니다
func UserExistsHandler(ctx *core.Context) {
	username := ctx.Param("username")

	// User.objects.filter(username=username).exists()
	exists, err := models.UserManager.Filter("username", username).Exists()
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to check user existence"})
		return
	}

	ctx.JSON(200, map[string]bool{"exists": exists})
}

// UserDetailHandler는 특정 사용자 정보를 가져옵니다
func UserDetailHandler(ctx *core.Context) {
	userID := ctx.Param("id")

	// User.objects.get(id=user_id)
	user, err := models.UserManager.Get("id", userID)
	if err != nil {
		ctx.JSON(404, map[string]string{"error": "User not found"})
		return
	}

	ctx.JSON(200, user)
}

// RecentUsersHandler는 최근 가입한 사용자들을 가져옵니다
func RecentUsersHandler(ctx *core.Context) {
	limitStr := ctx.Query("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	// User.objects.order_by('-created_at')[:limit]
	users, err := models.UserManager.All().
		OrderBy("-created_at").
		Limit(limit).
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch recent users"})
		return
	}

	ctx.JSON(200, users)
}

// UserValuesHandler는 특정 필드들만 반환합니다
func UserValuesHandler(ctx *core.Context) {
	// User.objects.values('username', 'email', 'created_at')
	users, err := models.UserManager.All().
		Values("username", "email", "created_at")

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch user values"})
		return
	}

	ctx.JSON(200, users)
}

// UpdateUserHandler는 사용자 정보를 업데이트합니다
func UpdateUserHandler(ctx *core.Context) {
	userID := ctx.Param("id")

	// 간단한 업데이트 (실제로는 SQL을 직접 실행)
	// User.objects.filter(id=user_id).update(last_login=timezone.now())
	_, err := models.DB.Exec("UPDATE users SET last_login = NOW() WHERE id = $1", userID)
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to update user"})
		return
	}

	ctx.JSON(200, map[string]interface{}{
		"message": "User updated successfully",
	})
}

// PostListHandler는 발행된 게시물 목록을 반환합니다
func PostListHandler(ctx *core.Context) {
	// Post.objects.filter(is_published=True).order_by('-created_at')
	posts, err := models.PostManager.All().
		Filter("is_published", true).
		OrderBy("-created_at").
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch posts"})
		return
	}

	ctx.JSON(200, posts)
}

// PostsByAuthorHandler는 특정 작성자의 게시물을 반환합니다
func PostsByAuthorHandler(ctx *core.Context) {
	authorID := ctx.Param("author_id")

	// Post.objects.filter(author_id=author_id, is_published=True)
	posts, err := models.PostManager.
		Filter("author_id", authorID, "is_published", true).
		OrderBy("-created_at").
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch posts by author"})
		return
	}

	ctx.JSON(200, posts)
}

// PopularPostsHandler는 인기 게시물을 반환합니다
func PopularPostsHandler(ctx *core.Context) {
	limitStr := ctx.Query("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	// Note: view_count 컬럼이 없으므로 created_at으로 대체
	// Post.objects.filter(is_published=True).order_by('-created_at')[:limit]
	posts, err := models.PostManager.All().
		Filter("is_published", true).
		OrderBy("-created_at").
		Limit(limit).
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch popular posts"})
		return
	}

	ctx.JSON(200, posts)
}

// PostValuesHandler는 특정 필드들만 반환합니다
func PostValuesHandler(ctx *core.Context) {
	// Post.objects.filter(is_published=True).values('title', 'slug', 'created_at')
	posts, err := models.PostManager.
		Filter("is_published", true).
		Values("title", "slug", "created_at")

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch post values"})
		return
	}

	ctx.JSON(200, posts)
}

// PostSearchHandler는 게시물을 검색합니다
func PostSearchHandler(ctx *core.Context) {
	query := ctx.Query("q")
	if query == "" {
		ctx.JSON(400, map[string]string{"error": "Search query is required"})
		return
	}

	// Post.objects.filter(title__icontains=query, is_published=True)
	posts, err := models.PostManager.
		Filter("title__icontains", query, "is_published", true).
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Search failed"})
		return
	}

	ctx.JSON(200, posts)
}

// CategoryListHandler는 카테고리 목록을 반환합니다
func CategoryListHandler(ctx *core.Context) {
	// Category.objects.all().order_by('name')
	categories, err := models.CategoryManager.All().
		OrderBy("name").
		Execute()

	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Failed to fetch categories"})
		return
	}

	ctx.JSON(200, categories)
}