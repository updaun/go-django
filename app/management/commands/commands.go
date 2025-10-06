package commands

import (
	"database/sql"
	"djanGo/migrations"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Command 인터페이스는 Django 스타일의 관리 명령어를 정의합니다
type Command interface {
	Run(args []string) error
	Help() string
}

// CommandRegistry는 모든 사용 가능한 명령어를 관리합니다
type CommandRegistry struct {
	commands map[string]Command
	db       *sql.DB
}

// NewCommandRegistry는 새로운 명령어 레지스트리를 생성합니다
func NewCommandRegistry(db *sql.DB) *CommandRegistry {
	registry := &CommandRegistry{
		commands: make(map[string]Command),
		db:       db,
	}
	
	// 기본 명령어들 등록
	registry.Register("makemigrations", &MakeMigrationsCommand{db: db})
	registry.Register("migrate", &MigrateCommand{db: db})
	registry.Register("showmigrations", &ShowMigrationsCommand{db: db})
	registry.Register("help", &HelpCommand{registry: registry})
	
	return registry
}

// Register는 새로운 명령어를 등록합니다
func (cr *CommandRegistry) Register(name string, command Command) {
	cr.commands[name] = command
}

// Execute는 명령어를 실행합니다
func (cr *CommandRegistry) Execute(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("no command specified. Use 'help' to see available commands")
	}
	
	commandName := args[0]
	command, exists := cr.commands[commandName]
	if !exists {
		return fmt.Errorf("unknown command: %s. Use 'help' to see available commands", commandName)
	}
	
	return command.Run(args[1:])
}

// GetCommands는 등록된 모든 명령어를 반환합니다
func (cr *CommandRegistry) GetCommands() map[string]Command {
	return cr.commands
}

// MakeMigrationsCommand는 Django의 makemigrations 명령어입니다
type MakeMigrationsCommand struct {
	db *sql.DB
}

func (cmd *MakeMigrationsCommand) Run(args []string) error {
	var appName string
	var name string
	
	flagSet := flag.NewFlagSet("makemigrations", flag.ExitOnError)
	flagSet.StringVar(&appName, "app", "default", "App name for the migration")
	flagSet.StringVar(&name, "name", "", "Custom name for the migration")
	flagSet.Parse(args)
	
	migrationsDir := filepath.Join("migrations")
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create migrations directory: %v", err)
	}
	
	manager := migrations.NewMigrationManager(cmd.db, migrationsDir)
	
	if name != "" {
		// 사용자 정의 마이그레이션 생성
		return cmd.createCustomMigration(manager, name)
	}
	
	// 자동 마이그레이션 생성
	return manager.MakeMigrations(appName)
}

func (cmd *MakeMigrationsCommand) createCustomMigration(manager *migrations.MigrationManager, name string) error {
	// 예제 작업들
	operations := []migrations.Operation{
		&migrations.RawSQL{
			SQL:        "SELECT 1; -- Add your SQL here",
			ReverseSQL: "SELECT 1; -- Add reverse SQL here",
		},
	}
	
	return manager.CreateMigrationFile(name, operations)
}

func (cmd *MakeMigrationsCommand) Help() string {
	return `makemigrations - Create new migration files

Usage:
  makemigrations [options]

Options:
  --app <name>    App name for the migration (default: default)
  --name <name>   Custom name for the migration

Examples:
  makemigrations
  makemigrations --name add_user_profile
  makemigrations --app users --name initial`
}

// MigrateCommand는 Django의 migrate 명령어입니다
type MigrateCommand struct {
	db *sql.DB
}

func (cmd *MigrateCommand) Run(args []string) error {
	migrationsDir := filepath.Join("migrations")
	manager := migrations.NewMigrationManager(cmd.db, migrationsDir)
	
	return manager.Migrate()
}

func (cmd *MigrateCommand) Help() string {
	return `migrate - Apply pending migrations to the database

Usage:
  migrate

Examples:
  migrate`
}

// ShowMigrationsCommand는 Django의 showmigrations 명령어입니다
type ShowMigrationsCommand struct {
	db *sql.DB
}

func (cmd *ShowMigrationsCommand) Run(args []string) error {
	migrationsDir := filepath.Join("migrations")
	manager := migrations.NewMigrationManager(cmd.db, migrationsDir)
	
	return manager.ShowMigrations()
}

func (cmd *ShowMigrationsCommand) Help() string {
	return `showmigrations - Show all migrations and their status

Usage:
  showmigrations

Examples:
  showmigrations`
}

// HelpCommand는 도움말을 표시합니다
type HelpCommand struct {
	registry *CommandRegistry
}

func (cmd *HelpCommand) Run(args []string) error {
	if len(args) > 0 {
		// 특정 명령어에 대한 도움말
		commandName := args[0]
		if command, exists := cmd.registry.commands[commandName]; exists {
			fmt.Println(command.Help())
		} else {
			return fmt.Errorf("unknown command: %s", commandName)
		}
	} else {
		// 전체 명령어 목록
		fmt.Println("Available commands:")
		fmt.Println()
		for name, command := range cmd.registry.commands {
			fmt.Printf("  %-15s %s\n", name, cmd.getShortDescription(command.Help()))
		}
		fmt.Println()
		fmt.Println("Use 'help <command>' for detailed information about a specific command.")
	}
	
	return nil
}

func (cmd *HelpCommand) getShortDescription(help string) string {
	lines := strings.Split(help, "\n")
	if len(lines) > 0 {
		return lines[0]
	}
	return ""
}

func (cmd *HelpCommand) Help() string {
	return `help - Show help information for commands

Usage:
  help [command]

Examples:
  help
  help makemigrations
  help migrate`
}