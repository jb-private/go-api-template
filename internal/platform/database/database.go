package database

import (
	"context"
	"fmt"
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
)

type Transactor interface {
	WithinTransaction(context.Context, func(context.Context) error) error
}
type Adapter interface {
	Transactor
	Start(context.Context) error
	Stop(context.Context) error
	Migrate(context.Context) error
}

func Validate(c config.Config, a Adapter) error {
	if c.Database.Enabled && a == nil {
		return fmt.Errorf("database is enabled but no generated Ent adapter is registered")
	}
	return nil
}
