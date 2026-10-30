package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/smithy-go"

	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/utils"
)

// ErrEndpointNotLocal is returned for any endpoint off this machine. Only local connections (DynamoDB Local) can
// execute today; the check repeats the one made when the endpoint was saved, so a bad stored value still cannot
// make the server call an arbitrary URL.
var ErrEndpointNotLocal = errors.New("endpoint is not local")

// ErrInvalidRequest is DynamoDB refusing the request itself (ValidationException). Compiled queries are already
// validated, so in practice it means a start key that does not belong to this query.
var ErrInvalidRequest = errors.New("dynamodb rejected the request")

// DynamoDB Local accepts any credentials; real AWS connections will carry their own.
const localAccessKey = "local"

type Connection struct {
	Region      string
	EndpointURL string
}

// Page is one Query call. LastEvaluatedKey is nil on the last page; otherwise it is the cursor for the next one.
type Page struct {
	Items            []map[string]any
	LastEvaluatedKey map[string]compiler.AttributeValue
	Count            int
	ScannedCount     int
	ConsumedCapacity *float64
}

type Client struct {
	timeout time.Duration
}

func NewClient(timeout time.Duration) *Client {
	return &Client{timeout: timeout}
}

// Query runs one page of a compiled query on the connection's DynamoDB, starting after startKey when it is set.
func (c *Client) Query(
	ctx context.Context,
	conn Connection,
	input compiler.QueryInput,
	startKey map[string]compiler.AttributeValue,
) (Page, error) {
	if !utils.IsLocalURL(conn.EndpointURL) {
		return Page{}, fmt.Errorf("%w: %q", ErrEndpointNotLocal, conn.EndpointURL)
	}
	sdkInput, err := toSDKQuery(input, startKey)
	if err != nil {
		return Page{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	client, err := newSDKClient(ctx, conn)
	if err != nil {
		return Page{}, err
	}
	out, err := client.Query(ctx, sdkInput)
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == "ValidationException" {
		return Page{}, fmt.Errorf("%w: %s", ErrInvalidRequest, apiErr.ErrorMessage())
	}
	if err != nil {
		return Page{}, fmt.Errorf("dynamodb query on %q: %w", input.TableName, err)
	}
	return toPage(out)
}

func newSDKClient(ctx context.Context, conn Connection) (*awsdynamodb.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(conn.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(localAccessKey, localAccessKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("loading aws config: %w", err)
	}
	return awsdynamodb.NewFromConfig(cfg, func(o *awsdynamodb.Options) {
		o.BaseEndpoint = aws.String(conn.EndpointURL)
	}), nil
}

func toSDKQuery(
	input compiler.QueryInput,
	startKey map[string]compiler.AttributeValue,
) (*awsdynamodb.QueryInput, error) {
	values, err := toSDKValues(input.ExpressionAttributeValues)
	if err != nil {
		return nil, err
	}
	sdkInput := &awsdynamodb.QueryInput{
		TableName:                 aws.String(input.TableName),
		KeyConditionExpression:    aws.String(input.KeyConditionExpression),
		ExpressionAttributeNames:  input.ExpressionAttributeNames,
		ExpressionAttributeValues: values,
		Limit:                     aws.Int32(input.Limit),
		ReturnConsumedCapacity:    types.ReturnConsumedCapacityTotal,
	}
	if input.IndexName != "" {
		sdkInput.IndexName = aws.String(input.IndexName)
	}
	if input.FilterExpression != "" {
		sdkInput.FilterExpression = aws.String(input.FilterExpression)
	}
	if len(startKey) > 0 {
		if sdkInput.ExclusiveStartKey, err = toSDKValues(startKey); err != nil {
			return nil, err
		}
	}
	return sdkInput, nil
}

func toSDKValues(values map[string]compiler.AttributeValue) (map[string]types.AttributeValue, error) {
	out := make(map[string]types.AttributeValue, len(values))
	for name, v := range values {
		sdkValue, err := toSDKValue(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out[name] = sdkValue
	}
	return out, nil
}

func toSDKValue(v compiler.AttributeValue) (types.AttributeValue, error) {
	if s, ok := v["S"]; ok {
		return &types.AttributeValueMemberS{Value: s}, nil
	}
	if n, ok := v["N"]; ok {
		return &types.AttributeValueMemberN{Value: n}, nil
	}
	return nil, fmt.Errorf("unsupported attribute value %v", v)
}

func toPage(out *awsdynamodb.QueryOutput) (Page, error) {
	items := []map[string]any{}
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &items); err != nil {
		return Page{}, fmt.Errorf("decoding items: %w", err)
	}
	cursor, err := fromSDKKey(out.LastEvaluatedKey)
	if err != nil {
		return Page{}, err
	}

	page := Page{
		Items:            items,
		LastEvaluatedKey: cursor,
		Count:            int(out.Count),
		ScannedCount:     int(out.ScannedCount),
	}
	if out.ConsumedCapacity != nil {
		page.ConsumedCapacity = out.ConsumedCapacity.CapacityUnits
	}
	return page, nil
}

// fromSDKKey turns LastEvaluatedKey into the same typed form compiled queries use, so a client can send it back
// unchanged as the next start key. Key attributes are strings or numbers (dynamoschema.Table.Check enforces it).
func fromSDKKey(key map[string]types.AttributeValue) (map[string]compiler.AttributeValue, error) {
	if len(key) == 0 {
		return nil, nil
	}
	cursor := make(map[string]compiler.AttributeValue, len(key))
	for name, v := range key {
		switch v := v.(type) {
		case *types.AttributeValueMemberS:
			cursor[name] = compiler.AttributeValue{"S": v.Value}
		case *types.AttributeValueMemberN:
			cursor[name] = compiler.AttributeValue{"N": v.Value}
		default:
			return nil, fmt.Errorf("key attribute %q has unsupported type %T", name, v)
		}
	}
	return cursor, nil
}
