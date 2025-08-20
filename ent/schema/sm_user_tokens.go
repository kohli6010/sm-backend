package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Sm_user_tokens holds the schema definition for the Sm_user_tokens entity.
type Sm_user_tokens struct {
	ent.Schema
}

// Fields of the Sm_user_tokens.
func (Sm_user_tokens) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id"),
        field.String("access_token"),
        field.String("refresh_token"),
        field.Time("access_expires_at"),
        field.Time("refresh_expires_at"),
        field.Time("created_at").Default(time.Now),
	}
}

// Edges of the Sm_user_tokens.
func (Sm_user_tokens) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sm_user", Sm_users.Type).Ref("tokens").Required().Unique(),
	}
}
