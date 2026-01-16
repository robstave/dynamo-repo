package types

// EventInput is what clients POST.
type EventInput struct {
  Category string                 `json:"category"`
  Metric   string                 `json:"metric"`
  TS       string                 `json:"ts"` // RFC3339
  Source   string                 `json:"source,omitempty"`
  Payload  map[string]any         `json:"payload,omitempty"`
  Tags     map[string]string      `json:"tags,omitempty"`
}

// EventItem is what we store/return.
type EventItem struct {
  PK        string                 `dynamodbav:"PK" json:"-"`
  SK        string                 `dynamodbav:"SK" json:"-"`
  UserID    string                 `dynamodbav:"userId" json:"userId"`
  Category  string                 `dynamodbav:"category" json:"category"`
  Metric    string                 `dynamodbav:"metric" json:"metric"`
  TS        string                 `dynamodbav:"ts" json:"ts"`
  Source    string                 `dynamodbav:"source,omitempty" json:"source,omitempty"`
  Payload   map[string]any         `dynamodbav:"payload,omitempty" json:"payload,omitempty"`
  Tags      map[string]string      `dynamodbav:"tags,omitempty" json:"tags,omitempty"`
  CreatedAt string                 `dynamodbav:"createdAt" json:"createdAt"`
}
