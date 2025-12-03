package aws

import (
	"context"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

var (
    dynamoClient *dynamodb.Client
    once         sync.Once
)

func GetDynamoClient(ctx context.Context) (*dynamodb.Client, error) {
    var err error
    once.Do(func() {
        var cfg aws.Config
        cfg, err = config.LoadDefaultConfig(ctx)
		if err != nil {
			return
		}
		dynamoClient = dynamodb.NewFromConfig(cfg)
    })
	return dynamoClient, err
}