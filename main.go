package main
import (
	"context"
	"encoding/json"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)
type RailwayReport struct {
	ReportId string `json:"reportId" dynamodbav:"ReportId"`
	TrainID  string `json:"trainId" dynamodbav:"TrainID"`
	Status   string `json:"status" dynamodbav:"Status"`
	Timestamp string `json:"timestamp" dynamodbav:"Timestamp"`
}
func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	cfg, _ := config.LoadDefaultConfig(ctx)
	svc := dynamodb.NewFromConfig(cfg)
	h := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET,POST,OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type,X-Api-Key",
		"Content-Type": "application/json",
	}
	if req.HTTPMethod == "POST" {
		var r RailwayReport
		json.Unmarshal([]byte(req.Body), &r)
		av, _ := attributevalue.MarshalMap(r)
		svc.PutItem(ctx, &dynamodb.PutItemInput{Item: av, TableName: new(string)}) // uses default logic
		tn := "RailwayReports"
		svc.PutItem(ctx, &dynamodb.PutItemInput{Item: av, TableName: &tn})
		return events.APIGatewayProxyResponse{StatusCode: 201, Headers: h, Body: `{"status":"ok"}`}, nil
	}
	out, _ := svc.Scan(ctx, &dynamodb.ScanInput{TableName: new(string)}) // fix scan
	tn := "RailwayReports"
	out, _ = svc.Scan(ctx, &dynamodb.ScanInput{TableName: &tn})
	var res []RailwayReport
	attributevalue.UnmarshalListOfMaps(out.Items, &res)
	b, _ := json.Marshal(res)
	return events.APIGatewayProxyResponse{StatusCode: 200, Headers: h, Body: string(b)}, nil
}
func main() { lambda.Start(handler) }
