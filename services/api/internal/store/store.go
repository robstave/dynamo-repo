package store

import (
  "context"
  "errors"
  "fmt"
  "strconv"
  "time"

  "github.com/aws/aws-sdk-go-v2/aws"
  "github.com/aws/aws-sdk-go-v2/config"
  "github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
  "github.com/aws/aws-sdk-go-v2/service/dynamodb"
  "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

  appcfg "github.com/yourname/personal-event-store/services/api/internal/config"
  apptypes "github.com/yourname/personal-event-store/services/api/internal/types"
)

type Store interface {
  PutEvent(ctx context.Context, userID string, in apptypes.EventInput) (*apptypes.EventItem, error)
  QueryMetric(ctx context.Context, userID, category, metric, from, to, limit string) ([]apptypes.EventItem, error)
}

type DynamoStore struct {
  client    *dynamodb.Client
  tableName string
}

func NewDynamoStore(cfg *appcfg.Config) (*DynamoStore, error) {
  var awsCfg aws.Config
  var err error

  if cfg.DDBEndpoint != "" {
    awsCfg, err = config.LoadDefaultConfig(context.Background(),
      config.WithRegion(defaultRegion(cfg.Region)),
    )
    if err != nil {
      return nil, err
    }
    // Override endpoint for DynamoDB Local
    awsCfg.BaseEndpoint = aws.String(cfg.DDBEndpoint)
  } else {
    awsCfg, err = config.LoadDefaultConfig(context.Background(),
      config.WithRegion(defaultRegion(cfg.Region)),
    )
    if err != nil {
      return nil, err
    }
  }

  return &DynamoStore{
    client:    dynamodb.NewFromConfig(awsCfg),
    tableName: cfg.TableName,
  }, nil
}

func defaultRegion(r string) string {
  if r != "" {
    return r
  }
  return "us-west-2"
}

func (s *DynamoStore) PutEvent(ctx context.Context, userID string, in apptypes.EventInput) (*apptypes.EventItem, error) {
  now := time.Now().UTC().Format(time.RFC3339Nano)

  pk := fmt.Sprintf("USER#%s#METRIC#%s#%s", userID, in.Category, in.Metric)
  sk := fmt.Sprintf("TS#%s", in.TS)

  item := apptypes.EventItem{
    PK:        pk,
    SK:        sk,
    UserID:    userID,
    Category:  in.Category,
    Metric:    in.Metric,
    TS:        in.TS,
    Source:    in.Source,
    Payload:   in.Payload,
    Tags:      in.Tags,
    CreatedAt: now,
  }

  av, err := attributevalue.MarshalMap(item)
  if err != nil {
    return nil, err
  }

  _, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
    TableName: aws.String(s.tableName),
    Item:      av,
  })
  if err != nil {
    return nil, err
  }

  return &item, nil
}

func (s *DynamoStore) QueryMetric(ctx context.Context, userID, category, metric, from, to, limitStr string) ([]apptypes.EventItem, error) {
  pk := fmt.Sprintf("USER#%s#METRIC#%s#%s", userID, category, metric)

  // Default range: all
  keyCond := "PK = :pk"
  exprVals := map[string]types.AttributeValue{
    ":pk": &types.AttributeValueMemberS{Value: pk},
  }

  // Add BETWEEN on SK if both from & to are provided.
  if from != "" && to != "" {
    if _, err := time.Parse(time.RFC3339, from); err != nil {
      return nil, errors.New("from must be RFC3339")
    }
    if _, err := time.Parse(time.RFC3339, to); err != nil {
      return nil, errors.New("to must be RFC3339")
    }
    keyCond += " AND SK BETWEEN :from AND :to"
    exprVals[":from"] = &types.AttributeValueMemberS{Value: "TS#" + from}
    exprVals[":to"] = &types.AttributeValueMemberS{Value: "TS#" + to}
  } else if from != "" {
    if _, err := time.Parse(time.RFC3339, from); err != nil {
      return nil, errors.New("from must be RFC3339")
    }
    keyCond += " AND SK >= :from"
    exprVals[":from"] = &types.AttributeValueMemberS{Value: "TS#" + from}
  } else if to != "" {
    if _, err := time.Parse(time.RFC3339, to); err != nil {
      return nil, errors.New("to must be RFC3339")
    }
    keyCond += " AND SK <= :to"
    exprVals[":to"] = &types.AttributeValueMemberS{Value: "TS#" + to}
  }

  var lim *int32
  if limitStr != "" {
    n, err := strconv.Atoi(limitStr)
    if err != nil || n <= 0 || n > 1000 {
      return nil, errors.New("limit must be a number between 1 and 1000")
    }
    nn := int32(n)
    lim = &nn
  }

  out, err := s.client.Query(ctx, &dynamodb.QueryInput{
    TableName:                 aws.String(s.tableName),
    KeyConditionExpression:    aws.String(keyCond),
    ExpressionAttributeValues: exprVals,
    Limit:                     lim,
    ScanIndexForward:          aws.Bool(true), // oldest -> newest
  })
  if err != nil {
    return nil, err
  }

  items := make([]apptypes.EventItem, 0, len(out.Items))
  for _, it := range out.Items {
    var e apptypes.EventItem
    if err := attributevalue.UnmarshalMap(it, &e); err != nil {
      return nil, err
    }
    items = append(items, e)
  }
  return items, nil
}
