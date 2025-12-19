package main

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func HandleRequest(ctx context.Context) (events.APIGatewayProxyResponse, error) {
	// 1. Load AWS Config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: "Error loading config"}, nil
	}

	// 2. Initialize DynamoDB Client
	svc := dynamodb.NewFromConfig(cfg)

	// 3. Scan the table
	out, err := svc.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String("RailwayReports"),
	})
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: "Error scanning table"}, nil
	}

	// 4. Marshal items to JSON
	body, err := json.Marshal(out.Items)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500, Body: "Error parsing items"}, nil
	}

	// 5. Return success response with CORS headers
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Headers: map[string]string{
			"Content-Type":                "application/json",
			"Access-Control-Allow-Origin": "*", // Required for frontend access
		},
		Body: string(body),
	}, nil
}

func main() {
	lambda.Start(HandleRequest)
}
