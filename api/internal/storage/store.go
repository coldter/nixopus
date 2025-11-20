package storage

import (
	"context"
	"fmt"

	"app/internal/features/organization/storage"
	"app/internal/types"
	"github.com/uptrace/bun"
)

type Store struct {
	DB           *bun.DB
	Organization storage.OrganizationRepository
}

type App struct {
	Config *types.Config
	Store  *Store
	Ctx    context.Context
}

func NewApp(config *types.Config, store *Store, ctx context.Context) *App {
	return &App{Config: config, Store: store, Ctx: ctx}
}

func NewStore(db *bun.DB) *Store {
	return &Store{
		DB:           db,
		Organization: &storage.OrganizationStore{DB: db, Ctx: context.Background()},
	}
}

func (s *Store) CreateTable(ctx context.Context, model interface{}) error {
	_, err := s.DB.NewCreateTable().Model(model).IfNotExists().Exec(ctx)
	return err
}

func (s *Store) DropTable(ctx context.Context, model interface{}) error {
	_, err := s.DB.NewDropTable().Model(model).IfExists().Exec(ctx)
	return err
}

func (s *Store) Init(ctx context.Context) error {
	s.DB.RegisterModel((*types.OrganizationUsers)(nil))
	return nil
}

func (s *Store) DropAllTables(ctx context.Context) error {
	models := []interface{}{
		(*types.PreferenceItem)(nil),
		(*types.NotificationPreferences)(nil),
		(*types.SMTPConfigs)(nil),
		(*types.OrganizationUsers)(nil),
		(*types.Organization)(nil),
		(*types.RefreshToken)(nil),
		&struct {
			bun.BaseModel `bun:"table:verification_tokens"`
		}{},
		(*types.User)(nil),
	}

	for _, model := range models {
		if err := s.DropTable(ctx, model); err != nil {
			return fmt.Errorf("dropping table for %T: %w", model, err)
		}
	}

	return nil
}

func (s *Store) TableExists(ctx context.Context, tableName string) (bool, error) {
	exists, err := s.DB.NewSelect().
		Table("information_schema.tables").
		Where("table_name = ?", tableName).
		Exists(ctx)
	return exists, err
}
