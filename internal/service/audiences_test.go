package service

import (
	"context"
	"testing"
)

func TestCreateAudienceNormalizesTags(t *testing.T) {
	service := newTestService(t)
	audience, err := service.CreateAudience(context.Background(), CreateAudienceInput{Name: "Central", Region: "north", Tags: []string{"Road", "road", " "}, Actor: "operator"})
	if err != nil {
		t.Fatal(err)
	}
	if len(audience.Tags) != 1 || audience.Tags[0] != "road" {
		t.Fatalf("tags = %#v", audience.Tags)
	}
}

func TestCreateAudienceRequiresFields(t *testing.T) {
	service := newTestService(t)
	if _, err := service.CreateAudience(context.Background(), CreateAudienceInput{Name: " ", Region: "north", Tags: []string{"road"}}); err == nil {
		t.Fatal("expected invalid audience")
	}
}
