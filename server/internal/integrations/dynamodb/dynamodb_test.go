package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
)

var sdkTypes = cmpopts.IgnoreUnexported(
	awsdynamodb.QueryInput{},
	types.AttributeValueMemberS{},
	types.AttributeValueMemberN{},
)

func TestToSDKQuery(t *testing.T) {
	descending := false
	input := compiler.QueryInput{
		TableName:                 "tasks",
		IndexName:                 "assignee-due-date-index",
		KeyConditionExpression:    "#n0 = :v0",
		FilterExpression:          "(#n1 > :v1)",
		ExpressionAttributeNames:  map[string]string{"#n0": "assignee_id", "#n1": "estimate"},
		ExpressionAttributeValues: map[string]compiler.AttributeValue{":v0": {"S": "u_002"}, ":v1": {"N": "3"}},
		Limit:                     25,
		ScanIndexForward:          &descending,
	}
	startKey := map[string]compiler.AttributeValue{"project_id": {"S": "p_001"}, "task_id": {"S": "t_002"}}

	got, err := toSDKQuery(input, startKey)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}

	want := &awsdynamodb.QueryInput{
		TableName:                aws.String("tasks"),
		IndexName:                aws.String("assignee-due-date-index"),
		KeyConditionExpression:   aws.String("#n0 = :v0"),
		FilterExpression:         aws.String("(#n1 > :v1)"),
		ExpressionAttributeNames: map[string]string{"#n0": "assignee_id", "#n1": "estimate"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":v0": &types.AttributeValueMemberS{Value: "u_002"},
			":v1": &types.AttributeValueMemberN{Value: "3"},
		},
		Limit:            aws.Int32(25),
		ScanIndexForward: aws.Bool(false),
		ExclusiveStartKey: map[string]types.AttributeValue{
			"project_id": &types.AttributeValueMemberS{Value: "p_001"},
			"task_id":    &types.AttributeValueMemberS{Value: "t_002"},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	}
	if diff := cmp.Diff(want, got, sdkTypes); diff != "" {
		t.Errorf("sdk input mismatch (-want +got):\n%s", diff)
	}
}

func TestToSDKQueryOmitsEmptyOptionals(t *testing.T) {
	got, err := toSDKQuery(compiler.QueryInput{
		TableName:                 "users",
		KeyConditionExpression:    "#n0 = :v0",
		ExpressionAttributeNames:  map[string]string{"#n0": "user_id"},
		ExpressionAttributeValues: map[string]compiler.AttributeValue{":v0": {"S": "u_001"}},
		Limit:                     25,
	}, nil)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if got.IndexName != nil || got.FilterExpression != nil || got.ExclusiveStartKey != nil || got.ScanIndexForward != nil {
		t.Errorf(
			"index %v, filter %v, start key %v, scan forward %v; want all unset",
			got.IndexName, got.FilterExpression, got.ExclusiveStartKey, got.ScanIndexForward,
		)
	}
}

func TestToSDKValueRejectsUnsupportedType(t *testing.T) {
	if _, err := toSDKValue(compiler.AttributeValue{"BOOL": "true"}); err == nil {
		t.Error("expected an error for an unsupported attribute type, got nil")
	}
}

func TestToPage(t *testing.T) {
	out := &awsdynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			{
				"invoice_id": &types.AttributeValueMemberS{Value: "inv_003"},
				"amount":     &types.AttributeValueMemberN{Value: "5499"},
				"paid":       &types.AttributeValueMemberBOOL{Value: false},
			},
		},
		LastEvaluatedKey: map[string]types.AttributeValue{
			"organization_id": &types.AttributeValueMemberS{Value: "acme"},
			"issued_at":       &types.AttributeValueMemberS{Value: "2026-09-01T00:00:00Z"},
		},
		Count:            1,
		ScannedCount:     4,
		ConsumedCapacity: &types.ConsumedCapacity{CapacityUnits: aws.Float64(0.5)},
	}

	got, err := toPage(out)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}

	want := Page{
		Items: []map[string]any{{"invoice_id": "inv_003", "amount": float64(5499), "paid": false}},
		LastEvaluatedKey: map[string]compiler.AttributeValue{
			"organization_id": {"S": "acme"},
			"issued_at":       {"S": "2026-09-01T00:00:00Z"},
		},
		Count:            1,
		ScannedCount:     4,
		ConsumedCapacity: aws.Float64(0.5),
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("page mismatch (-want +got):\n%s", diff)
	}
}

func TestToPageLastPage(t *testing.T) {
	got, err := toPage(&awsdynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}})
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if got.LastEvaluatedKey != nil || got.Items == nil {
		t.Errorf("cursor %v, items %v; want no cursor and an empty, non-nil item list", got.LastEvaluatedKey, got.Items)
	}
}

func TestQueryRefusesNonLocalEndpoint(t *testing.T) {
	conn := Connection{Region: "ap-south-1", EndpointURL: "http://169.254.169.254"}

	_, err := NewClient(time.Second).Query(context.Background(), conn, compiler.QueryInput{TableName: "users"}, nil)

	if !errors.Is(err, ErrEndpointNotLocal) {
		t.Fatalf("err = %v, want ErrEndpointNotLocal", err)
	}
}

// scriptedDynamoDB answers each Query call with the next scripted page, in the DynamoDB JSON protocol.
func scriptedDynamoDB(t *testing.T, pages []string) (Connection, *int) {
	t.Helper()
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls >= len(pages) {
			t.Errorf("query call %d, only %d pages scripted", calls+1, len(pages))
			http.Error(w, "unexpected call", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		_, _ = w.Write([]byte(pages[calls]))
		calls++
	}))
	t.Cleanup(server.Close)
	return Connection{Region: "ap-south-1", EndpointURL: server.URL}, &calls
}

func pageJSON(ids []string, scanned int, cursor string) string {
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = fmt.Sprintf(`{"user_id": {"S": %q}}`, id)
	}
	last := ""
	if cursor != "" {
		last = fmt.Sprintf(`, "LastEvaluatedKey": {"user_id": {"S": %q}}`, cursor)
	}
	return fmt.Sprintf(
		`{"Items": [%s], "Count": %d, "ScannedCount": %d, "ConsumedCapacity": {"CapacityUnits": 0.5}%s}`,
		strings.Join(items, ","), len(ids), scanned, last,
	)
}

func TestQueryUpTo(t *testing.T) {
	half := 0.5
	tests := []struct {
		name      string
		want      int
		pages     []string
		wantCalls int
		wantPage  Page
	}{
		{
			name:      "no limit is one plain page",
			want:      0,
			pages:     []string{pageJSON([]string{"u_1"}, 25, "u_25")},
			wantCalls: 1,
			wantPage: Page{
				Items:            []map[string]any{{"user_id": "u_1"}},
				LastEvaluatedKey: map[string]compiler.AttributeValue{"user_id": {"S": "u_25"}},
				Count:            1,
				ScannedCount:     25,
				ConsumedCapacity: &half,
			},
		},
		{
			name: "short pages are read on until enough items match",
			want: 3,
			pages: []string{
				pageJSON([]string{"u_1"}, 25, "u_25"),
				pageJSON(nil, 25, "u_50"),
				pageJSON([]string{"u_2", "u_3"}, 25, "u_75"),
			},
			wantCalls: 3,
			wantPage: Page{
				Items:        []map[string]any{{"user_id": "u_1"}, {"user_id": "u_2"}, {"user_id": "u_3"}},
				Count:        3,
				ScannedCount: 75,
				ConsumedCapacity: func() *float64 {
					total := 1.5
					return &total
				}(),
			},
		},
		{
			name:      "extra items of the last page are dropped along with the cursor",
			want:      2,
			pages:     []string{pageJSON([]string{"u_1", "u_2", "u_3"}, 25, "u_25")},
			wantCalls: 1,
			wantPage: Page{
				Items:            []map[string]any{{"user_id": "u_1"}, {"user_id": "u_2"}},
				Count:            2,
				ScannedCount:     25,
				ConsumedCapacity: &half,
			},
		},
		{
			name:      "the end of the data stops the reading",
			want:      5,
			pages:     []string{pageJSON([]string{"u_1"}, 25, "u_25"), pageJSON([]string{"u_2"}, 10, "")},
			wantCalls: 2,
			wantPage: Page{
				Items:        []map[string]any{{"user_id": "u_1"}, {"user_id": "u_2"}},
				Count:        2,
				ScannedCount: 35,
				ConsumedCapacity: func() *float64 {
					total := 1.0
					return &total
				}(),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conn, calls := scriptedDynamoDB(t, tc.pages)
			input := compiler.QueryInput{
				TableName:                 "users",
				KeyConditionExpression:    "#n0 = :v0",
				ExpressionAttributeNames:  map[string]string{"#n0": "organization_id"},
				ExpressionAttributeValues: map[string]compiler.AttributeValue{":v0": {"S": "acme"}},
				Limit:                     25,
			}

			got, err := NewClient(5*time.Second).QueryUpTo(context.Background(), conn, input, nil, tc.want)
			if err != nil {
				t.Fatalf("query up to: %v", err)
			}
			if *calls != tc.wantCalls {
				t.Errorf("DynamoDB called %d times, want %d", *calls, tc.wantCalls)
			}
			if diff := cmp.Diff(tc.wantPage, got); diff != "" {
				t.Errorf("page mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestQueryUpToStopsAfterMaxPages(t *testing.T) {
	pages := make([]string, maxPagesPerCall)
	for i := range pages {
		pages[i] = pageJSON(nil, 25, "u_next")
	}
	conn, calls := scriptedDynamoDB(t, pages)

	got, err := NewClient(5*time.Second).QueryUpTo(
		context.Background(), conn, compiler.QueryInput{TableName: "users", Limit: 25}, nil, 3,
	)
	if err != nil {
		t.Fatalf("query up to: %v", err)
	}
	if *calls != maxPagesPerCall {
		t.Errorf("DynamoDB called %d times, want %d", *calls, maxPagesPerCall)
	}
	if got.LastEvaluatedKey == nil || got.ScannedCount != 25*maxPagesPerCall {
		t.Errorf("cursor %v, scanned %d; want a cursor to continue from and %d scanned",
			got.LastEvaluatedKey, got.ScannedCount, 25*maxPagesPerCall)
	}
}
