package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type HookState struct{ ent.Schema }

func (HookState) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Table("hook_state")}
}

func (HookState) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("hook_id").Immutable(),
		field.Int64("cursor"),
	}
}

// ProcessedEvent carries a surrogate id because ent identifies every row by a
// single column: the (hook_id, event_id) key the deduplication relies on is a
// unique index instead of the primary key.
type ProcessedEvent struct{ ent.Schema }

func (ProcessedEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Table("processed_events")}
}

func (ProcessedEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("hook_id").Immutable(),
		field.String("event_id").Immutable(),
		field.String("first_seen_via").Immutable(),
		field.Time("seen_at").Default(time.Now).Immutable(),
	}
}

func (ProcessedEvent) Indexes() []ent.Index {
	return []ent.Index{index.Fields("hook_id", "event_id").Unique()}
}

type Execution struct{ ent.Schema }

func (Execution) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Table("executions")}
}

func (Execution) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("hook_id").Immutable(),
		field.String("event_id").Immutable(),
		field.String("via").Immutable(),
		field.Time("event_created_at").Immutable(),
		field.Time("started_at").Default(time.Now).Immutable(),
	}
}
