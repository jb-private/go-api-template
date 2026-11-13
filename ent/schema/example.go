package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type Example struct{ ent.Schema }

func (Example) Fields() []ent.Field {
	return []ent.Field{field.String("id").Immutable(), field.String("name").NotEmpty(), field.Time("created_at").Immutable()}
}
