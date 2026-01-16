package config

import (
  "errors"
  "os"
  "strings"
)

type Config struct {
  TableName   string
  Region      string
  DDBEndpoint string
  DevMode     bool
  ListenAddr  string
}

func Load() (*Config, error) {
  c := &Config{
    TableName:   os.Getenv("TABLE_NAME"),
    Region:      os.Getenv("AWS_REGION"),
    DDBEndpoint: os.Getenv("DDB_ENDPOINT"),
    ListenAddr:  os.Getenv("LISTEN_ADDR"),
    DevMode:     strings.EqualFold(os.Getenv("DEV_MODE"), "true") || os.Getenv("DEV_MODE") == "1",
  }
  if c.TableName == "" {
    return nil, errors.New("TABLE_NAME is required")
  }
  return c, nil
}
