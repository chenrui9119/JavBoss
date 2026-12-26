package theporndb

import (
	"context"
	"testing"
)

func TestLocalToken(t *testing.T) {
	t.Setenv("JAVBOSS_THEPORNDB_TOKEN", "")
	ctx := context.Background()
	const url = "https://api.theporndb.net"
	if _, err := buildThePornDBRequest(ctx, url); err == nil {
		t.Fatal("missing token accepted")
	}
	t.Setenv("JAVBOSS_THEPORNDB_TOKEN", " demo ")
	req, err := buildThePornDBRequest(ctx, url)
	if err != nil || req.Header.Get("Authorization") != "Bearer demo" {
		t.Fatal("unexpected request")
	}
}
