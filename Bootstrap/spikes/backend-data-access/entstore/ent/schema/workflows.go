package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Account struct{ ent.Schema }

func (Account) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Table("accounts")}
}

func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("email").Unique(),
	}
}

func (Account) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("workflows", Workflow.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

type Workflow struct{ ent.Schema }

func (Workflow) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Table("workflows")}
}

func (Workflow) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("owner_id"),
		field.String("name"),
		field.Bool("enabled").Default(false),
	}
}

func (Workflow) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", Account.Type).Ref("workflows").Field("owner_id").Unique().Required(),
		edge.To("nodes", Node.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Workflow) Indexes() []ent.Index {
	return []ent.Index{index.Fields("owner_id", "id")}
}

type Node struct{ ent.Schema }

func (Node) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Table("nodes")}
}

func (Node) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("workflow_id"),
		field.Int32("position"),
		field.Enum("kind").Values("trigger", "condition", "reaction"),
	}
}

func (Node) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workflow", Workflow.Type).Ref("nodes").Field("workflow_id").Unique().Required(),
	}
}

func (Node) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workflow_id", "position").Unique()}
}
