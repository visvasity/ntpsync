// Copyright (c) 2026 Visvasity LLC

package ntpsync

import (
	"context"
	"testing"
)

func TestNTPTime(t *testing.T) {
	ctx := context.Background()

	c, err := New(ctx, "time.google.com")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	v, err := c.Now(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(v)
}
