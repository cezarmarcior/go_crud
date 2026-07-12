package database

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/marcio/todo-app/backend/internal/config"
	"github.com/marcio/todo-app/backend/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewConnection abre conexão com o banco conforme DB_DRIVER e DB_DSN.
// Drivers suportados: sqlite, postgres.
// Para adicionar MySQL, basta incluir gorm.io/driver/mysql e um case aqui.
func NewConnection(cfg config.DatabaseConfig) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.Driver {
	case "sqlite":
		if err := ensureSQLiteDir(cfg.DSN); err != nil {
			return nil, err
		}
		dialector = sqlite.Open(cfg.DSN)
	case "postgres":
		dialector = postgres.Open(cfg.DSN)
	default:
		return nil, fmt.Errorf("driver de banco não suportado: %s (use sqlite ou postgres)", cfg.Driver)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao banco: %w", err)
	}

	if err := db.AutoMigrate(&domain.Todo{}); err != nil {
		return nil, fmt.Errorf("falha na migração: %w", err)
	}

	return db, nil
}

func ensureSQLiteDir(dsn string) error {
	dir := filepath.Dir(dsn)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
