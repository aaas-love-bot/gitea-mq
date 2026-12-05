package batch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mic92/gitea-mq/internal/forge"
	"github.com/Mic92/gitea-mq/internal/store/pg"
)

// mq/hold set while the batch was testing: the fast-forward would land it, so
// HandlePass reads the label fresh, drops that PR and rebuilds the rest.
func TestHandlePass_HoldLabelSetDuringTesting(t *testing.T) {
	e, f, svc, ctx := setup(t, 10, 20, 30)
	e.HoldLabel = "mq/hold"
	b, err := e.FormAndBuild(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	f.GetPRFn = func(_ context.Context, _, _ string, n int64) (*forge.PR, error) {
		pr := &forge.PR{Number: n, State: "open"}
		if n == 20 {
			pr.Labels = []string{"mq/hold"}
		}
		return pr, nil
	}

	if err := e.HandlePass(ctx, b); err != nil {
		t.Fatal(err)
	}
	if f.target != "main0" {
		t.Fatalf("target moved to %q although #20 carries the hold label", f.target)
	}
	if ent, _ := svc.GetEntry(ctx, e.RepoID, 20); ent != nil {
		t.Fatalf("#20 still queued: %+v", ent)
	}
	if want := "m(m(main0,sha10),sha30)"; b.State != pg.BatchStateTesting || b.BranchSha.String != want {
		t.Fatalf("want the rest rebuilt as %q and testing, got %+v", want, b)
	}
}

func TestHandlePass_HoldLabelLookupErrorLandsNothing(t *testing.T) {
	e, f, _, ctx := setup(t, 10)
	e.HoldLabel = "mq/hold"
	b, err := e.FormAndBuild(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	f.GetPRFn = func(context.Context, string, string, int64) (*forge.PR, error) {
		return nil, errors.New("forge down")
	}

	if err := e.HandlePass(ctx, b); err == nil {
		t.Fatal("want the lookup error back")
	}
	if f.target != "main0" || b.State != pg.BatchStateTesting || len(b.CurrentIds) != 1 {
		t.Fatalf("batch changed on a failed lookup: target=%q batch=%+v", f.target, b)
	}
}

func TestHandlePass_NoHoldLabelLands(t *testing.T) {
	e, f, _, ctx := setup(t, 10)
	e.HoldLabel = "mq/hold"
	b, err := e.FormAndBuild(ctx, "main")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.HandlePass(ctx, b); err != nil {
		t.Fatal(err)
	}
	if f.target == "main0" {
		t.Fatal("unlabelled PR must land")
	}
}
