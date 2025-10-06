package handlers

import (
	"djanGo/core"
	"djanGo/models"
)

// 간단한 SQL 테스트 핸들러
func SimpleUserListHandler(ctx *core.Context) {
	query := "SELECT id, username, email, is_active, is_staff FROM users ORDER BY created_at DESC"
	
	rows, err := models.DB.Query(query)
	if err != nil {
		ctx.JSON(500, map[string]string{"error": "Database query failed: " + err.Error()})
		return
	}
	defer rows.Close()
	
	var users []map[string]interface{}
	for rows.Next() {
		var id, username, email string
		var isActive, isStaff bool
		
		err := rows.Scan(&id, &username, &email, &isActive, &isStaff)
		if err != nil {
			ctx.JSON(500, map[string]string{"error": "Scan failed: " + err.Error()})
			return
		}
		
		user := map[string]interface{}{
			"id":        id,
			"username":  username,
			"email":     email,
			"is_active": isActive,
			"is_staff":  isStaff,
		}
		users = append(users, user)
	}
	
	ctx.JSON(200, map[string]interface{}{
		"users": users,
		"count": len(users),
		"message": "Django 스타일 ORM과 유사한 기능 - User.objects.all()",
	})
}