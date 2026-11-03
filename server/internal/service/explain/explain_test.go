package explain

import (
	"testing"

	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/planner"
)

var users = dynamoschema.Table{
	Name:         "users",
	PartitionKey: "user_id",
	Attributes: []dynamoschema.Attribute{
		{Name: "user_id", Type: dynamoschema.TypeString},
		{Name: "organization_id", Type: dynamoschema.TypeString},
		{Name: "created_at", Type: dynamoschema.TypeString, Format: dynamoschema.FormatTimestamp},
		{Name: "age", Type: dynamoschema.TypeNumber},
	},
	Indexes: []dynamoschema.Index{
		{Name: "organization-created-at-index", PartitionKey: "organization_id", SortKey: "created_at"},
	},
}

func TestAccepted(t *testing.T) {
	tests := []struct {
		name string
		path planner.AccessPath
		want string
	}{
		{
			name: "table key lookup",
			path: planner.AccessPath{
				Table:        "users",
				PartitionKey: ir.Condition{Field: "user_id", Operator: ir.OpEq, Value: "u_003"},
				Filters:      []ir.Condition{},
			},
			want: `Reads users where user_id = "u_003".`,
		},
		{
			name: "index with sort key range and filters",
			path: planner.AccessPath{
				Table:        "users",
				Index:        "organization-created-at-index",
				PartitionKey: ir.Condition{Field: "organization_id", Operator: ir.OpEq, Value: "acme"},
				SortKey: &ir.Condition{
					Field:    "created_at",
					Operator: ir.OpBetween,
					Value:    []any{"2026-10-01T00:00:00Z", "2026-10-31T23:59:59Z"},
				},
				Filters: []ir.Condition{
					{Field: "status", Operator: ir.OpEq, Value: "active"},
					{Field: "age", Operator: ir.OpGte, Value: 30.0},
				},
			},
			want: `Reads users through index organization-created-at-index where organization_id = "acme" and ` +
				`created_at is between "2026-10-01T00:00:00Z" and "2026-10-31T23:59:59Z". Then keeps only items ` +
				`where status = "active" and age >= 30; every item read before this filter still uses read capacity. ` +
				`Index reads are eventually consistent, so very recent writes may be missing.`,
		},
		{
			name: "sort and limit without filters",
			path: planner.AccessPath{
				Table:        "users",
				Index:        "organization-created-at-index",
				PartitionKey: ir.Condition{Field: "organization_id", Operator: ir.OpEq, Value: "acme"},
				Filters:      []ir.Condition{},
				Sort:         &ir.Sort{Field: "created_at", Direction: ir.SortDesc},
				Limit:        5,
			},
			want: `Reads users through index organization-created-at-index where organization_id = "acme". ` +
				`Orders results by created_at, descending. Returns at most 5 items. ` +
				`Index reads are eventually consistent, so very recent writes may be missing.`,
		},
		{
			name: "limit with filters reads on until enough items pass",
			path: planner.AccessPath{
				Table:        "users",
				PartitionKey: ir.Condition{Field: "user_id", Operator: ir.OpEq, Value: "u_003"},
				Filters:      []ir.Condition{{Field: "status", Operator: ir.OpEq, Value: "active"}},
				Sort:         &ir.Sort{Field: "user_id", Direction: ir.SortAsc},
				Limit:        3,
			},
			want: `Reads users where user_id = "u_003". Orders results by user_id, ascending. ` +
				`Then keeps only items where status = "active"; every item read before this filter still uses ` +
				`read capacity. Stops once 3 items pass the filter.`,
		},
		{
			name: "list and presence filters",
			path: planner.AccessPath{
				Table:        "users",
				PartitionKey: ir.Condition{Field: "user_id", Operator: ir.OpEq, Value: "u_003"},
				Filters: []ir.Condition{
					{Field: "status", Operator: ir.OpIn, Value: []any{"active", "invited"}},
					{Field: "deleted_at", Operator: ir.OpNotExists},
					{Field: "email", Operator: ir.OpContains, Value: "gmail"},
				},
			},
			want: `Reads users where user_id = "u_003". Then keeps only items where status is one of "active", ` +
				`"invited" and deleted_at is not set and email contains "gmail"; every item read before this ` +
				`filter still uses read capacity.`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Accepted(tc.path); got != tc.want {
				t.Errorf("Accepted() =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

func TestRejected(t *testing.T) {
	keyOptions := "users can be queried by user_id, or by organization_id with an optional condition on " +
		"created_at (index organization-created-at-index)."

	tests := []struct {
		name       string
		rejections []ir.Rejection
		table      dynamoschema.Table
		want       string
	}{
		{
			name:       "no schemas",
			rejections: []ir.Rejection{{Code: constants.RejectCodeNoSchemas}},
			want:       "This workspace has no table schemas yet. Register a schema, then ask again.",
		},
		{
			name:       "unknown table",
			rejections: []ir.Rejection{{Code: constants.RejectCodeUnknownTable, Field: "people"}},
			want:       `No table named "people" is registered.`,
		},
		{
			name: "unknown field with a suggestion",
			rejections: []ir.Rejection{
				{Code: constants.RejectCodeUnknownField, Field: "phone number", Suggestion: "name"},
			},
			table: users,
			want:  `users has no field "phone number". Did you mean "name"?`,
		},
		{
			name:       "value type names the attribute type",
			rejections: []ir.Rejection{{Code: constants.RejectCodeValueTypeMismatch, Field: "age"}},
			table:      users,
			want:       `A value for "age" is not a number.`,
		},
		{
			name:       "date format gives an example",
			rejections: []ir.Rejection{{Code: constants.RejectCodeInvalidDateFormat, Field: "created_at"}},
			table:      users,
			want:       `The value for "created_at" must be a date, or a timestamp such as 2026-10-01T09:30:00Z.`,
		},
		{
			name:       "scan lists the keys to query by",
			rejections: []ir.Rejection{{Code: constants.RejectCodeScanRequired}},
			table:      users,
			want: "This needs a full table scan, which is not allowed: no condition matches a partition key " +
				"exactly. " + keyOptions,
		},
		{
			name:       "sort lists the sort keys and what they need",
			rejections: []ir.Rejection{{Code: constants.RejectCodeSortNotSupported, Field: "age"}},
			table:      users,
			want: `Results cannot be sorted by "age": DynamoDB orders items only by a sort key, and only together ` +
				"with an exact match on its partition key. users can be sorted by created_at (with organization_id, " +
				"index organization-created-at-index).",
		},
		{
			name:       "sort on a table with no sort keys",
			rejections: []ir.Rejection{{Code: constants.RejectCodeSortNotSupported, Field: "age"}},
			table:      dynamoschema.Table{Name: "flags", PartitionKey: "flag_id"},
			want: `Results cannot be sorted by "age": DynamoDB orders items only by a sort key, and only together ` +
				"with an exact match on its partition key. flags has no sort keys, so its results cannot be sorted.",
		},
		{
			name:       "invalid key condition lists the keys to query by",
			rejections: []ir.Rejection{{Code: constants.RejectCodeInvalidKeyCondition, Field: "user_id"}},
			table:      users,
			want: `"user_id" is a key and cannot be compared that way: a partition key needs =, and a sort key ` +
				"needs =, <, <=, >, >=, between or begins with. " + keyOptions,
		},
		{
			name: "one line per rejection",
			rejections: []ir.Rejection{
				{Code: constants.RejectCodeUnknownField, Field: "phone number"},
				{Code: constants.RejectCodeInvalidRange, Field: "created_at"},
			},
			table: users,
			want:  "users has no field \"phone number\".\nThe range for \"created_at\" starts after it ends.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Rejected(tc.rejections, tc.table); got != tc.want {
				t.Errorf("Rejected() =\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

// Every rejection code needs its own sentence; the default branch only guards codes added later.
func TestRejectedCoversEveryCode(t *testing.T) {
	codes := []constants.RejectionCode{
		constants.RejectCodeUnknownTable, constants.RejectCodeUnknownField, constants.RejectCodeUnknownOperator,
		constants.RejectCodeOperatorTypeMismatch, constants.RejectCodeInvalidValue, constants.RejectCodeTooManyValues,
		constants.RejectCodeValueTypeMismatch, constants.RejectCodeInvalidRange, constants.RejectCodeInvalidDateFormat,
		constants.RejectCodeInvalidLimit, constants.RejectCodeSortNotSupported,
		constants.RejectCodeNoSchemas, constants.RejectCodeExtractionFailed, constants.RejectCodeScanRequired,
		constants.RejectCodeInvalidKeyCondition, constants.RejectCodeMultipleKeyConditions,
		constants.RejectCodeEmptyKeyValue,
	}
	for _, code := range codes {
		got := Rejected([]ir.Rejection{{Code: code, Field: "created_at"}}, users)
		if got == "Rejected: "+string(code)+"." {
			t.Errorf("%s falls through to the default sentence", code)
		}
	}
}
