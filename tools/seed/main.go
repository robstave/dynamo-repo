package main

import (
  "context"
  "flag"
  "fmt"
  "log"
  "os"

  "github.com/aws/aws-sdk-go-v2/aws"
  "github.com/aws/aws-sdk-go-v2/config"
  "github.com/aws/aws-sdk-go-v2/service/dynamodb"
  "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func main() {
  var endpoint string
  var table string
  var create bool
  flag.StringVar(&endpoint, "endpoint", "", "DynamoDB endpoint (e.g. http://localhost:8000)")
  flag.StringVar(&table, "table", "events", "Table name")
  flag.BoolVar(&create, "create-table", false, "Create table if set")
  flag.Parse()

  ctx := context.Background()

  awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-west-2"))
  if err != nil {
    log.Fatal(err)
  }
  if endpoint != "" {
    awsCfg.BaseEndpoint = aws.String(endpoint)
  }

  ddb := dynamodb.NewFromConfig(awsCfg)

  if create {
    if err := createTable(ctx, ddb, table); err != nil {
      log.Fatalf("create table: %v", err)
    }
    fmt.Println("created table:", table)
  } else {
    fmt.Println("no action (use --create-table)")
    os.Exit(0)
  }
}

func createTable(ctx context.Context, ddb *dynamodb.Client, table string) error {
  // PK (S) and SK (S)
  _, err := ddb.CreateTable(ctx, &dynamodb.CreateTableInput{
    TableName: aws.String(table),
    AttributeDefinitions: []types.AttributeDefinition{
      {AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
      {AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
    },
    KeySchema: []types.KeySchemaElement{
      {AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
      {AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
    },
    BillingMode: types.BillingModePayPerRequest,
  })
  if err != nil {
    // If table exists, DynamoDB Local returns a ResourceInUseException
    var rie *types.ResourceInUseException
    if ok := errorAs(err, &rie); ok {
      return nil
    }
    return err
  }
  return nil
}

// tiny shim so we don't pull extra deps
func errorAs(err error, target any) bool {
  switch t := target.(type) {
  case **types.ResourceInUseException:
    if e, ok := err.(*types.ResourceInUseException); ok {
      *t = e
      return true
    }
  }
  return false
}
