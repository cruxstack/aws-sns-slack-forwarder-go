package config

import (
	"context"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

type fakeSSM struct {
	region string
	params map[string]string
}

func (f *fakeSSM) GetParameter(_ context.Context, in *ssm.GetParameterInput, _ ...func(*ssm.Options)) (*ssm.GetParameterOutput, error) {
	key := f.region + ":" + aws.ToString(in.Name)
	v, ok := f.params[key]
	if !ok {
		return nil, fmt.Errorf("parameter %s not found", key)
	}
	return &ssm.GetParameterOutput{Parameter: &types.Parameter{Value: aws.String(v)}}, nil
}

func TestLoadConfigResolvesSSMParametersInTheirOwnRegions(t *testing.T) {
	params := map[string]string{
		"us-east-1:/slack/token":  "xoxb-test",
		"eu-west-1:/slack/routes": `[{"name":"r","sns_topic_arn":"arn:aws:sns:eu-west-1:123456789012:t","slack_channel_id":"C1","enabled":true}]`,
	}

	var regions []string
	orig := newSSMClient
	t.Cleanup(func() { newSSMClient = orig })
	newSSMClient = func(_ context.Context, region string) (ssmAPI, error) {
		regions = append(regions, region)
		return &fakeSSM{region: region, params: params}, nil
	}

	t.Setenv("SLACK_TOKEN", "arn:aws:ssm:us-east-1:123456789012:parameter/slack/token")
	t.Setenv("SNS_ROUTES_PARAM_ARN", "arn:aws:ssm:eu-west-1:123456789012:parameter/slack/routes")
	t.Setenv("SLACK_DEFAULT_CHANNEL", "C0")

	cfg, err := LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.SlackToken != "xoxb-test" {
		t.Errorf("SlackToken = %q, want %q", cfg.SlackToken, "xoxb-test")
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].SlackChannelID != "C1" {
		t.Errorf("Routes = %+v, want one route to C1", cfg.Routes)
	}
	if want := []string{"us-east-1", "eu-west-1"}; fmt.Sprint(regions) != fmt.Sprint(want) {
		t.Errorf("SSM client regions = %v, want %v", regions, want)
	}
}
