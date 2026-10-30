package dynamodb

import (
	"context"
	"errors"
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
	input := compiler.QueryInput{
		TableName:                 "tasks",
		IndexName:                 "assignee-due-date-index",
		KeyConditionExpression:    "#n0 = :v0",
		FilterExpression:          "(#n1 > :v1)",
		ExpressionAttributeNames:  map[string]string{"#n0": "assignee_id", "#n1": "estimate"},
		ExpressionAttributeValues: map[string]compiler.AttributeValue{":v0": {"S": "u_002"}, ":v1": {"N": "3"}},
		Limit:                     25,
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
		Limit: aws.Int32(25),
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
	if got.IndexName != nil || got.FilterExpression != nil || got.ExclusiveStartKey != nil {
		t.Errorf("index %v, filter %v, start key %v; want all unset", got.IndexName, got.FilterExpression, got.ExclusiveStartKey)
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
