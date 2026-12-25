package evals

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
)

var scanCase = Case{
	ID:     "031-users-name-starts-with",
	Tags:   []string{"reject", "scan"},
	IR:     ir.Query{Entity: "users", Conditions: []ir.Condition{{Field: "name", Operator: ir.OpBeginsWith, Value: "A"}}},
	Expect: Outcome{Status: model.QueryStatusRejected, Code: constants.RejectCodeScanRequired},
}

func scanRun(conditions []ir.Condition) service.Run {
	return service.Run{
		Result: service.QueryResult{
			Status:     model.QueryStatusRejected,
			Rejections: []ir.Rejection{{Code: constants.RejectCodeScanRequired}},
		},
		Extraction: extraction.Extraction{
			Query:         ir.Query{Entity: "users", Conditions: conditions},
			UnmappedTerms: []string{},
		},
	}
}

func TestEvaluate(t *testing.T) {
	t.Run("matching outcome and IR", func(t *testing.T) {
		got, err := Evaluate(scanCase, scanRun(scanCase.IR.Conditions), Rows{})
		if err != nil {
			t.Fatalf("evaluate: %v", err)
		}
		if !got.ExactPassed || got.Diff != "" || got.IRDiff != "" {
			t.Errorf("passed %v, diff %q, IR diff %q; want a clean pass", got.ExactPassed, got.Diff, got.IRDiff)
		}
	})

	t.Run("same outcome from a different IR still passes but shows the IR diff", func(t *testing.T) {
		other := []ir.Condition{{Field: "name", Operator: ir.OpContains, Value: "A"}}
		got, err := Evaluate(scanCase, scanRun(other), Rows{})
		if err != nil {
			t.Fatalf("evaluate: %v", err)
		}
		if !got.ExactPassed || got.IRDiff == "" {
			t.Errorf("passed %v, IR diff %q; want a pass with an IR diff", got.ExactPassed, got.IRDiff)
		}
	})

	t.Run("different outcome fails", func(t *testing.T) {
		run := scanRun(scanCase.IR.Conditions)
		run.Result.Rejections = []ir.Rejection{{Code: constants.RejectCodeUnknownField, Field: "name"}}
		got, err := Evaluate(scanCase, run, Rows{})
		if err != nil {
			t.Fatalf("evaluate: %v", err)
		}
		if got.ExactPassed || got.Diff == "" {
			t.Errorf("passed %v, diff %q; want a failure with a diff", got.ExactPassed, got.Diff)
		}
	})
}

var userCase = Case{
	ID: "003-get-user-by-id",
	Expect: Outcome{
		Status: model.QueryStatusValid,
		Table:  "users",
		Query: &Query{
			KeyConditionExpression:    "#n0 = :v0",
			ExpressionAttributeNames:  map[string]string{"#n0": "user_id"},
			ExpressionAttributeValues: map[string]any{":v0": "u_003"},
		},
	},
}

func userRun(userID string) service.Run {
	return service.Run{
		Result: service.QueryResult{
			Status: model.QueryStatusValid,
			Table:  "users",
			Query: &compiler.QueryInput{
				TableName:                 "users",
				KeyConditionExpression:    "#n0 = :v0",
				ExpressionAttributeNames:  map[string]string{"#n0": "user_id"},
				ExpressionAttributeValues: map[string]compiler.AttributeValue{":v0": {"S": userID}},
			},
		},
	}
}

func TestEvaluateRows(t *testing.T) {
	alice := map[string]any{"user_id": "u_001", "name": "Alice"}
	bob := map[string]any{"user_id": "u_002", "name": "Bob"}
	rejectedRun := func(code constants.RejectionCode, field string) service.Run {
		return service.Run{Result: service.QueryResult{
			Status:     model.QueryStatusRejected,
			Rejections: []ir.Rejection{{Code: code, Field: field}},
		}}
	}

	tests := []struct {
		name string
		c    Case
		run  service.Run
		rows Rows
		want bool
	}{
		{
			name: "same rows in another order pass",
			c:    userCase,
			run:  userRun("u_999"),
			rows: Rows{Expected: []map[string]any{alice, bob}, Got: []map[string]any{bob, alice}},
			want: true,
		},
		{
			name: "a requested sort makes the order count",
			c: Case{
				IR:     ir.Query{Entity: "users", Sort: &ir.Sort{Field: "created_at", Direction: ir.SortDesc}},
				Expect: userCase.Expect,
			},
			run:  userRun("u_003"),
			rows: Rows{Expected: []map[string]any{alice, bob}, Got: []map[string]any{bob, alice}},
			want: false,
		},
		{
			name: "different rows fail",
			c:    userCase,
			run:  userRun("u_003"),
			rows: Rows{Expected: []map[string]any{alice, bob}, Got: []map[string]any{alice}},
			want: false,
		},
		{
			name: "rejected run of a valid case fails",
			c:    userCase,
			run:  rejectedRun(constants.RejectCodeScanRequired, ""),
			rows: Rows{Expected: []map[string]any{alice}},
			want: false,
		},
		{
			name: "empty reference with an exact match passes",
			c:    userCase,
			run:  userRun("u_003"),
			rows: Rows{},
			want: true,
		},
		{
			name: "empty reference with a different query fails",
			c:    userCase,
			run:  userRun("u_999"),
			rows: Rows{},
			want: false,
		},
		{
			name: "same rejection code on another field passes",
			c:    scanCase,
			run:  rejectedRun(constants.RejectCodeScanRequired, "name"),
			want: true,
		},
		{
			name: "different rejection code fails",
			c:    scanCase,
			run:  rejectedRun(constants.RejectCodeUnknownField, "name"),
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Evaluate(tc.c, tc.run, tc.rows)
			if err != nil {
				t.Fatalf("evaluate: %v", err)
			}
			if got.RowsPassed != tc.want {
				t.Errorf("rows passed = %v, want %v", got.RowsPassed, tc.want)
			}
		})
	}
}

func TestScoreByTag(t *testing.T) {
	results := []CaseResult{
		{Case: Case{Tags: []string{"gsi", "filter"}}, ExactPassed: true, RowsPassed: true},
		{Case: Case{Tags: []string{"gsi"}}, ExactPassed: false, RowsPassed: true},
		{Case: Case{Tags: []string{"reject"}}, ExactPassed: true, RowsPassed: false},
	}

	want := []TagScore{
		{Tag: "filter", ExactPassed: 1, RowsPassed: 1, Total: 1},
		{Tag: "gsi", ExactPassed: 1, RowsPassed: 2, Total: 2},
		{Tag: "reject", ExactPassed: 1, RowsPassed: 0, Total: 1},
	}
	if diff := cmp.Diff(want, ScoreByTag(results)); diff != "" {
		t.Errorf("scores mismatch (-want +got):\n%s", diff)
	}
}
