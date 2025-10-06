package main

import (
	"djanGo/management/commands"
	"djanGo/models"
	"fmt"
	"log"
	"os"
)

// Django 스타일의 manage.py와 같은 관리 도구
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: ./manage <command> [args...]")
		fmt.Println("Available commands: makemigrations, migrate, showmigrations, help")
		os.Exit(1)
	}

	// 데이터베이스 연결
	db, err := models.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// 명령어 레지스트리 생성
	registry := commands.NewCommandRegistry(db)

	// 명령어 실행
	if err := registry.Execute(os.Args[1:]); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}