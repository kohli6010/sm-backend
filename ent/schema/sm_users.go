package schema

import (
	"social-media-application-backend/common"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Sm_users holds the schema definition for the Sm_users entity.
type Sm_users struct {
	ent.Schema
}

// Fields of the Sm_users.
func (Sm_users) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").Unique(),
		field.String("password"),
		field.String("name").Optional(),
		field.Int("age").Positive().Min(18).Optional(),
		field.String("dob").Match(common.DataFormatRegExp).Optional(),
		field.Time("created_at").Default(time.Now()),
		field.Time("updated_at").Default(time.Now()),
	}
}

// Edges of the Sm_users.
func (Sm_users) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tokens", Sm_user_tokens.Type),
	}
}
